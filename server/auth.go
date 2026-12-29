package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"golang.org/x/oauth2"

	"se-server/internal/store"
)

// Server-side Google OAuth and WebAuthn passkey configuration. Secrets are
// read from the environment only; no preview identity or demo shortcut exists.
type authConfig struct {
	googleClientID     string
	googleClientSecret string
	googleRedirectURL  string
	oauth              *oauth2.Config
	webauthn           *webauthn.WebAuthn
	rpID               string
	origin             string
}

func loadAuthConfig(siteURL string) (authConfig, error) {
	cfg := authConfig{
		googleClientID:     strings.TrimSpace(os.Getenv("SE_GOOGLE_CLIENT_ID")),
		googleClientSecret: strings.TrimSpace(os.Getenv("SE_GOOGLE_CLIENT_SECRET")),
		rpID:               env("SE_WEBAUTHN_RP_ID", "secondevolution.cn"),
		origin:             strings.TrimRight(siteURL, "/"),
	}
	if cfg.googleClientID != "" && cfg.googleClientSecret != "" {
		cfg.googleRedirectURL = strings.TrimRight(siteURL, "/") + "/api/v1/auth/google/callback"
		cfg.oauth = &oauth2.Config{
			ClientID:     cfg.googleClientID,
			ClientSecret: cfg.googleClientSecret,
			RedirectURL:  cfg.googleRedirectURL,
			Scopes:       []string{"openid", "email", "profile"},
			Endpoint: oauth2.Endpoint{
				AuthURL:  "https://accounts.google.com/o/oauth2/v2/auth",
				TokenURL: "https://oauth2.googleapis.com/token",
			},
		}
	}
	w, err := webauthn.New(&webauthn.Config{
		RPDisplayName: "SecondEvolution",
		RPID:          cfg.rpID,
		RPOrigins:     []string{cfg.origin},
	})
	if err != nil {
		return cfg, fmt.Errorf("webauthn config: %w", err)
	}
	cfg.webauthn = w
	return cfg, nil
}

func (c authConfig) googleEnabled() bool { return c.oauth != nil }

func randomURLSafe(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func browserKey(r *http.Request) string {
	return sha256Hex(clientKey(r) + "|" + r.UserAgent())
}

// webauthnUser adapts one member to go-webauthn. The user handle is a random
// 32-byte ID independent of the display name, email or member number.
type webauthnUser struct {
	member *store.Member
	creds  []webauthn.Credential
}

func (u *webauthnUser) WebAuthnID() []byte {
	raw, err := hex.DecodeString(u.member.ID)
	if err != nil {
		return []byte(u.member.ID)
	}
	return raw
}
func (u *webauthnUser) WebAuthnName() string                       { return "SE-" + u.member.MemberNo[:8] }
func (u *webauthnUser) WebAuthnDisplayName() string                { return u.member.DisplayName }
func (u *webauthnUser) WebAuthnCredentials() []webauthn.Credential { return u.creds }
func (u *webauthnUser) WebAuthnIcon() string                       { return "" }

func (s *apiServer) buildWebauthnUser(m store.Member) (*webauthnUser, error) {
	rows, err := s.store.PasskeyCredentialsByMember(m.ID)
	if err != nil {
		return nil, err
	}
	u := &webauthnUser{member: &m}
	for _, c := range rows {
		transports := make([]protocol.AuthenticatorTransport, 0, len(c.Transports))
		for _, t := range c.Transports {
			transports = append(transports, protocol.AuthenticatorTransport(t))
		}
		cred := webauthn.Credential{
			ID:          c.ID,
			PublicKey:   c.PublicKey,
			Attestation: webauthn.CredentialAttestation{Object: c.Attestation},
			Transport:   transports,
			Flags: webauthn.CredentialFlags{
				UserPresent:  true,
				UserVerified: true,
			},
			Authenticator: webauthn.Authenticator{SignCount: c.SignCount},
		}
		u.creds = append(u.creds, cred)
	}
	return u, nil
}

func newMemberID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// ---------- Google OAuth 2 / OIDC ----------

func safeRoute(route string) string {
	allowed := map[string]bool{
		"home": true, "neurasilk": true, "capsule": true, "commission": true,
		"calibration": true, "baseline": true, "deposit": true, "visit": true,
		"journal": true, "papers": true, "partners": true, "private": true,
		"circle": true, "atlas": true,
	}
	if !allowed[route] {
		return "private"
	}
	return route
}

func (s *apiServer) postGoogleStart(w http.ResponseWriter, r *http.Request) {
	if !s.auth.googleEnabled() {
		apiError(w, http.StatusServiceUnavailable, "auth_unavailable", "Google sign-in is not configured")
		return
	}
	var in struct {
		Intent string `json:"intent"`
		Route  string `json:"route"`
		Locale string `json:"locale"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	if in.Intent != "register" && in.Intent != "login" {
		apiError(w, http.StatusBadRequest, "invalid_input", "intent must be register or login")
		return
	}
	state, err := randomURLSafe(32)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "auth_error", "could not start Google sign-in")
		return
	}
	nonce, err := randomURLSafe(32)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "auth_error", "could not start Google sign-in")
		return
	}
	verifier, err := randomURLSafe(48)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "auth_error", "could not start Google sign-in")
		return
	}
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	locale := "zh-CN"
	if in.Locale == "en" {
		locale = "en"
	}
	route := safeRoute(in.Route)
	payload, _ := json.Marshal(map[string]string{"intent": in.Intent, "route": route, "locale": locale})
	now := time.Now().UTC()
	if err := s.store.InsertAuthFlow(store.AuthFlow{
		FlowID: state, Kind: "google", State: state, Nonce: nonce,
		Verifier: verifier, BrowserHash: browserKey(r), Payload: string(payload),
		CreatedAt: now, ExpiresAt: now.Add(10 * time.Minute),
	}); err != nil {
		apiError(w, http.StatusInternalServerError, "auth_error", "could not start Google sign-in")
		return
	}
	opts := []oauth2.AuthCodeOption{
		oauth2.AccessTypeOnline,
		oauth2.SetAuthURLParam("code_challenge", challenge),
		oauth2.SetAuthURLParam("code_challenge_method", "S256"),
		oauth2.SetAuthURLParam("nonce", nonce),
		oauth2.SetAuthURLParam("prompt", "select_account"),
	}
	apiOK(w, http.StatusOK, map[string]any{"authorizationUrl": s.auth.oauth.AuthCodeURL(state, opts...)})
}

func (s *apiServer) getGoogleCallback(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	finish := func(target string) { http.Redirect(w, r, target, http.StatusFound) }
	if q.Get("error") != "" {
		finish("/?auth_error=cancel#private")
		return
	}
	state, code := q.Get("state"), q.Get("code")
	if state == "" || code == "" {
		finish("/?auth_error=failed#private")
		return
	}
	flow, err := s.store.AuthFlowByState(state)
	if err != nil || flow.Kind != "google" || flow.BrowserHash != browserKey(r) || flow.ConsumedAt != nil || time.Now().After(flow.ExpiresAt) {
		finish("/?auth_error=failed#private")
		return
	}
	ok, err := s.store.ConsumeAuthFlow(flow.FlowID)
	if err != nil || !ok {
		finish("/?auth_error=failed#private")
		return
	}
	var meta struct {
		Intent string `json:"intent"`
		Route  string `json:"route"`
		Locale string `json:"locale"`
	}
	_ = json.Unmarshal([]byte(flow.Payload), &meta)
	token, err := s.auth.oauth.Exchange(r.Context(), code, oauth2.SetAuthURLParam("code_verifier", flow.Verifier))
	if err != nil {
		finish("/?auth_error=failed#private")
		return
	}
	rawID, ok := token.Extra("id_token").(string)
	if !ok || rawID == "" {
		finish("/?auth_error=failed#private")
		return
	}
	idToken, err := verifyGoogleIDToken(r.Context(), rawID, s.auth.googleClientID, flow.Nonce)
	if err != nil {
		log.Printf("google id_token rejected: %v", err)
		finish("/?auth_error=failed#private")
		return
	}
	subject := "google:" + idToken.Sub
	ident, err := s.store.IdentityByProvider("google", subject)
	if errors.Is(err, store.ErrNotFound) {
		if meta.Intent != "register" {
			finish("/?auth_error=failed#private")
			return
		}
		id, err := newMemberID()
		if err != nil {
			finish("/?auth_error=failed#private")
			return
		}
		name := "SE · " + strings.ToUpper(id[:8])
		if idToken.Name != "" && len([]rune(idToken.Name)) <= 36 {
			name = idToken.Name
		}
		member, err := s.store.CreateMember(id, "", name)
		if err != nil {
			finish("/?auth_error=failed#private")
			return
		}
		if _, err := s.store.InsertIdentity(member.ID, "google", subject); err != nil {
			finish("/?auth_error=failed#private")
			return
		}
		_ = s.store.AddAudit(member.ID, "member.registered", member.ID, "google")
		if err := s.rotateSession(w, r, member.ID); err != nil {
			finish("/?auth_error=failed#private")
			return
		}
	} else if err == nil {
		if _, err := s.store.MemberByID(ident.MemberID); err != nil {
			finish("/?auth_error=failed#private")
			return
		}
		if err := s.rotateSession(w, r, ident.MemberID); err != nil {
			finish("/?auth_error=failed#private")
			return
		}
	} else {
		finish("/?auth_error=failed#private")
		return
	}
	route := safeRoute(meta.Route)
	target := "/#home"
	if route != "home" {
		target = "/#" + route
	}
	if meta.Locale == "en" {
		target = "/?lang=en#" + route
	}
	finish(target)
}

// ---------- Passkey / WebAuthn ----------

func (s *apiServer) generatePasskeyFlow(w http.ResponseWriter, r *http.Request, intent string) {
	m, _ := s.authenticate(r)
	flowID, err := randomURLSafe(32)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "auth_error", "could not start passkey")
		return
	}
	options, sessionData, err := s.passkeyOptions(m, intent)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "auth_error", "could not start passkey")
		return
	}
	payload, _ := json.Marshal(sessionData)
	now := time.Now().UTC()
	if err := s.store.InsertAuthFlow(store.AuthFlow{
		FlowID: flowID, Kind: "passkey:" + intent, BrowserHash: browserKey(r),
		Payload: string(payload), CreatedAt: now, ExpiresAt: now.Add(5 * time.Minute),
	}); err != nil {
		apiError(w, http.StatusInternalServerError, "auth_error", "could not start passkey")
		return
	}
	var pk any
	if cc, ok := options.(*protocol.CredentialCreation); ok {
		pk = cc.Response
	} else if ca, ok := options.(*protocol.CredentialAssertion); ok {
		pk = ca.Response
	}
	apiOK(w, http.StatusOK, map[string]any{"flowId": flowID, "publicKey": pk})
}

func (s *apiServer) passkeyOptions(m store.Member, intent string) (any, webauthn.SessionData, error) {
	if intent == "login" {
		opts, data, err := s.auth.webauthn.BeginDiscoverableLogin()
		return opts, *data, err
	}
	var u *webauthnUser
	var err error
	if m.ID != "" {
		u, err = s.buildWebauthnUser(m)
	} else {
		id, idErr := newMemberID()
		if idErr != nil {
			return nil, webauthn.SessionData{}, idErr
		}
		u = &webauthnUser{member: &store.Member{ID: id, MemberNo: strings.ToUpper(id), DisplayName: "SE · " + strings.ToUpper(id[:8])}}
	}
	if err != nil {
		return nil, webauthn.SessionData{}, err
	}
	options, data, err := s.auth.webauthn.BeginRegistration(u,
		webauthn.WithAuthenticatorSelection(protocol.AuthenticatorSelection{
			ResidentKey:        protocol.ResidentKeyRequirementRequired,
			RequireResidentKey: protocol.ResidentKeyRequired(),
			UserVerification:   protocol.VerificationRequired,
		}),
	)
	return options, *data, err
}

func (s *apiServer) postPasskeyRegisterFinish(w http.ResponseWriter, r *http.Request) {
	var in struct {
		FlowID     string          `json:"flowId"`
		Credential json.RawMessage `json:"credential"`
	}
	if !decodeBody(w, r, &in) || in.FlowID == "" || len(in.Credential) == 0 {
		apiError(w, http.StatusBadRequest, "invalid_input", "flowId and credential are required")
		return
	}
	flow, err := s.store.AuthFlow(in.FlowID, "passkey:register")
	if err != nil || flow.BrowserHash != browserKey(r) || flow.ConsumedAt != nil || time.Now().After(flow.ExpiresAt) {
		apiError(w, http.StatusUnauthorized, "auth_failed", "passkey challenge expired or invalid")
		return
	}
	var sessionData webauthn.SessionData
	if err := json.Unmarshal([]byte(flow.Payload), &sessionData); err != nil || len(sessionData.UserID) == 0 {
		apiError(w, http.StatusUnauthorized, "auth_failed", "invalid passkey session")
		return
	}
	memberID := hex.EncodeToString(sessionData.UserID)
	if !isHex(memberID) {
		apiError(w, http.StatusUnauthorized, "auth_failed", "invalid user handle")
		return
	}
	if _, err := s.store.MemberByID(memberID); err == nil {
		current, ok := s.requireAuth(w, r)
		if !ok || current.ID != memberID {
			apiError(w, http.StatusForbidden, "auth_failed", "cannot bind a passkey to another account")
			return
		}
	} else if !errors.Is(err, store.ErrNotFound) {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not read member")
		return
	}
	parsed, err := protocol.ParseCredentialCreationResponseBody(strings.NewReader(string(in.Credential)))
	if err != nil {
		apiError(w, http.StatusBadRequest, "auth_failed", "invalid passkey credential")
		return
	}
	u := &webauthnUser{member: &store.Member{ID: memberID, MemberNo: strings.ToUpper(memberID), DisplayName: "SE · " + strings.ToUpper(memberID[:8])}}
	cred, err := s.auth.webauthn.CreateCredential(u, sessionData, parsed)
	if err != nil {
		apiError(w, http.StatusUnauthorized, "auth_failed", "passkey verification failed")
		return
	}
	ok, err := s.store.ConsumeAuthFlow(flow.FlowID)
	if err != nil || !ok {
		apiError(w, http.StatusUnauthorized, "auth_failed", "passkey challenge already used")
		return
	}
	subject := "passkey:" + base64.RawURLEncoding.EncodeToString(cred.ID)
	if _, err := s.store.MemberByID(memberID); errors.Is(err, store.ErrNotFound) {
		member, err := s.store.CreateMember(memberID, "", "SE · "+strings.ToUpper(memberID[:8]))
		if err != nil {
			apiError(w, http.StatusInternalServerError, "storage_error", "could not create member")
			return
		}
		_ = s.store.AddAudit(member.ID, "member.registered", member.ID, "passkey")
	}
	if _, err := s.store.IdentityByProvider("passkey", subject); errors.Is(err, store.ErrNotFound) {
		if _, err := s.store.InsertIdentity(memberID, "passkey", subject); err != nil {
			apiError(w, http.StatusInternalServerError, "storage_error", "could not save passkey identity")
			return
		}
	}
	if err := s.store.SavePasskeyCredential(store.PasskeyCredential{
		ID: cred.ID, MemberID: memberID, PublicKey: cred.PublicKey,
		UserHandle: []byte(memberID), SignCount: cred.Authenticator.SignCount, Attestation: cred.Attestation.Object, Transports: transportsOf(cred.Transport), CreatedAt: time.Now().UTC(),
	}); err != nil && !errors.Is(err, store.ErrTaken) {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not save passkey")
		return
	}
	if err := s.rotateSession(w, r, memberID); err != nil {
		apiError(w, http.StatusInternalServerError, "session_error", "could not start session")
		return
	}
	apiOK(w, http.StatusNoContent, nil)
}

func (s *apiServer) postPasskeyLoginFinish(w http.ResponseWriter, r *http.Request) {
	var in struct {
		FlowID     string          `json:"flowId"`
		Credential json.RawMessage `json:"credential"`
	}
	if !decodeBody(w, r, &in) || in.FlowID == "" || len(in.Credential) == 0 {
		apiError(w, http.StatusBadRequest, "invalid_input", "flowId and credential are required")
		return
	}
	flow, err := s.store.AuthFlow(in.FlowID, "passkey:login")
	if err != nil || flow.BrowserHash != browserKey(r) || flow.ConsumedAt != nil || time.Now().After(flow.ExpiresAt) {
		apiError(w, http.StatusUnauthorized, "auth_failed", "passkey challenge expired or invalid")
		return
	}
	var sessionData webauthn.SessionData
	if err := json.Unmarshal([]byte(flow.Payload), &sessionData); err != nil {
		apiError(w, http.StatusUnauthorized, "auth_failed", "invalid passkey session")
		return
	}
	parsed, err := protocol.ParseCredentialRequestResponseBody(strings.NewReader(string(in.Credential)))
	if err != nil {
		apiError(w, http.StatusBadRequest, "auth_failed", "invalid passkey credential")
		return
	}
	rawHandle := []byte(parsed.Response.UserHandle)
	if len(rawHandle) != 16 {
		apiError(w, http.StatusUnauthorized, "auth_failed", "discoverable passkey required")
		return
	}
	memberID := hex.EncodeToString(rawHandle)
	m, err := s.store.MemberByID(memberID)
	if err != nil {
		apiError(w, http.StatusUnauthorized, "auth_failed", "unknown passkey account")
		return
	}
	u, err := s.buildWebauthnUser(m)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not read passkeys")
		return
	}
	cred, err := s.auth.webauthn.ValidateDiscoverableLogin(func(rawID, handle []byte) (webauthn.User, error) {
		if subtle.ConstantTimeCompare(handle, rawHandle) != 1 {
			return nil, errors.New("user handle mismatch")
		}
		return u, nil
	}, sessionData, parsed)
	if err != nil {
		apiError(w, http.StatusUnauthorized, "auth_failed", "passkey verification failed")
		return
	}
	ok, err := s.store.ConsumeAuthFlow(flow.FlowID)
	if err != nil || !ok {
		apiError(w, http.StatusUnauthorized, "auth_failed", "passkey challenge already used")
		return
	}
	_ = s.store.UpdatePasskeySignCount(cred.ID, cred.Authenticator.SignCount)
	if err := s.rotateSession(w, r, m.ID); err != nil {
		apiError(w, http.StatusInternalServerError, "session_error", "could not start session")
		return
	}
	apiOK(w, http.StatusNoContent, nil)
}

func isHex(s string) bool {
	if len(s) == 0 {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}

func transportsOf(in []protocol.AuthenticatorTransport) []string {
	out := make([]string, 0, len(in))
	for _, t := range in {
		out = append(out, string(t))
	}
	return out
}
