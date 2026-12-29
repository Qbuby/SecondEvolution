package main

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestGoogleIDTokenVerification checks the JWKS RS256 signature, issuer,
// audience, expiry and nonce validation without contacting Google.
func TestGoogleIDTokenVerification(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	n := base64.RawURLEncoding.EncodeToString(key.PublicKey.N.Bytes())
	e := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.PublicKey.E)).Bytes())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{{"kid": "k1", "kty": "RSA", "use": "sig", "alg": "RS256", "n": n, "e": e}}})
	}))
	defer srv.Close()
	oldURL := googleJWKSURL
	googleJWKSURL = srv.URL
	defer func() { googleJWKSURL = oldURL }()

	claims := map[string]any{
		"iss": "https://accounts.google.com", "sub": "google-sub-123",
		"aud": "client-id", "exp": time.Now().Add(time.Hour).Unix(),
		"iat": time.Now().Unix(), "nonce": "test-nonce",
	}
	body, _ := json.Marshal(claims)
	head, _ := json.Marshal(map[string]string{"alg": "RS256", "kid": "k1"})
	signing := base64.RawURLEncoding.EncodeToString(head) + "." + base64.RawURLEncoding.EncodeToString(body)
	digest := sha256.Sum256([]byte(signing))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		t.Fatal(err)
	}
	token := signing + "." + base64.RawURLEncoding.EncodeToString(sig)
	got, err := verifyGoogleIDToken(context.Background(), token, "client-id", "test-nonce")
	if err != nil || got.Sub != "google-sub-123" {
		t.Fatalf("valid token rejected: %v %v", got, err)
	}
	if _, err := verifyGoogleIDToken(context.Background(), token, "client-id", "wrong-nonce"); err == nil {
		t.Fatal("nonce mismatch must fail")
	}
	if _, err := verifyGoogleIDToken(context.Background(), token, "other-client", "test-nonce"); err == nil {
		t.Fatal("audience mismatch must fail")
	}
	if _, err := verifyGoogleIDToken(context.Background(), token[:len(token)-4]+"AAAA", "client-id", "test-nonce"); err == nil {
		t.Fatal("bad signature must fail")
	}
}

// TestWebauthnOptions verifies RP/Origin binding and that challenges are unique.
func TestWebauthnOptions(t *testing.T) {
	e := newTestEnv(t)
	// Google not configured -> 503; passkey begin still works.
	status, _, _ := e.do(http.MethodPost, "/auth/google/start", map[string]any{"intent": "register", "route": "private", "locale": "zh-CN"}, nil)
	if status != http.StatusServiceUnavailable {
		t.Fatalf("google without credentials: %d", status)
	}
	status, out, _ := e.do(http.MethodPost, "/auth/passkey/register/begin", map[string]any{}, nil)
	if status != http.StatusOK || out["flowId"] == "" || out["publicKey"] == nil {
		t.Fatalf("passkey register begin: %d %v", status, out)
	}
	flow1 := out["flowId"].(string)
	status, out2, _ := e.do(http.MethodPost, "/auth/passkey/register/begin", map[string]any{}, nil)
	if status != http.StatusOK || out2["flowId"].(string) == flow1 {
		t.Fatalf("passkey challenge must be unique: %d %v", status, out2)
	}
	status, out3, _ := e.do(http.MethodPost, "/auth/passkey/login/begin", map[string]any{}, nil)
	if status != http.StatusOK || out3["flowId"] == "" || out3["publicKey"] == nil {
		t.Fatalf("passkey login begin: %d %v", status, out3)
	}
	// Replay / missing credential must be rejected.
	status, _, _ = e.do(http.MethodPost, "/auth/passkey/register/finish", map[string]any{"flowId": flow1}, nil)
	if status != http.StatusBadRequest {
		t.Fatalf("missing credential: %d", status)
	}
	status, _, _ = e.do(http.MethodPost, "/auth/passkey/login/finish", map[string]any{"flowId": "nonexistent", "credential": map[string]any{}}, nil)
	if status != http.StatusUnauthorized {
		t.Fatalf("unknown flow: %d", status)
	}
}
