package main

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strings"
	"time"
)

type googleIDTokenClaims struct {
	Iss   string `json:"iss"`
	Sub   string `json:"sub"`
	Aud   string `json:"aud"`
	Exp   int64  `json:"exp"`
	Iat   int64  `json:"iat"`
	Nonce string `json:"nonce"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

type googleJWKSet struct {
	Keys []googleJWK `json:"keys"`
}

type googleJWK struct {
	Kid string `json:"kid"`
	Kty string `json:"kty"`
	Use string `json:"use"`
	Alg string `json:"alg"`
	N   string `json:"n"`
	E   string `json:"e"`
}

var googleJWKSURL = "https://www.googleapis.com/oauth2/v3/certs"

func fetchGoogleJWKS(ctx context.Context) ([]googleJWK, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, googleJWKSURL, nil)
	if err != nil {
		return nil, err
	}
	res, err := (&http.Client{Timeout: 8 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("jwks status %d", res.StatusCode)
	}
	var set googleJWKSet
	if err := json.NewDecoder(io.LimitReader(res.Body, 128<<10)).Decode(&set); err != nil {
		return nil, err
	}
	return set.Keys, nil
}

// verifyGoogleIDToken verifies the RS256 signature against Google's published
// JWKS, plus issuer, audience, expiry and nonce.
func verifyGoogleIDToken(ctx context.Context, raw, clientID, nonce string) (*googleIDTokenClaims, error) {
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return nil, errors.New("malformed id token")
	}
	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, err
	}
	var header struct {
		Alg string `json:"alg"`
		Kid string `json:"kid"`
	}
	if err := json.Unmarshal(headerBytes, &header); err != nil || header.Alg != "RS256" || header.Kid == "" {
		return nil, errors.New("unsupported id token header")
	}
	keys, err := fetchGoogleJWKS(ctx)
	if err != nil {
		return nil, err
	}
	var key googleJWK
	found := false
	for _, k := range keys {
		if k.Kid == header.Kid && k.Kty == "RSA" && (k.Use == "sig" || k.Use == "") && (k.Alg == "RS256" || k.Alg == "") {
			key, found = k, true
			break
		}
	}
	if !found {
		return nil, errors.New("signing key not found")
	}
	nBytes, err := base64.RawURLEncoding.DecodeString(key.N)
	if err != nil {
		return nil, err
	}
	eBytes, err := base64.RawURLEncoding.DecodeString(key.E)
	if err != nil || len(eBytes) == 0 || len(eBytes) > 8 {
		return nil, errors.New("invalid RSA exponent")
	}
	var exp uint64
	for _, b := range eBytes {
		exp = exp<<8 | uint64(b)
	}
	pub := &rsa.PublicKey{N: new(big.Int).SetBytes(nBytes), E: int(exp)}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return nil, err
	}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if err := rsa.VerifyPKCS1v15(pub, crypto.SHA256, digest[:], sig); err != nil {
		return nil, errors.New("invalid id token signature")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, err
	}
	var c googleIDTokenClaims
	if err := json.Unmarshal(payload, &c); err != nil {
		return nil, err
	}
	if c.Iss != "https://accounts.google.com" && c.Iss != "accounts.google.com" {
		return nil, errors.New("invalid issuer")
	}
	if c.Aud != clientID {
		return nil, errors.New("invalid audience")
	}
	if c.Exp <= time.Now().Unix() || c.Iat > time.Now().Unix()+60 {
		return nil, errors.New("id token expired or not yet valid")
	}
	if nonce != "" && subtleCompare(c.Nonce, nonce) != 1 {
		return nil, errors.New("nonce mismatch")
	}
	if c.Sub == "" {
		return nil, errors.New("missing subject")
	}
	return &c, nil
}

func subtleCompare(a, b string) int {
	if len(a) != len(b) {
		return 0
	}
	var v byte
	for i := 0; i < len(a); i++ {
		v |= a[i] ^ b[i]
	}
	if v == 0 {
		return 1
	}
	return 0
}

var _ = binary.BigEndian
