package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"se-server/internal/store"
)

// API configuration. All secrets come from the environment; no preview code
// or demo shortcut is ever compiled into production.
type apiConfig struct {
	sessionSecret []byte
	staffToken    string
	siteURL       string
	sessionTTL    time.Duration
	bank          bankInfo
}

// bankInfo is the receiving account shown to members on the deposit page. It
// is optional: when unset the page directs the member to their adviser.
type bankInfo struct {
	Beneficiary string
	BankName    string
	Account     string
	Swift       string
	Note        string
}

func (b bankInfo) configured() bool { return b.Beneficiary != "" && b.Account != "" }

func loadAPIConfig() apiConfig {
	secret := os.Getenv("SE_SESSION_SECRET")
	if secret == "" {
		var b [32]byte
		if _, err := rand.Read(b[:]); err != nil {
			panic(err)
		}
		secret = hex.EncodeToString(b[:])
	}
	c := apiConfig{
		sessionSecret: []byte(secret),
		staffToken:    os.Getenv("SE_STAFF_TOKEN"),
		siteURL:       env("SE_SITE_URL", "https://secondevolution.cn"),
		sessionTTL:    30 * 24 * time.Hour,
		bank: bankInfo{
			Beneficiary: strings.TrimSpace(os.Getenv("SE_BANK_BENEFICIARY")),
			BankName:    strings.TrimSpace(os.Getenv("SE_BANK_NAME")),
			Account:     strings.TrimSpace(os.Getenv("SE_BANK_ACCOUNT")),
			Swift:       strings.TrimSpace(os.Getenv("SE_BANK_SWIFT")),
			Note:        strings.TrimSpace(os.Getenv("SE_BANK_NOTE")),
		},
	}
	if strings.HasPrefix(c.siteURL, "https://") && !strings.Contains(c.siteURL, "localhost") && !strings.Contains(c.siteURL, "127.0.0.1") {
		if c.staffToken == "" {
			// Start in degraded mode so the public site stays available. Staff
			// routes answer 403 until SE_STAFF_TOKEN is configured.
			log.Printf("WARNING: SE_STAFF_TOKEN is not set; staff deposit verification is disabled")
		}
	}
	return c
}

// apiServer implements the /api/v1 contract described in README.md.
type apiServer struct {
	store   *store.Store
	cfg     apiConfig
	limiter *attemptLimiter
	auth    authConfig
	rates   *rateService
}

// ---------- helpers ----------

func apiError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Cache-Control", "private, no-store")
	writeJSON(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}

func apiOK(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Cache-Control", "private, no-store")
	writeJSON(w, status, body)
}

func decodeBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<10))
	if err := dec.Decode(dst); err != nil {
		apiError(w, http.StatusBadRequest, "bad_json", "request body must be JSON")
		return false
	}
	return true
}

func normalizeEmail(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

func validEmail(email string) bool {
	if len(email) < 6 || len(email) > 120 || utf8.RuneCountInString(email) > 120 {
		return false
	}
	at := strings.LastIndex(email, "@")
	if at < 1 || at > len(email)-5 {
		return false
	}
	domain := email[at+1:]
	if strings.ContainsAny(domain, " /\\@") || !strings.Contains(domain, ".") {
		return false
	}
	if strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") || strings.Contains(domain, "..") {
		return false
	}
	return !strings.ContainsAny(email[:at], " \t\r\n<>\"()@,;:\\")
}

// validMemberName accepts a display name of 1 to 36 printable characters.
func validMemberName(s string) bool {
	n := utf8.RuneCountInString(s)
	if n < 1 || n > 36 {
		return false
	}
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	return true
}

// normalizeContact accepts an email address, a phone number or a messaging
// handle and returns a canonical form used to match the account. Registration
// only asks for a name and a contact; no verification code is sent.
func normalizeContact(raw string) (string, bool) {
	s := strings.TrimSpace(raw)
	if s == "" || utf8.RuneCountInString(s) > 120 {
		return "", false
	}
	if strings.Contains(s, "@") {
		e := normalizeEmail(s)
		if !validEmail(e) {
			return "", false
		}
		return e, true
	}
	// Phone number: digits with optional leading +, spaces and dashes allowed.
	var phone strings.Builder
	phoneOnly := true
	for i, r := range s {
		switch {
		case r >= '0' && r <= '9':
			phone.WriteRune(r)
		case r == '+' && i == 0:
			phone.WriteRune(r)
		case r == ' ' || r == '-' || r == '(' || r == ')':
			// punctuation is dropped from the canonical form
		default:
			phoneOnly = false
		}
	}
	if phoneOnly {
		ph := phone.String()
		digits := strings.TrimPrefix(ph, "+")
		if len(digits) >= 7 && len(digits) <= 15 {
			return ph, true
		}
	}
	// Messaging handle (e.g. WeChat ID): letters, digits and . _ - +
	if len(s) >= 3 && len(s) <= 60 {
		ok, hasLetter := true, false
		for _, r := range s {
			if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '_' || r == '-' || r == '+') {
				ok = false
				break
			}
			if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r == '_' {
				hasLetter = true
			}
		}
		// A handle needs at least one letter or underscore so all-digit
		// strings are treated only as (possibly incomplete) phone numbers.
		if ok && hasLetter {
			return strings.ToLower(s), true
		}
	}
	return "", false
}

// maskContact hides most of a contact string for the self view.
func maskContact(contact string) string {
	if contact == "" {
		return ""
	}
	if at := strings.LastIndex(contact, "@"); at > 0 {
		local, domain := contact[:at], contact[at:]
		if len(local) <= 2 {
			return string(local[:1]) + "***" + domain
		}
		return local[:2] + "***" + domain
	}
	if len(contact) <= 4 {
		return "***"
	}
	keep := 2
	if strings.HasPrefix(contact, "+") {
		keep = 4
	}
	return contact[:keep] + strings.Repeat("*", len(contact)-keep-2) + contact[len(contact)-2:]
}

// sameName compares a sign-in name with the account's display name or profile
// name, case-insensitively.
func sameName(input string, m store.Member) bool {
	want := strings.ToLower(strings.TrimSpace(input))
	if want == "" {
		return false
	}
	if strings.ToLower(strings.TrimSpace(m.DisplayName)) == want {
		return true
	}
	var prof map[string]any
	_ = json.Unmarshal([]byte(m.Profile), &prof)
	if name, ok := prof["name"].(string); ok && strings.ToLower(strings.TrimSpace(name)) == want {
		return true
	}
	return false
}

func (s *apiServer) tokenHash(raw string) string {
	mac := sha256.Sum256(append(append([]byte{}, s.cfg.sessionSecret...), []byte(raw)...))
	return hex.EncodeToString(mac[:])
}

func randomToken() (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return base64Raw(b[:]), nil
}

func base64Raw(b []byte) string {
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"
	var out strings.Builder
	for i := 0; i < len(b); i += 3 {
		var n uint32
		remain := len(b) - i
		n = uint32(b[i]) << 16
		if remain > 1 {
			n |= uint32(b[i+1]) << 8
		}
		if remain > 2 {
			n |= uint32(b[i+2])
		}
		out.WriteByte(alphabet[(n>>18)&63])
		out.WriteByte(alphabet[(n>>12)&63])
		if remain > 1 {
			out.WriteByte(alphabet[(n>>6)&63])
		}
		if remain > 2 {
			out.WriteByte(alphabet[n&63])
		}
	}
	return out.String()
}

// bilingual is a JSON text column shaped {"zh": "...", "en": "..."}.
type bilingual struct {
	ZH string `json:"zh"`
	EN string `json:"en"`
}

func parseBilingual(s string) bilingual {
	var b bilingual
	_ = json.Unmarshal([]byte(s), &b)
	if b.ZH == "" {
		b.ZH = s
	}
	if b.EN == "" {
		b.EN = b.ZH
	}
	return b
}

func formatMemberNo(no string) string {
	var parts []string
	for i := 0; i+8 <= len(no); i += 8 {
		parts = append(parts, no[i:i+8])
	}
	return strings.Join(parts, " · ")
}

// memberView is the self-only credential and profile payload. Contact details
// are only ever shown masked to the owner; member records of other people
// never include them.
func (s *apiServer) memberView(m store.Member) map[string]any {
	prof := map[string]any{}
	_ = json.Unmarshal([]byte(m.Profile), &prof)
	canopy := 0
	if v, ok := prof["canopy"].(float64); ok && v >= 0 && v <= 2 {
		canopy = int(v)
	}
	var calibration any
	if m.Tier == store.TierBespoke {
		if c, err := s.store.CalibrationByMember(m.ID); err == nil {
			calibration = calibrationView(c)
		} else {
			calibration = map[string]any{"id": "", "status": "awaitingContact", "preferences": nil, "version": 1}
		}
	}
	var booking any
	if m.RequestJSON != "" && m.RequestJSON != "{}" {
		var b map[string]any
		if json.Unmarshal([]byte(m.RequestJSON), &b) == nil {
			booking = b
		}
	}
	var visitContact any
	if m.ContactJSON != "" {
		var c map[string]any
		if json.Unmarshal([]byte(m.ContactJSON), &c) == nil {
			visitContact = c
		}
	}
	return map[string]any{
		"id":           strings.ToUpper(m.ID),
		"displayName":  m.DisplayName,
		"contact":      maskContact(m.Email),
		"visitContact": visitContact,
		"booking":      booking,
		"memberNo":     formatMemberNo(m.MemberNo),
		"tier":         m.Tier,
		"profile":      prof,
		"canopy":       canopy,
		"calibration":  calibration,
		"capabilities": map[string]any{
			"journal":      true,
			"commission":   true,
			"members":      m.Tier == store.TierBespoke,
			"destinations": m.Tier == store.TierBespoke,
			"orders":       true,
			"deposit":      m.Tier == store.TierRegistered || m.Tier == store.TierBespoke,
		},
	}
}

type authResult struct {
	member store.Member
	token  string // non-empty when a session was just created or rotated
}

// authenticate checks the session cookie; protected routes call this and
// refuse with 401 when no valid session exists.
func (s *apiServer) authenticate(r *http.Request) (store.Member, error) {
	c, err := r.Cookie("se_session")
	if err != nil || c.Value == "" {
		return store.Member{}, store.ErrNotFound
	}
	sess, err := s.store.Session(s.tokenHash(c.Value))
	if err != nil {
		return store.Member{}, err
	}
	return s.store.MemberByID(sess.MemberID)
}

func (s *apiServer) requireAuth(w http.ResponseWriter, r *http.Request) (store.Member, bool) {
	m, err := s.authenticate(r)
	if err != nil {
		apiError(w, http.StatusUnauthorized, "unauthorized", "sign in required")
		return store.Member{}, false
	}
	return m, true
}

func (s *apiServer) requireBespoke(w http.ResponseWriter, r *http.Request) (store.Member, bool) {
	m, ok := s.requireAuth(w, r)
	if !ok {
		return store.Member{}, false
	}
	if m.Tier != store.TierBespoke {
		apiError(w, http.StatusForbidden, "forbidden", "bespoke membership required")
		return store.Member{}, false
	}
	return m, true
}

// secureCookie is true on HTTPS (including nginx TLS termination) and false
// only for plain-HTTP loopback development, so browsers keep the session on
// both local and production hosts.
func (s *apiServer) secureCookie(r *http.Request) bool {
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		return true
	}
	return strings.HasPrefix(s.cfg.siteURL, "https://") &&
		!strings.Contains(s.cfg.siteURL, "localhost") && !strings.Contains(s.cfg.siteURL, "127.0.0.1")
}

func (s *apiServer) setSessionCookie(w http.ResponseWriter, r *http.Request, token string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     "se_session",
		Value:    token,
		Path:     "/",
		Expires:  expires,
		MaxAge:   int(s.cfg.sessionTTL.Seconds()),
		HttpOnly: true,
		Secure:   s.secureCookie(r),
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *apiServer) clearSessionCookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     "se_session",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   s.secureCookie(r),
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *apiServer) startSession(w http.ResponseWriter, r *http.Request, memberID string) error {
	token, err := randomToken()
	if err != nil {
		return err
	}
	expires := time.Now().Add(s.cfg.sessionTTL)
	if err := s.store.CreateSession(s.tokenHash(token), memberID, expires); err != nil {
		return err
	}
	s.setSessionCookie(w, r, token, expires)
	return nil
}

// rotateSession starts a fresh session and revokes the old one.
func (s *apiServer) rotateSession(w http.ResponseWriter, r *http.Request, memberID string) error {
	if c, err := r.Cookie("se_session"); err == nil && c.Value != "" {
		_ = s.store.RevokeSession(s.tokenHash(c.Value))
	}
	return s.startSession(w, r, memberID)
}

// requireCSRF protects mutating requests: a cross-site form cannot set a
// custom header without a preflight, and the session cookie is SameSite=Lax.
func requireCSRF(w http.ResponseWriter, r *http.Request) bool {
	if r.Header.Get(csrfHeader) != csrfValue {
		apiError(w, http.StatusForbidden, "forbidden", "missing "+csrfHeader+" header")
		return false
	}
	return true
}

// ---------- routes ----------

const csrfHeaderSE = "X-SE-Request"

func requireCSRFV14(w http.ResponseWriter, r *http.Request) bool {
	if r.Header.Get(csrfHeaderSE) != "web" {
		apiError(w, http.StatusForbidden, "forbidden", "missing "+csrfHeaderSE+" header")
		return false
	}
	return true
}

func (s *apiServer) handle(w http.ResponseWriter, r *http.Request) {
	rel := strings.TrimPrefix(r.URL.Path, "/api/v1")
	rel = strings.Trim(rel, "/")
	parts := strings.Split(rel, "/")
	if len(parts) == 0 || parts[0] == "" {
		apiError(w, http.StatusNotFound, "not_found", "unknown endpoint")
		return
	}
	if s.limiter == nil {
		s.limiter = newAttemptLimiter()
	}

	// Public endpoints: Google OAuth and WebAuthn passkeys (AUTH.md).
	switch {
	case r.Method == http.MethodPost && rel == "auth/google/start":
		if requireCSRFV14(w, r) {
			s.postGoogleStart(w, r)
		}
		return
	case r.Method == http.MethodGet && rel == "auth/google/callback":
		s.getGoogleCallback(w, r)
		return
	case r.Method == http.MethodPost && rel == "auth/passkey/register/begin":
		if requireCSRFV14(w, r) {
			s.generatePasskeyFlow(w, r, "register")
		}
		return
	case r.Method == http.MethodPost && rel == "auth/passkey/register/finish":
		if requireCSRFV14(w, r) {
			s.postPasskeyRegisterFinish(w, r)
		}
		return
	case r.Method == http.MethodPost && rel == "auth/passkey/login/begin":
		if requireCSRFV14(w, r) {
			s.generatePasskeyFlow(w, r, "login")
		}
		return
	case r.Method == http.MethodPost && rel == "auth/passkey/login/finish":
		if requireCSRFV14(w, r) {
			s.postPasskeyLoginFinish(w, r)
		}
		return
	case r.Method == http.MethodPost && rel == "auth/logout":
		if requireCSRFV14(w, r) {
			s.postLogout(w, r)
		}
		return
	}

	// Everything below requires a valid session.
	switch {
	case r.Method == http.MethodGet && rel == "me/calibration/contact":
		s.getCalibrationContact(w, r)
	case r.Method == http.MethodPut && rel == "me/calibration/contact":
		if requireCSRFV14(w, r) {
			s.putCalibrationContact(w, r)
		}
	case r.Method == http.MethodGet && rel == "me/booking":
		s.getBookingRequest(w, r)
	case r.Method == http.MethodPut && rel == "me/booking":
		if requireCSRFV14(w, r) {
			s.putBookingRequest(w, r)
		}
	case r.Method == http.MethodGet && rel == "me":
		s.getMe(w, r)
	case r.Method == http.MethodPatch && rel == "me/visibility":
		if requireCSRFV14(w, r) {
			s.patchVisibility(w, r)
		}
	case r.Method == http.MethodGet && len(parts) == 2 && parts[0] == "me" && parts[1] == "calibration":
		s.getMyCalibration(w, r)
	case r.Method == http.MethodPost && len(parts) == 2 && parts[0] == "me" && parts[1] == "calibration":
		if requireCSRFV14(w, r) {
			s.postMyCalibration(w, r)
		}
	case r.Method == http.MethodGet && len(parts) == 3 && parts[0] == "me" && parts[1] == "calibration":
		s.getMyCalibrationByID(w, r, parts[2])
	case r.Method == http.MethodPatch && len(parts) == 4 && parts[0] == "me" && parts[1] == "calibration" && parts[3] == "preferences":
		if requireCSRFV14(w, r) {
			s.patchCalibrationPreferences(w, r, parts[2])
		}
	case r.Method == http.MethodGet && rel == "calibration/hospitals":
		s.getCalibrationHospitals(w, r)
	case r.Method == http.MethodGet && rel == "content":
		s.getContent(w, r)
	case r.Method == http.MethodGet && rel == "rates":
		s.getRates(w, r)
	case r.Method == http.MethodGet && len(parts) == 2 && parts[0] == "media":
		s.serveMedia(w, r, parts[1])
	case r.Method == http.MethodGet && len(parts) == 3 && parts[0] == "partners" && parts[2] == "stories":
		s.getPartnerStories(w, r, parts[1])
	case r.Method == http.MethodGet && rel == "baseline":
		s.getBaseline(w, r)
	case r.Method == http.MethodPost && rel == "baseline/records":
		if requireCSRFV14(w, r) {
			s.postBaselineRecord(w, r)
		}
	case r.Method == http.MethodPatch && len(parts) == 3 && parts[0] == "baseline" && parts[1] == "records":
		if requireCSRFV14(w, r) {
			s.patchBaselineRecord(w, r, parts[2])
		}
	case r.Method == http.MethodDelete && len(parts) == 3 && parts[0] == "baseline" && parts[1] == "records":
		if requireCSRFV14(w, r) {
			s.deleteBaselineRecord(w, r, parts[2])
		}
	case r.Method == http.MethodGet && rel == "assessment":
		s.getAssessment(w, r)
	case r.Method == http.MethodPut && rel == "assessment":
		if requireCSRFV14(w, r) {
			s.putAssessment(w, r)
		}
	case r.Method == http.MethodDelete && rel == "assessment":
		if requireCSRFV14(w, r) {
			s.deleteAssessment(w, r)
		}
	case r.Method == http.MethodPost && rel == "commissions":
		if requireCSRFV14(w, r) {
			s.postCommission(w, r)
		}
	case r.Method == http.MethodGet && rel == "orders":
		s.getMyOrders(w, r)
	case r.Method == http.MethodPost && rel == "orders":
		if requireCSRFV14(w, r) {
			s.postOrder(w, r)
		}
	case r.Method == http.MethodGet && len(parts) == 2 && parts[0] == "orders":
		s.getOrder(w, r, parts[1])
	case r.Method == http.MethodPatch && len(parts) == 2 && parts[0] == "orders":
		if requireCSRFV14(w, r) {
			s.patchOrder(w, r, parts[1])
		}
	case r.Method == http.MethodDelete && len(parts) == 2 && parts[0] == "orders":
		if requireCSRFV14(w, r) {
			s.deleteOrder(w, r, parts[1])
		}
	case r.Method == http.MethodPost && len(parts) == 3 && parts[0] == "orders" && parts[2] == "transfer":
		if requireCSRFV14(w, r) {
			s.postOrderTransfer(w, r, parts[1])
		}
	case r.Method == http.MethodGet && rel == "members":
		s.getMembers(w, r)
	case r.Method == http.MethodGet && rel == "invitations":
		s.getInvitations(w, r)
	case r.Method == http.MethodPost && rel == "invitations":
		if requireCSRFV14(w, r) {
			s.postInvitation(w, r)
		}
	case r.Method == http.MethodDelete && len(parts) == 2 && parts[0] == "invitations":
		if requireCSRFV14(w, r) {
			s.deleteInvitation(w, r, parts[1])
		}
	case r.Method == http.MethodGet && rel == "destinations":
		s.getDestinations(w, r)
	case r.Method == http.MethodGet && rel == "events":
		s.getEvents(w, r)
	case r.Method == http.MethodGet && rel == "slots":
		s.getSlots(w, r)
	case r.Method == http.MethodGet && rel == "reservations":
		s.getReservations(w, r)
	case r.Method == http.MethodPost && rel == "reservations":
		if requireCSRFV14(w, r) {
			s.postReservation(w, r)
		}
	case r.Method == http.MethodPatch && len(parts) == 2 && parts[0] == "reservations":
		if requireCSRFV14(w, r) {
			s.patchReservation(w, r, parts[1])
		}
	case r.Method == http.MethodDelete && len(parts) == 2 && parts[0] == "reservations":
		if requireCSRFV14(w, r) {
			s.deleteReservation(w, r, parts[1])
		}
	case r.Method == http.MethodPost && len(parts) == 2 && parts[0] == "rsvps":
		if requireCSRFV14(w, r) {
			s.postRSVP(w, r, parts[1])
		}
	case r.Method == http.MethodGet && rel == "staff/orders":
		s.getStaffOrders(w, r)
	case r.Method == http.MethodGet && rel == "staff/commissions":
		s.getStaffCommissions(w, r)
	case r.Method == http.MethodGet && rel == "staff/deposits":
		s.getStaffDeposits(w, r)
	case r.Method == http.MethodGet && rel == "staff/calibrations":
		s.getStaffCalibrations(w, r)
	case r.Method == http.MethodPost && len(parts) == 3 && parts[0] == "staff" && parts[1] == "confirm":
		if requireCSRFV14(w, r) {
			s.postStaffConfirm(w, r, parts[2])
		}
	case r.Method == http.MethodPost && len(parts) == 4 && parts[0] == "staff" && parts[1] == "calibrations" && parts[3] == "followup":
		if requireCSRFV14(w, r) {
			s.postStaffCalibrationFollowup(w, r, parts[2])
		}
	default:
		apiError(w, http.StatusNotFound, "not_found", "unknown endpoint")
	}
}

func (s *apiServer) getDestinations(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireBespoke(w, r); !ok {
		return
	}
	rows, err := s.store.Destinations()
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not list destinations")
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, d := range rows {
		var slots []string
		_ = json.Unmarshal([]byte(d.Slots), &slots)
		out = append(out, map[string]any{
			"id": d.ID, "name": parseBilingual(d.Name), "venue": parseBilingual(d.Venue),
			"lng": d.Lng, "lat": d.Lat, "timezone": d.TZ, "tzLabel": parseBilingual(d.TZLabel), "slots": slots,
		})
	}
	apiOK(w, http.StatusOK, map[string]any{"destinations": out})
}

func (s *apiServer) getEvents(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireBespoke(w, r); !ok {
		return
	}
	rows, err := s.store.Events()
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not list events")
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, e := range rows {
		var name, detail, at bilingual
		_ = json.Unmarshal([]byte(e.Name), &name)
		_ = json.Unmarshal([]byte(e.Detail), &detail)
		_ = json.Unmarshal([]byte(e.At), &at)
		out = append(out, map[string]any{"id": e.ID, "name": name, "detail": detail, "at": at})
	}
	apiOK(w, http.StatusOK, map[string]any{"events": out})
}

func entryView(e store.Entry) map[string]any {
	var source, note, title, blurb bilingual
	_ = json.Unmarshal([]byte(e.Source), &source)
	if e.SourceNote != "" && e.SourceNote != `""` {
		_ = json.Unmarshal([]byte(e.SourceNote), &note)
	}
	_ = json.Unmarshal([]byte(e.Title), &title)
	_ = json.Unmarshal([]byte(e.Blurb), &blurb)
	return map[string]any{
		"id": e.ID, "kind": e.Kind, "source": source, "sourceNote": note,
		"title": title, "blurb": blurb, "url": e.URL, "doi": e.DOI, "partnerId": e.PartnerKey,
	}
}

// clientKey identifies the caller for sign-in throttling. nginx sets
// X-Real-IP on the loopback proxy; otherwise the socket peer is used.
func clientKey(r *http.Request) string {
	if ip := strings.TrimSpace(r.Header.Get("X-Real-IP")); ip != "" {
		return ip
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// postRegister creates a registered member from a name and a contact (email,
// phone or messaging handle). No verification code is required.
func (s *apiServer) postRegister(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name    string `json:"name"`
		Contact string `json:"contact"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	name := strings.TrimSpace(in.Name)
	if !validMemberName(name) {
		apiError(w, http.StatusBadRequest, "invalid_input", "name must be 1 to 36 characters")
		return
	}
	contact, ok := normalizeContact(in.Contact)
	if !ok {
		apiError(w, http.StatusBadRequest, "invalid_contact", "enter a valid email address, phone number or messaging handle")
		return
	}
	if _, err := s.store.MemberByContact(contact); err == nil {
		apiError(w, http.StatusConflict, "contact_taken", "this contact is already registered; sign in instead")
		return
	} else if !errors.Is(err, store.ErrNotFound) {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not check the contact")
		return
	}
	id, err := store.NewID()
	if err != nil {
		apiError(w, http.StatusInternalServerError, "id_error", "could not allocate a member")
		return
	}
	member, err := s.store.CreateMember(id, contact, name)
	if errors.Is(err, store.ErrEmailTaken) {
		apiError(w, http.StatusConflict, "contact_taken", "this contact is already registered; sign in instead")
		return
	}
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not create the member")
		return
	}
	_ = s.store.AddAudit(member.ID, "member.registered", member.ID, "")
	if err := s.rotateSession(w, r, member.ID); err != nil {
		apiError(w, http.StatusInternalServerError, "session_error", "could not start a session")
		return
	}
	apiOK(w, http.StatusCreated, map[string]any{"me": s.memberView(member)})
}

// postSession signs a returning member in by matching the contact and the
// registered name. Registration does not verify the contact, so both must
// match; responses never reveal which of the two was wrong.
func (s *apiServer) postSession(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Contact string `json:"contact"`
		Name    string `json:"name"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	key := "signin:" + clientKey(r)
	if !s.limiter.allow(key) {
		apiError(w, http.StatusTooManyRequests, "rate_limited", "too many attempts; try again later")
		return
	}
	contact, ok := normalizeContact(in.Contact)
	if !ok {
		s.limiter.fail(key)
		apiError(w, http.StatusUnauthorized, "login_failed", "contact or name does not match a membership")
		return
	}
	member, err := s.store.MemberByContact(contact)
	if errors.Is(err, store.ErrNotFound) {
		s.limiter.fail(key)
		apiError(w, http.StatusUnauthorized, "login_failed", "contact or name does not match a membership")
		return
	}
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not look up the member")
		return
	}
	if !sameName(in.Name, member) {
		s.limiter.fail(key)
		apiError(w, http.StatusUnauthorized, "login_failed", "contact or name does not match a membership")
		return
	}
	s.limiter.clear(key)
	if err := s.rotateSession(w, r, member.ID); err != nil {
		apiError(w, http.StatusInternalServerError, "session_error", "could not start a session")
		return
	}
	apiOK(w, http.StatusOK, map[string]any{"me": s.memberView(member)})
}

func (s *apiServer) postLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie("se_session"); err == nil && c.Value != "" {
		_ = s.store.RevokeSession(s.tokenHash(c.Value))
	}
	s.clearSessionCookie(w, r)
	apiOK(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *apiServer) getMe(w http.ResponseWriter, r *http.Request) {
	m, ok := s.requireAuth(w, r)
	if !ok {
		return
	}
	apiOK(w, http.StatusOK, map[string]any{"me": s.memberView(m), "bank": s.bankView()})
}

// bankView returns the receiving account for the deposit page, or null when
// the operator has not configured one (members then ask their adviser).
func (s *apiServer) bankView() any {
	if !s.cfg.bank.configured() {
		return nil
	}
	return map[string]any{
		"beneficiary": s.cfg.bank.Beneficiary, "bankName": s.cfg.bank.BankName,
		"account": s.cfg.bank.Account, "swift": s.cfg.bank.Swift, "note": s.cfg.bank.Note,
	}
}

// getMyOrders lists the member's orders with their deposit invoices.
func (s *apiServer) getMyOrders(w http.ResponseWriter, r *http.Request) {
	m, ok := s.requireAuth(w, r)
	if !ok {
		return
	}
	orders, err := s.store.OrdersByStatus("")
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not list orders")
		return
	}
	out := make([]map[string]any, 0, 2)
	for _, o := range orders {
		if o.MemberID != m.ID {
			continue
		}
		v := orderView(o)
		if d, err := s.store.DepositByOrder(m.ID, o.ID); err == nil {
			v["deposit"] = depositView(d)
		}
		out = append(out, v)
	}
	apiOK(w, http.StatusOK, map[string]any{"orders": out})
}

// publicProfile is the whitelist for another member's profile. Member number,
// email, orders, reservations, devices and neural data are never included.
func publicProfile(m store.Member, p map[string]any) map[string]any {
	scope, _ := p["scope"].(float64)
	if scope == 0 {
		return nil
	}
	text := func(k string) string {
		v, _ := p[k].(string)
		return v
	}
	shown := func(k string) bool {
		v, _ := p[k].(bool)
		return v && text(k+"Name") != ""
	}
	city, interest := "", ""
	if shown("city") {
		city = text("cityName")
	}
	// The page calls the field-of-interest switch "bio".
	if bio, _ := p["bio"].(bool); bio && text("interestName") != "" {
		interest = text("interestName")
	}
	accept, _ := p["accept"].(bool)
	name := text("name")
	if name == "" {
		name = m.DisplayName
	}
	return map[string]any{
		"id": m.ID, "displayName": name, "city": city, "interest": interest,
		"acceptsInvitations": accept,
	}
}

func (s *apiServer) patchVisibility(w http.ResponseWriter, r *http.Request) {
	m, ok := s.requireAuth(w, r)
	if !ok {
		return
	}
	// Every field is optional: a partial update leaves the rest untouched.
	var in struct {
		Scope        *int    `json:"scope"`
		Name         *string `json:"name"`
		City         *bool   `json:"city"`
		Bio          *bool   `json:"bio"`
		Accept       *bool   `json:"accept"`
		CityName     *string `json:"cityName"`
		InterestName *string `json:"interestName"`
		Canopy       *int    `json:"canopy"`
		Plan         *int    `json:"plan"`
		Care         *int    `json:"care"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	var prof map[string]any
	_ = json.Unmarshal([]byte(m.Profile), &prof)
	if prof == nil {
		prof = map[string]any{}
	}
	if in.Scope != nil {
		if *in.Scope < 0 || *in.Scope > 2 {
			apiError(w, http.StatusBadRequest, "invalid_input", "scope must be 0, 1 or 2")
			return
		}
		prof["scope"] = *in.Scope
	}
	if in.Name != nil {
		name := strings.TrimSpace(*in.Name)
		if name == "" || utf8.RuneCountInString(name) > 36 {
			apiError(w, http.StatusBadRequest, "invalid_input", "display name must be 1 to 36 characters")
			return
		}
		prof["name"] = name
	}
	if in.City != nil {
		prof["city"] = *in.City
	}
	if in.Bio != nil {
		prof["bio"] = *in.Bio
	}
	if in.Accept != nil {
		prof["accept"] = *in.Accept
	}
	if in.CityName != nil {
		v := strings.TrimSpace(*in.CityName)
		if utf8.RuneCountInString(v) > 40 {
			apiError(w, http.StatusBadRequest, "invalid_input", "city too long")
			return
		}
		prof["cityName"] = v
	}
	if in.InterestName != nil {
		v := strings.TrimSpace(*in.InterestName)
		if utf8.RuneCountInString(v) > 60 {
			apiError(w, http.StatusBadRequest, "invalid_input", "interest too long")
			return
		}
		prof["interestName"] = v
	}
	if in.Canopy != nil {
		if *in.Canopy < 0 || *in.Canopy > 2 {
			apiError(w, http.StatusBadRequest, "invalid_input", "invalid canopy")
			return
		}
		prof["canopy"] = *in.Canopy
	}
	if in.Plan != nil {
		if *in.Plan < 0 || *in.Plan > 2 {
			apiError(w, http.StatusBadRequest, "invalid_input", "invalid plan")
			return
		}
		prof["plan"] = *in.Plan
	}
	if in.Care != nil {
		if *in.Care < 0 || *in.Care > 2 {
			apiError(w, http.StatusBadRequest, "invalid_input", "invalid service")
			return
		}
		prof["care"] = *in.Care
	}
	b, err := json.Marshal(prof)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not encode profile")
		return
	}
	if err := s.store.UpdateMemberProfile(m.ID, string(b)); err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not save profile")
		return
	}
	m.Profile = string(b)
	apiOK(w, http.StatusOK, map[string]any{"me": s.memberView(m)})
}

func (s *apiServer) postCommission(w http.ResponseWriter, r *http.Request) {
	m, ok := s.requireAuth(w, r)
	if !ok {
		return
	}
	var in struct {
		Canopy      *int   `json:"canopy"`
		Name        string `json:"name"`
		City        string `json:"city"`
		ContactMode string `json:"contactMode"`
		Contact     string `json:"contact"`
		TimeSlot    string `json:"timeSlot"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	if in.Canopy == nil || *in.Canopy < 0 || *in.Canopy > 2 {
		apiError(w, http.StatusBadRequest, "invalid_input", "valid canopy is required")
		return
	}
	in.Name, in.City, in.ContactMode, in.Contact, in.TimeSlot =
		strings.TrimSpace(in.Name), strings.TrimSpace(in.City), strings.TrimSpace(in.ContactMode),
		strings.TrimSpace(in.Contact), strings.TrimSpace(in.TimeSlot)
	if in.Name == "" || utf8.RuneCountInString(in.Name) > 48 || utf8.RuneCountInString(in.City) > 70 ||
		in.ContactMode == "" || utf8.RuneCountInString(in.ContactMode) > 40 ||
		utf8.RuneCountInString(in.Contact) > 110 || utf8.RuneCountInString(in.TimeSlot) > 60 {
		apiError(w, http.StatusBadRequest, "invalid_input", "invalid commission fields")
		return
	}
	// Only store contact details when the member chose direct or assistant contact.
	if in.ContactMode != "direct" && in.ContactMode != "assistant" {
		in.Contact = ""
	} else if in.Contact != "" && !validEmail(in.Contact) {
		apiError(w, http.StatusBadRequest, "invalid_input", "valid contact email is required")
		return
	}
	id, err := store.NewID()
	if err != nil {
		apiError(w, http.StatusInternalServerError, "id_error", "could not allocate a commission")
		return
	}
	err = s.store.InsertCommission(store.Commission{
		ID: id, MemberID: m.ID, Canopy: *in.Canopy, Name: in.Name, City: in.City,
		ContactMode: in.ContactMode, Contact: in.Contact, TimeSlot: in.TimeSlot, CreatedAt: time.Now(),
	})
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not save the commission")
		return
	}
	_ = s.store.AddAudit(m.ID, "commission.created", id, "")
	apiOK(w, http.StatusCreated, map[string]any{"id": id, "status": "received"})
}

func orderView(o store.Order) map[string]any {
	v := map[string]any{
		"id": o.ID, "canopy": o.Canopy, "unitCNY": o.UnitCNY, "totalCNY": o.TotalCNY,
		"depositCNY": o.DepositCNY, "balanceCNY": o.BalanceCNY, "priceVersion": o.PriceVersion,
		"status": o.Status, "createdAt": o.CreatedAt.Format(time.RFC3339),
		"transferNoticed": o.TransferNoticed != nil,
	}
	if o.ConfirmedAt != nil {
		v["confirmedAt"] = o.ConfirmedAt.Format(time.RFC3339)
	}
	return v
}

func (s *apiServer) deleteOrder(w http.ResponseWriter, r *http.Request, id string) {
	m, ok := s.requireAuth(w, r)
	if !ok {
		return
	}
	cancelled, err := s.store.CancelOrder(m.ID, id)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not cancel the order")
		return
	}
	if !cancelled {
		apiError(w, http.StatusConflict, "cannot_cancel", "order not found or already decided")
		return
	}
	_ = s.store.AddAudit(m.ID, "order.cancelled", id, "")
	apiOK(w, http.StatusOK, map[string]any{"id": id, "status": "cancelled"})
}

func (s *apiServer) staffAuthorized(r *http.Request) bool {
	if s.cfg.staffToken == "" {
		return false
	}
	got := r.Header.Get("X-Staff-Token")
	return subtle.ConstantTimeCompare([]byte(got), []byte(s.cfg.staffToken)) == 1
}

// getStaffCommissions lists meeting requests for staff. Contact details are
// included only because staff act on them; members never see each other's.
func (s *apiServer) getStaffCommissions(w http.ResponseWriter, r *http.Request) {
	if !s.staffAuthorized(r) {
		apiError(w, http.StatusForbidden, "forbidden", "staff access required")
		return
	}
	rows, err := s.store.Commissions()
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not list commissions")
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, c := range rows {
		v := map[string]any{
			"id": c.ID, "canopy": c.Canopy, "name": c.Name, "city": c.City, "contactMode": c.ContactMode,
			"contact": c.Contact, "timeSlot": c.TimeSlot, "createdAt": c.CreatedAt.Format(time.RFC3339),
		}
		if member, err := s.store.MemberByID(c.MemberID); err == nil {
			v["member"] = map[string]any{"id": member.ID, "displayName": member.DisplayName, "tier": member.Tier}
		}
		out = append(out, v)
	}
	apiOK(w, http.StatusOK, map[string]any{"commissions": out})
}

func (s *apiServer) getStaffOrders(w http.ResponseWriter, r *http.Request) {
	if !s.staffAuthorized(r) {
		apiError(w, http.StatusForbidden, "forbidden", "staff access required")
		return
	}
	rows, err := s.store.OrdersByStatus("")
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not list orders")
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, o := range rows {
		v := orderView(o)
		if d, err := s.store.DepositByOrder(o.MemberID, o.ID); err == nil {
			v["deposit"] = depositView(d)
		}
		member, err := s.store.MemberByID(o.MemberID)
		if err == nil {
			v["member"] = map[string]any{"id": member.ID, "displayName": member.DisplayName, "tier": member.Tier}
		}
		out = append(out, v)
	}
	apiOK(w, http.StatusOK, map[string]any{"orders": out})
}

func (s *apiServer) getMembers(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireBespoke(w, r); !ok {
		return
	}
	members, err := s.store.Members()
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not list members")
		return
	}
	out := make([]map[string]any, 0, len(members))
	for _, m := range members {
		var prof map[string]any
		_ = json.Unmarshal([]byte(m.Profile), &prof)
		pub := publicProfile(m, prof)
		if pub == nil {
			continue
		}
		pub["id"] = m.ID
		out = append(out, pub)
	}
	apiOK(w, http.StatusOK, map[string]any{"members": out})
}

// getInvitations lists the invitations the member sent. Recipients see only
// the whitelisted profile fields.
func (s *apiServer) getInvitations(w http.ResponseWriter, r *http.Request) {
	m, ok := s.requireBespoke(w, r)
	if !ok {
		return
	}
	rows, err := s.store.InvitationsBy(m.ID)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not list invitations")
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, inv := range rows {
		if inv.Status != "sent" {
			continue
		}
		target, err := s.store.MemberByID(inv.ToID)
		if err != nil {
			continue
		}
		name := target.DisplayName
		out = append(out, map[string]any{
			"id": inv.ID, "toId": inv.ToID, "toName": name, "reason": inv.Reason,
			"message": inv.Message, "status": inv.Status, "createdAt": inv.CreatedAt.Format(time.RFC3339),
		})
	}
	apiOK(w, http.StatusOK, map[string]any{"invitations": out})
}

// getReservations returns the member's active booking and event RSVPs.
func (s *apiServer) getReservations(w http.ResponseWriter, r *http.Request) {
	m, ok := s.requireBespoke(w, r)
	if !ok {
		return
	}
	res, err := s.store.ActiveReservation(m.ID)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not read the reservation")
		return
	}
	var current any
	if err == nil {
		current = reservationView(res)
	}
	rsvps, err := s.store.RSVPs(m.ID)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not read RSVPs")
		return
	}
	if rsvps == nil {
		rsvps = []string{}
	}
	apiOK(w, http.StatusOK, map[string]any{"reservation": current, "rsvps": rsvps})
}

func (s *apiServer) postInvitation(w http.ResponseWriter, r *http.Request) {
	m, ok := s.requireBespoke(w, r)
	if !ok {
		return
	}
	var in struct {
		ToID    string `json:"toId"`
		Reason  int    `json:"reason"`
		Message string `json:"message"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	target, err := s.store.MemberByID(in.ToID)
	if err != nil || target.Tier != store.TierBespoke || target.ID == m.ID {
		apiError(w, http.StatusBadRequest, "invalid_input", "recipient not found")
		return
	}
	var prof map[string]any
	_ = json.Unmarshal([]byte(target.Profile), &prof)
	if prof["accept"] != true {
		apiError(w, http.StatusForbidden, "invitations_closed", "recipient does not accept invitations")
		return
	}
	if in.Reason < 0 || in.Reason > 2 || utf8.RuneCountInString(in.Message) > 220 {
		apiError(w, http.StatusBadRequest, "invalid_input", "invalid invitation")
		return
	}
	id, err := store.NewID()
	if err != nil {
		apiError(w, http.StatusInternalServerError, "id_error", "could not allocate an invitation")
		return
	}
	err = s.store.InsertInvitation(store.Invitation{
		ID: id, FromID: m.ID, ToID: target.ID, Reason: in.Reason,
		Message: strings.TrimSpace(in.Message), CreatedAt: time.Now(),
	})
	if errors.Is(err, store.ErrTaken) {
		apiError(w, http.StatusConflict, "already_invited", "an invitation is already open")
		return
	}
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not save the invitation")
		return
	}
	apiOK(w, http.StatusCreated, map[string]any{"id": id, "status": "sent"})
}

func (s *apiServer) deleteInvitation(w http.ResponseWriter, r *http.Request, id string) {
	m, ok := s.requireBespoke(w, r)
	if !ok {
		return
	}
	removed, err := s.store.WithdrawInvitation(m.ID, id)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not withdraw the invitation")
		return
	}
	if !removed {
		apiError(w, http.StatusNotFound, "not_found", "invitation not found")
		return
	}
	apiOK(w, http.StatusOK, map[string]any{"id": id, "status": "withdrawn"})
}

func (s *apiServer) getSlots(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireBespoke(w, r); !ok {
		return
	}
	destination := r.URL.Query().Get("destination")
	date := r.URL.Query().Get("date")
	if destination == "" || date == "" {
		apiError(w, http.StatusBadRequest, "invalid_input", "destination and date are required")
		return
	}
	if _, err := time.Parse("2006-01-02", date); err != nil {
		apiError(w, http.StatusBadRequest, "invalid_input", "date must be YYYY-MM-DD")
		return
	}
	if _, err := s.store.Destination(destination); errors.Is(err, store.ErrNotFound) {
		apiError(w, http.StatusNotFound, "not_found", "destination not found")
		return
	}
	taken, err := s.store.TakenSlots(destination, date)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not list slots")
		return
	}
	apiOK(w, http.StatusOK, map[string]any{"destination": destination, "date": date, "taken": taken})
}

// validVisitDate accepts calendar days from tomorrow to 90 days out, counted
// in the venue's own time zone.
func validVisitDate(d store.Destination, date string) bool {
	loc, err := time.LoadLocation(d.TZ)
	if err != nil {
		return false
	}
	day, err := time.ParseInLocation("2006-01-02", date, loc)
	if err != nil {
		return false
	}
	now := time.Now().In(loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	return !day.Before(today.AddDate(0, 0, 1)) && !day.After(today.AddDate(0, 0, 90))
}

// validVisitSlot reports whether a start time is offered at the venue.
func validVisitSlot(d store.Destination, slot string) bool {
	var slots []string
	_ = json.Unmarshal([]byte(d.Slots), &slots)
	for _, s := range slots {
		if s == slot {
			return true
		}
	}
	return false
}

func (s *apiServer) postReservation(w http.ResponseWriter, r *http.Request) {
	m, ok := s.requireBespoke(w, r)
	if !ok {
		return
	}
	var in struct {
		Destination string `json:"destination"`
		Date        string `json:"date"`
		Slot        string `json:"slot"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	d, err := s.store.Destination(in.Destination)
	if errors.Is(err, store.ErrNotFound) {
		apiError(w, http.StatusNotFound, "not_found", "destination not found")
		return
	}
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not check the destination")
		return
	}
	if !validVisitDate(d, in.Date) || !validVisitSlot(d, in.Slot) {
		apiError(w, http.StatusBadRequest, "invalid_input", "invalid date or slot")
		return
	}
	now := time.Now()
	id, err := store.NewID()
	if err != nil {
		apiError(w, http.StatusInternalServerError, "id_error", "could not allocate a reservation")
		return
	}
	err = s.store.InsertReservation(store.Reservation{
		ID: id, MemberID: m.ID, Destination: in.Destination, Date: in.Date, Slot: in.Slot, CreatedAt: now,
	})
	if errors.Is(err, store.ErrSlotTaken) {
		apiError(w, http.StatusConflict, "slot_taken", "this time is no longer available")
		return
	}
	if errors.Is(err, store.ErrTaken) {
		apiError(w, http.StatusConflict, "already_booked", "you already have an active booking")
		return
	}
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not save the reservation")
		return
	}
	apiOK(w, http.StatusCreated, map[string]any{
		"reservation": map[string]any{"id": id, "destination": in.Destination, "date": in.Date, "slot": in.Slot, "status": "active"},
	})
}

func reservationView(r store.Reservation) map[string]any {
	return map[string]any{
		"id": r.ID, "destination": r.Destination, "date": r.Date, "slot": r.Slot,
		"status": r.Status, "createdAt": r.CreatedAt.Format(time.RFC3339),
	}
}

func (s *apiServer) patchReservation(w http.ResponseWriter, r *http.Request, id string) {
	m, ok := s.requireBespoke(w, r)
	if !ok {
		return
	}
	var in struct {
		Date string `json:"date"`
		Slot string `json:"slot"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	current, err := s.store.Reservation(m.ID, id)
	if errors.Is(err, store.ErrNotFound) {
		apiError(w, http.StatusNotFound, "not_found", "reservation not found")
		return
	}
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not read the reservation")
		return
	}
	d, err := s.store.Destination(current.Destination)
	if err != nil || !validVisitDate(d, in.Date) || !validVisitSlot(d, in.Slot) {
		apiError(w, http.StatusBadRequest, "invalid_input", "invalid date or slot")
		return
	}
	err = s.store.MoveReservation(m.ID, id, in.Date, in.Slot)
	if errors.Is(err, store.ErrNotFound) {
		apiError(w, http.StatusNotFound, "not_found", "reservation not found")
		return
	}
	if errors.Is(err, store.ErrTaken) {
		apiError(w, http.StatusConflict, "slot_taken", "this time is no longer available")
		return
	}
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not reschedule")
		return
	}
	apiOK(w, http.StatusOK, map[string]any{"date": in.Date, "slot": in.Slot, "status": "active"})
}

func (s *apiServer) deleteReservation(w http.ResponseWriter, r *http.Request, id string) {
	m, ok := s.requireBespoke(w, r)
	if !ok {
		return
	}
	removed, err := s.store.CancelReservation(m.ID, id)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not cancel the reservation")
		return
	}
	if !removed {
		apiError(w, http.StatusNotFound, "not_found", "reservation not found")
		return
	}
	apiOK(w, http.StatusOK, map[string]any{"id": id, "status": "cancelled"})
}

func (s *apiServer) postRSVP(w http.ResponseWriter, r *http.Request, eventID string) {
	m, ok := s.requireBespoke(w, r)
	if !ok {
		return
	}
	var in struct {
		Attending bool `json:"attending"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	if eventID != "viewing" && eventID != "dinner" {
		apiError(w, http.StatusNotFound, "not_found", "event not found")
		return
	}
	if err := s.store.SetRSVP(m.ID, eventID, in.Attending); err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not save RSVP")
		return
	}
	apiOK(w, http.StatusOK, map[string]any{"eventId": eventID, "attending": in.Attending})
}

// Calibration contact fields mirror src/Contact.jsx. Personal reflections
// (evolutionSince/Moment/Goal) are intentionally excluded: they are kept only
// in the browser for the current visit and never persisted or logged.
type calibrationContactInput struct {
	FullName      string `json:"fullName"`
	PreferredName string `json:"preferredName"`
	DateOfBirth   string `json:"dateOfBirth"`
	Gender        string `json:"gender"`
	Country       string `json:"country"`
	City          string `json:"city"`
	Phone         string `json:"phone"`
	Email         string `json:"email"`
	Language      string `json:"language"`
	Channel       string `json:"channel"`
	Window        string `json:"window"`
	TimeZone      string `json:"timeZone"`
}

var contactGenders = map[string]bool{"": true, "female": true, "male": true, "nonbinary": true, "other": true, "undisclosed": true}
var contactChannels = map[string]bool{"phone": true, "email": true}
var contactWindows = map[string]bool{"any": true, "09:00 – 12:00": true, "12:00 – 15:00": true, "15:00 – 18:00": true, "18:00 – 20:00": true}

func validISOCountry(code string) bool {
	return code == "GB" || code == "CN" || code == "HK" || code == "US" || code == "JP" || code == "SG" || code == "CH" || code == "DE" || code == "FR" || code == "AU" || code == "CA" || code == "AE" || code == "TW"
}

func validISOZone(z string) bool {
	if z == "" {
		return false
	}
	_, err := time.LoadLocation(z)
	return err == nil
}

func validContactDOB(s string) bool {
	if s == "" {
		return true
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil || t.Format("2006-01-02") != s {
		return false
	}
	today := time.Now().UTC().Format("2006-01-02")
	return s <= today
}

func (s *apiServer) getCalibrationContact(w http.ResponseWriter, r *http.Request) {
	m, ok := s.requireAuth(w, r)
	if !ok {
		return
	}
	if m.ContactJSON == "" {
		apiOK(w, http.StatusOK, map[string]any{"contact": nil})
		return
	}
	var c map[string]any
	if err := json.Unmarshal([]byte(m.ContactJSON), &c); err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not read contact details")
		return
	}
	apiOK(w, http.StatusOK, map[string]any{"contact": c})
}

func (s *apiServer) putCalibrationContact(w http.ResponseWriter, r *http.Request) {
	m, ok := s.requireAuth(w, r)
	if !ok {
		return
	}
	var in calibrationContactInput
	if !decodeBody(w, r, &in) {
		return
	}
	trim := func(v string) string { return strings.TrimSpace(v) }
	in.FullName, in.PreferredName, in.DateOfBirth, in.Gender = trim(in.FullName), trim(in.PreferredName), trim(in.DateOfBirth), trim(in.Gender)
	in.Country, in.City, in.Phone, in.Email = trim(in.Country), trim(in.City), trim(in.Phone), trim(in.Email)
	in.Language, in.Channel, in.Window, in.TimeZone = trim(in.Language), trim(in.Channel), trim(in.Window), trim(in.TimeZone)
	if utf8.RuneCountInString(in.FullName) < 1 || utf8.RuneCountInString(in.FullName) > 90 || strings.IndexFunc(in.FullName, unicode.IsLetter) < 0 {
		apiError(w, http.StatusBadRequest, "invalid_input", "full name is required")
		return
	}
	if utf8.RuneCountInString(in.PreferredName) > 60 || !validContactDOB(in.DateOfBirth) || !contactGenders[in.Gender] {
		apiError(w, http.StatusBadRequest, "invalid_input", "invalid optional personal details")
		return
	}
	if !validISOCountry(in.Country) || utf8.RuneCountInString(in.City) < 1 || utf8.RuneCountInString(in.City) > 90 {
		apiError(w, http.StatusBadRequest, "invalid_input", "country and city are required")
		return
	}
	if len(in.Phone) > 40 || !strings.HasPrefix(in.Phone, "+") || strings.ContainsAny(in.Phone, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ") {
		apiError(w, http.StatusBadRequest, "invalid_input", "phone must be in international format")
		return
	}
	digits := 0
	for i, r := range in.Phone {
		if i == 0 && r == '+' {
			continue
		}
		if r >= '0' && r <= '9' {
			digits++
		} else if r != ' ' && r != '	' && r != '-' && r != '.' && r != '(' && r != ')' {
			apiError(w, http.StatusBadRequest, "invalid_input", "invalid phone number")
			return
		}
	}
	if digits < 7 || digits > 15 {
		apiError(w, http.StatusBadRequest, "invalid_input", "phone number length is invalid")
		return
	}
	if !validEmail(in.Email) {
		apiError(w, http.StatusBadRequest, "invalid_input", "valid email is required")
		return
	}
	if utf8.RuneCountInString(in.Language) < 1 || utf8.RuneCountInString(in.Language) > 40 || !contactChannels[in.Channel] || !contactWindows[in.Window] || !validISOZone(in.TimeZone) {
		apiError(w, http.StatusBadRequest, "invalid_input", "invalid contact preferences")
		return
	}
	b, err := json.Marshal(in)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not encode contact details")
		return
	}
	if err := s.store.SaveCalibrationContact(m.ID, string(b)); err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not save contact details")
		return
	}
	_ = s.store.AddAudit(m.ID, "calibration.contact", m.ID, "")
	apiOK(w, http.StatusOK, map[string]any{"contact": in})
}

// getBookingRequest / putBookingRequest store the v18.4 calibration booking
// preferences (scope, design, hospital and consent) for the owner only. No
// health reports or private reflection answers are ever saved here.
func (s *apiServer) getBookingRequest(w http.ResponseWriter, r *http.Request) {
	m, ok := s.requireAuth(w, r)
	if !ok {
		return
	}
	var out map[string]any
	if m.RequestJSON != "" {
		_ = json.Unmarshal([]byte(m.RequestJSON), &out)
	}
	if out == nil {
		out = map[string]any{}
	}
	apiOK(w, http.StatusOK, map[string]any{"booking": out})
}

var bookingAllowedKeys = map[string]bool{
	"scopeSeen": true, "designDone": true, "visitDone": true, "letter": true,
	"visor": true, "suit": true, "pod": true, "discuss": true, "notes": true,
	"hospital": true, "alternative": true, "day": true, "flex": true, "slot": true,
}

func (s *apiServer) putBookingRequest(w http.ResponseWriter, r *http.Request) {
	m, ok := s.requireAuth(w, r)
	if !ok {
		return
	}
	var in map[string]any
	if !decodeBody(w, r, &in) {
		return
	}
	clean := map[string]any{}
	for k, v := range in {
		if !bookingAllowedKeys[k] {
			continue
		}
		switch x := v.(type) {
		case bool:
			clean[k] = x
		case float64:
			if x >= 0 && x <= 100 && x == float64(int(x)) {
				clean[k] = int(x)
			}
		case string:
			limit := 120
			if k == "notes" {
				limit = 350
			}
			if len([]rune(x)) <= limit {
				clean[k] = strings.TrimSpace(x)
			}
		default:
			apiError(w, http.StatusBadRequest, "invalid_input", "invalid booking value")
			return
		}
	}
	if in["day"] != nil && !validContactDOB(fmt.Sprint(in["day"])) {
		apiError(w, http.StatusBadRequest, "invalid_input", "invalid visit date")
		return
	}
	b, err := json.Marshal(clean)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not encode booking request")
		return
	}
	if err := s.store.SaveBookingRequest(m.ID, string(b)); err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not save booking request")
		return
	}
	apiOK(w, http.StatusOK, map[string]any{"booking": clean})
}
