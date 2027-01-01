package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"se-server/internal/store"
)

type testEnv struct {
	t      *testing.T
	api    *apiServer
	server *httptest.Server
	client *http.Client
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	dir := t.TempDir()
	db := filepath.Join(dir, "se.db")
	st, err := store.Open(db)
	if err != nil {
		t.Fatal(err)
	}
	if err := loadContent(); err != nil {
		t.Fatal(err)
	}
	if err := loadHospitals(); err != nil {
		t.Fatal(err)
	}
	if err := st.SeedContent(seedDestinations, seedEvents); err != nil {
		t.Fatal(err)
	}
	api := &apiServer{store: st, cfg: apiConfig{
		sessionSecret: []byte("test-secret-not-for-production"),
		staffToken:    "staff-test-token",
		sessionTTL:    86400000000000,
		siteURL:       "http://127.0.0.1",
		bank: bankInfo{
			Beneficiary: "SecondEvolution Pte. Ltd.", BankName: "Test Bank",
			Account: "000-000-0000", Swift: "TESTXX", Note: "quote your reference",
		},
	}, limiter: newAttemptLimiter(), rates: newTestRateService(7.0, 50000)}
	ac, err := loadAuthConfig("http://127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	api.auth = ac
	srv := httptest.NewServer(http.HandlerFunc(api.handle))
	jar, _ := cookiejar.New(nil)
	t.Cleanup(func() { srv.Close(); st.Close() })
	return &testEnv{t: t, api: api, server: srv, client: &http.Client{Jar: jar}}
}

func (e *testEnv) do(method, path string, body any, headers map[string]string) (int, map[string]any, *http.Response) {
	e.t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			e.t.Fatal(err)
		}
	}
	req, err := http.NewRequest(method, e.server.URL+path, &buf)
	if err != nil {
		e.t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(csrfHeader, csrfValue)
	req.Header.Set(csrfHeaderSE, "web")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := e.client.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer res.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(res.Body).Decode(&out)
	return res.StatusCode, out, res
}

// register creates a member with a name and contact only; no verification.
func (e *testEnv) register(name, contact string) map[string]any {
	// Auth is now Google/Passkey; seed a member and sign-in cookie directly to
	// test protected API behaviour without an external authenticator.
	id, err := store.NewID()
	if err != nil {
		e.t.Fatal(err)
	}
	m, err := e.api.store.CreateMember(id, contact, name)
	if err != nil {
		e.t.Fatalf("register %s: %v", contact, err)
	}
	tok, err := randomToken()
	if err != nil {
		e.t.Fatal(err)
	}
	if err := e.api.store.CreateSession(e.api.tokenHash(tok), m.ID, time.Now().Add(time.Hour)); err != nil {
		e.t.Fatal(err)
	}
	u, _ := url.Parse(e.server.URL)
	e.client.Jar.SetCookies(u, []*http.Cookie{{Name: "se_session", Value: tok}})
	return e.api.memberView(m)
}

func (e *testEnv) login(contact, name string) map[string]any {
	// Re-issue a session for the existing member matching contact + name.
	ms, err := e.api.store.Members()
	if err != nil {
		e.t.Fatal(err)
	}
	for _, m := range ms {
		if m.Email == contact && m.DisplayName == name {
			tok, err := randomToken()
			if err != nil {
				e.t.Fatal(err)
			}
			if err := e.api.store.CreateSession(e.api.tokenHash(tok), m.ID, time.Now().Add(time.Hour)); err != nil {
				e.t.Fatal(err)
			}
			u, _ := url.Parse(e.server.URL)
			e.client.Jar.SetCookies(u, []*http.Cookie{{Name: "se_session", Value: tok}})
			return e.api.memberView(m)
		}
	}
	e.t.Fatalf("login not found: %s %s", contact, name)
	return nil
}

func (e *testEnv) staff(method, path string, body any) (int, map[string]any) {
	status, out, _ := e.do(method, path, body, map[string]string{"X-Staff-Token": e.api.cfg.staffToken})
	return status, out
}

func rawString(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func errCode(out map[string]any) string {
	if e, ok := out["error"].(map[string]any); ok {
		if c, ok := e["code"].(string); ok {
			return c
		}
	}
	return ""
}

// placeAndPay creates an order for the signed-in member and verifies its
// deposit as staff, returning the order view and the calibration view.
func (e *testEnv) placeAndPay(key string, canopy int) (map[string]any, map[string]any, string) {
	e.t.Helper()
	status, out, _ := e.do(http.MethodPost, "/orders", map[string]any{"canopy": canopy}, map[string]string{"Idempotency-Key": key})
	if status != http.StatusCreated {
		e.t.Fatalf("order: %d %v", status, out)
	}
	inv := out["deposit"].(map[string]any)["invoice"].(string)
	status, out = e.staff(http.MethodPost, "/staff/confirm/"+inv, map[string]any{"verified": true, "amountCNY": 700000, "ref": "BANK-" + key})
	if status != http.StatusOK {
		e.t.Fatalf("confirm: %d %v", status, out)
	}
	return out["order"].(map[string]any), out["calibration"].(map[string]any), inv
}

func TestPublicRoutesNeverLeakProtectedContent(t *testing.T) {
	e := newTestEnv(t)
	for _, path := range []string{"/content", "/media/canopies", "/media/se-spiber", "/partners/spiber/stories", "/me", "/members", "/destinations", "/events", "/baseline", "/assessment", "/orders", "/calibration/hospitals", "/me/calibration"} {
		status, _, _ := e.do(http.MethodGet, path, nil, nil)
		if status != http.StatusUnauthorized {
			t.Fatalf("%s should be 401: %d", path, status)
		}
	}
	for _, path := range []string{"/commissions", "/orders", "/invitations", "/reservations", "/me/visibility", "/baseline/records"} {
		method := http.MethodPost
		if path == "/me/visibility" {
			method = http.MethodPatch
		}
		status, out, _ := e.do(method, path, map[string]any{}, nil)
		if status != http.StatusUnauthorized {
			t.Fatalf("%s %s should be 401: %d %v", method, path, status, out)
		}
	}
	// Media path traversal is rejected.
	status, _, _ := e.do(http.MethodGet, "/media/..%2fcontent", nil, nil)
	if status != http.StatusUnauthorized && status != http.StatusNotFound {
		t.Fatalf("traversal media should be refused: %d", status)
	}
	// Staff routes are closed without the token.
	for _, path := range []string{"/staff/deposits", "/staff/calibrations", "/staff/orders"} {
		status, out, _ := e.do(http.MethodGet, path, nil, map[string]string{"X-Staff-Token": "wrong"})
		if status != http.StatusForbidden || errCode(out) != "forbidden" {
			t.Fatalf("%s should be 403: %d %v", path, status, out)
		}
	}
}

func TestCSRFRequired(t *testing.T) {
	e := newTestEnv(t)
	status, out, _ := e.do(http.MethodPost, "/auth/passkey/register/begin", map[string]any{}, map[string]string{csrfHeader: "", csrfHeaderSE: ""})
	if status != http.StatusForbidden || errCode(out) != "forbidden" {
		t.Fatalf("expected CSRF 403: %d %v", status, out)
	}
	status, out, _ = e.do(http.MethodPost, "/auth/google/start", map[string]any{"intent": "register", "route": "private", "locale": "zh-CN"}, map[string]string{csrfHeader: "", csrfHeaderSE: ""})
	if status != http.StatusForbidden || errCode(out) != "forbidden" {
		t.Fatalf("expected CSRF 403 on google start: %d %v", status, out)
	}
}

func TestContentAndProtectedPages(t *testing.T) {
	e := newTestEnv(t)
	e.register("Reader", "reader@example.test")
	status, out, _ := e.do(http.MethodGet, "/content", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("content: %d %v", status, out)
	}
	content := out["content"].(map[string]any)
	if len(content["news"].([]any)) != 7 || len(content["papers"].([]any)) != 6 || len(content["partners"].([]any)) != 6 {
		t.Fatalf("unexpected content counts: news=%d papers=%d partners=%d", len(content["news"].([]any)), len(content["papers"].([]any)), len(content["partners"].([]any)))
	}
	product := content["product"].(map[string]any)
	if product["priceUSD"].(float64) != 1000000 || product["priceCNY"].(float64) != 7000000 || product["priceBTC"].(float64) != 20 || product["depositPercent"].(float64) != 10 {
		t.Fatalf("server price/deposit: %v", product)
	}
	if product["usdCny"].(float64) != 7.0 || product["btcUsd"].(float64) != 50000 || product["rateUpdatedAt"] == "" {
		t.Fatalf("server rates: %v", product)
	}
	status, out, _ = e.do(http.MethodGet, "/rates", nil, nil)
	if status != http.StatusOK || out["priceUSD"].(float64) != 1000000 || out["priceCNY"].(float64) != 7000000 || out["priceBTC"].(float64) != 20 || out["stale"].(bool) {
		t.Fatalf("rates endpoint: %d %v", status, out)
	}
	cal := product["calibration"].(map[string]any)
	if len(cal["scope"].([]any)) != 5 || len(cal["canopies"].([]any)) != 3 {
		t.Fatalf("calibration content: %v", cal)
	}
	ns := product["neurasilk"].(map[string]any)
	if ns["techCount"].(map[string]any)["zh"] != "720+" {
		t.Fatalf("techCount compact: %v", ns["techCount"])
	}
	status, out, _ = e.do(http.MethodGet, "/partners/spiber/stories", nil, nil)
	if status != http.StatusOK || len(out["entries"].([]any)) != 1 {
		t.Fatalf("partner stories: %d %v", status, out)
	}
	status, _, resp := e.do(http.MethodGet, "/media/canopies", nil, nil)
	if status != http.StatusOK || resp.Header.Get("Content-Type") != "image/webp" || resp.Header.Get("Cache-Control") != "private, no-store" {
		t.Fatalf("media: %d %v", status, resp.Header)
	}
	// Hospitals are visible to signed-in members and validated at startup.
	status, out, _ = e.do(http.MethodGet, "/calibration/hospitals", nil, nil)
	if status != http.StatusOK || len(out["hospitals"].([]any)) != 9 {
		t.Fatalf("hospitals: %d %v", status, out)
	}
	for _, h := range out["hospitals"].([]any) {
		u := h.(map[string]any)["url"].(string)
		if !strings.HasPrefix(u, "https://") {
			t.Fatalf("hospital link must be https: %s", u)
		}
	}
	// Registered members cannot enter bespoke routes.
	for _, path := range []string{"/members", "/slots?destination=shanghai&date=2027-01-01", "/destinations", "/events"} {
		status, out, _ := e.do(http.MethodGet, path, nil, nil)
		if status != http.StatusForbidden || errCode(out) != "forbidden" {
			t.Fatalf("%s should be 403: %d %v", path, status, out)
		}
	}
	if status, out := e.staff(http.MethodGet, "/staff/calibrations", nil); status != http.StatusOK || len(out["calibrations"].([]any)) != 0 {
		t.Fatalf("no calibration before deposit: %d %v", status, out)
	}
}

func TestDepositFlowCreatesCalibrationAndUpgrades(t *testing.T) {
	e := newTestEnv(t)
	me := e.register("Alex Lin", "alex@example.test")
	firstNo := me["memberNo"]

	// No calibration record before payment.
	status, out, _ := e.do(http.MethodGet, "/me/calibration", nil, nil)
	if status != http.StatusNotFound || errCode(out) != "calibration_not_started" {
		t.Fatalf("calibration before deposit: %d %v", status, out)
	}

	// Creating an order is idempotent on the key and yields a pending invoice
	// with server amounts; placing an order does not upgrade.
	key := "order-key-000001"
	status, out, _ = e.do(http.MethodPost, "/orders", map[string]any{"canopy": 1}, map[string]string{"Idempotency-Key": key})
	if status != http.StatusCreated {
		t.Fatalf("order: %d %v", status, out)
	}
	o := out["order"].(map[string]any)
	inv := out["deposit"].(map[string]any)["invoice"].(string)
	if o["unitCNY"].(float64) != 7000000 || o["totalCNY"].(float64) != 7000000 || o["depositCNY"].(float64) != 700000 || o["balanceCNY"].(float64) != 6300000 {
		t.Fatalf("server amounts not enforced: %v", o)
	}
	if out["bank"].(map[string]any)["account"] != "000-000-0000" {
		t.Fatalf("bank details missing: %v", out["bank"])
	}
	if !strings.HasPrefix(inv, "SE-") {
		t.Fatalf("invoice format: %q", inv)
	}
	status, out, _ = e.do(http.MethodPost, "/orders", map[string]any{"canopy": 1}, map[string]string{"Idempotency-Key": key})
	if status != http.StatusOK || out["order"].(map[string]any)["id"] != o["id"] {
		t.Fatalf("idempotency failed: %d %v", status, out)
	}
	// Re-posting with a new key reuses the pending order instead of duplicating,
	// and updates the canopy.
	status, out, _ = e.do(http.MethodPost, "/orders", map[string]any{"canopy": 2}, map[string]string{"Idempotency-Key": "order-key-000002"})
	if status != http.StatusOK || out["order"].(map[string]any)["id"] != o["id"] || out["order"].(map[string]any)["canopy"].(float64) != 2 {
		t.Fatalf("pending order should be reused and updated: %d %v", status, out)
	}
	status, out, _ = e.do(http.MethodGet, "/me", nil, nil)
	if out["me"].(map[string]any)["tier"] != store.TierRegistered {
		t.Fatalf("placing an order must not upgrade: %v", out)
	}

	// The member reports the transfer; this still does not upgrade.
	status, out, _ = e.do(http.MethodPost, "/orders/"+o["id"].(string)+"/transfer", nil, nil)
	if status != http.StatusOK || out["received"] != "noticed" || out["order"].(map[string]any)["transferNoticed"] != true {
		t.Fatalf("transfer notice: %d %v", status, out)
	}
	status, out, _ = e.do(http.MethodGet, "/me", nil, nil)
	if out["me"].(map[string]any)["tier"] != store.TierRegistered {
		t.Fatalf("transfer notice must not upgrade: %v", out)
	}

	// Staff list shows the invoice with the notice flag and masked member info.
	status, out = e.staff(http.MethodGet, "/staff/deposits", nil)
	if status != http.StatusOK {
		t.Fatalf("staff deposits: %d", status)
	}
	found := false
	for _, d := range out["deposits"].([]any) {
		dm := d.(map[string]any)
		if dm["invoice"] == inv {
			found = true
			if dm["status"] != "pending" || dm["transferNoticed"] != true || dm["depositCNY"].(float64) != 700000 {
				t.Fatalf("unexpected deposit listing: %v", dm)
			}
		}
	}
	if !found {
		t.Fatalf("invoice %s not listed: %v", inv, out)
	}

	// Wrong or missing amount is rejected and nothing changes.
	for _, body := range []map[string]any{
		{"verified": true, "amountCNY": 499999, "ref": "X"},
		{"verified": true, "amountCNY": 7000000, "ref": "X"},
		{"verified": false, "amountCNY": 700000, "ref": "X"},
		{"amountCNY": 700000, "ref": "X"},
	} {
		status, out = e.staff(http.MethodPost, "/staff/confirm/"+inv, body)
		if status != http.StatusBadRequest {
			t.Fatalf("confirm %v should be rejected: %d %v", body, status, out)
		}
	}
	status, out, _ = e.do(http.MethodGet, "/me", nil, nil)
	if out["me"].(map[string]any)["tier"] != store.TierRegistered {
		t.Fatalf("rejected confirmation must not upgrade: %v", out)
	}

	// Verified amount settles the invoice, upgrades the account in place and
	// creates exactly one calibration record awaiting contact.
	status, out = e.staff(http.MethodPost, "/staff/confirm/"+inv, map[string]any{"verified": true, "amountCNY": 700000, "ref": "BANK-0001"})
	if status != http.StatusOK || out["status"] != "paid" || out["repeated"] != false {
		t.Fatalf("confirm: %d %v", status, out)
	}
	cal := out["calibration"].(map[string]any)
	if cal["status"] != "awaitingContact" {
		t.Fatalf("calibration status: %v", cal)
	}
	// Repeating the confirmation is idempotent and creates no second record.
	status, out = e.staff(http.MethodPost, "/staff/confirm/"+inv, map[string]any{"verified": true, "amountCNY": 700000, "ref": "BANK-0001"})
	if status != http.StatusOK || out["status"] != "paid" || out["repeated"] != true {
		t.Fatalf("repeat confirm: %d %v", status, out)
	}
	if n, _ := e.api.store.AuditCount("deposit.verified"); n != 1 {
		t.Fatalf("expected exactly one deposit.verified audit event, got %d", n)
	}
	if n, _ := e.api.store.AuditCount("calibration.opened"); n != 1 {
		t.Fatalf("expected exactly one calibration.opened audit event, got %d", n)
	}
	status, out, _ = e.do(http.MethodGet, "/me", nil, nil)
	me = out["me"].(map[string]any)
	if me["tier"] != store.TierBespoke || me["memberNo"] != firstNo || me["canopy"].(float64) != 2 {
		t.Fatalf("upgrade should keep member number and canopy: %v", me)
	}
	calMe := me["calibration"].(map[string]any)
	if calMe["status"] != "awaitingContact" || calMe["preferences"].(map[string]any)["place"] != "" || calMe["preferences"].(map[string]any)["month"] != "any" {
		t.Fatalf("default preferences should be empty/flexible: %v", calMe)
	}
	// Placing another order after upgrade returns the confirmed order.
	status, out, _ = e.do(http.MethodPost, "/orders", map[string]any{"canopy": 0}, map[string]string{"Idempotency-Key": "order-key-after-pay"})
	if status != http.StatusOK || out["order"].(map[string]any)["status"] != "confirmed" || out["order"].(map[string]any)["canopy"].(float64) != 2 {
		t.Fatalf("confirmed order must not change: %d %v", status, out)
	}
	// Unverified staff token cannot confirm.
	status, _, _ = e.do(http.MethodPost, "/staff/confirm/"+inv, map[string]any{"verified": true, "amountCNY": 700000}, map[string]string{"X-Staff-Token": "wrong"})
	if status != http.StatusForbidden {
		t.Fatalf("wrong staff token should be 403: %d", status)
	}
}

func TestCalibrationPreferences(t *testing.T) {
	e := newTestEnv(t)
	e.register("Camille", "camille@example.test")
	_, cal, inv := e.placeAndPay("pref-order-0001", 0)
	id := cal["id"].(string)
	if cal["status"] != "awaitingContact" {
		t.Fatalf("initial status: %v", cal)
	}
	// Select hospital + month.
	status, out, _ := e.do(http.MethodPatch, "/me/calibration/"+id+"/preferences", map[string]any{"place": "tokyo", "month": "2027-03", "version": 1}, nil)
	if status != http.StatusOK {
		t.Fatalf("save preferences: %d %v", status, out)
	}
	c := out["calibration"].(map[string]any)
	pref := c["preferences"].(map[string]any)
	if pref["place"] != "tokyo" || pref["month"] != "2027-03" || c["version"].(float64) != 2 || c["status"] != "awaitingContact" {
		t.Fatalf("preferences not saved: %v", c)
	}
	// Stale version is rejected without changing anything.
	status, out, _ = e.do(http.MethodPatch, "/me/calibration/"+id+"/preferences", map[string]any{"place": "zurich", "month": "any", "version": 1}, nil)
	if status != http.StatusConflict || errCode(out) != "version_conflict" {
		t.Fatalf("stale version: %d %v", status, out)
	}
	// Unknown hospital and bad month are rejected.
	status, out, _ = e.do(http.MethodPatch, "/me/calibration/"+id+"/preferences", map[string]any{"place": "atlantis", "month": "any", "version": 2}, nil)
	if status != http.StatusBadRequest {
		t.Fatalf("unknown hospital: %d %v", status, out)
	}
	status, out, _ = e.do(http.MethodPatch, "/me/calibration/"+id+"/preferences", map[string]any{"place": "", "month": "2000-01", "version": 2}, nil)
	if status != http.StatusBadRequest {
		t.Fatalf("past month: %d %v", status, out)
	}
	// Clearing preferences keeps the service, tier and deposit untouched.
	status, out, _ = e.do(http.MethodPatch, "/me/calibration/"+id+"/preferences", map[string]any{"place": "", "month": "any", "version": 2}, nil)
	if status != http.StatusOK {
		t.Fatalf("clear preferences: %d %v", status, out)
	}
	c = out["calibration"].(map[string]any)
	if c["preferences"].(map[string]any)["place"] != "" || c["preferences"].(map[string]any)["month"] != "any" || c["status"] != "awaitingContact" || c["version"].(float64) != 3 {
		t.Fatalf("clear should only reset preferences: %v", c)
	}
	status, out, _ = e.do(http.MethodGet, "/me", nil, nil)
	if out["me"].(map[string]any)["tier"] != store.TierBespoke {
		t.Fatalf("tier changed after clearing preferences: %v", out)
	}
	status, out, _ = e.do(http.MethodGet, "/orders", nil, nil)
	if len(out["orders"].([]any)) != 1 || out["orders"].([]any)[0].(map[string]any)["deposit"].(map[string]any)["status"] != "paid" {
		t.Fatalf("deposit changed after clearing preferences: %v", out)
	}
	_ = inv
	// A registered member cannot reach preferences; another member cannot read it.
	if status, _, _ := e.do(http.MethodPost, "/auth/logout", nil, nil); status != http.StatusOK {
		t.Fatal("logout failed")
	}
	e.register("Other", "other@example.test")
	status, out, _ = e.do(http.MethodGet, "/me/calibration/"+id, nil, nil)
	if status != http.StatusForbidden {
		t.Fatalf("registered member: %d %v", status, out)
	}
	status, out, _ = e.do(http.MethodPatch, "/me/calibration/"+id+"/preferences", map[string]any{"place": "tokyo", "month": "any", "version": 1}, nil)
	if status != http.StatusForbidden {
		t.Fatalf("registered member cannot edit: %d %v", status, out)
	}
}

func TestMembersCannotReadEachOthersData(t *testing.T) {
	e := newTestEnv(t)
	e.register("A", "a@example.test")
	order, cal, inv := e.placeAndPay("member-a-order-01", 0)
	calID := cal["id"].(string)
	if status, _, _ := e.do(http.MethodPost, "/auth/logout", nil, nil); status != http.StatusOK {
		t.Fatal("logout a failed")
	}
	// Member B tries to read or change A's resources by identifier.
	b := e.register("B", "b@example.test")
	if b["tier"] != store.TierRegistered {
		t.Fatalf("second member must start registered: %v", b)
	}
	if status, out, _ := e.do(http.MethodGet, "/orders/"+order["id"].(string), nil, nil); status != http.StatusNotFound {
		t.Fatalf("member b must not read member a's order: %d %v", status, out)
	}
	if status, out, _ := e.do(http.MethodDelete, "/orders/"+order["id"].(string), nil, nil); status != http.StatusConflict {
		t.Fatalf("member b must not cancel member a's order: %d %v", status, out)
	}
	if status, out, _ := e.do(http.MethodPatch, "/orders/"+order["id"].(string), map[string]any{"canopy": 1}, nil); status != http.StatusNotFound {
		t.Fatalf("member b must not patch member a's order: %d %v", status, out)
	}
	if status, out, _ := e.do(http.MethodPost, "/orders/"+order["id"].(string)+"/transfer", nil, nil); status != http.StatusNotFound {
		t.Fatalf("member b must not notice transfer for member a: %d %v", status, out)
	}
	if status, out, _ := e.do(http.MethodGet, "/me/calibration", nil, nil); status != http.StatusNotFound {
		t.Fatalf("member b has no calibration: %d %v", status, out)
	}
	// Make B bespoke on its own account and confirm A's calibration and
	// preferences are unreachable.
	_, _, _ = e.placeAndPay("member-b-order-01", 1)
	if status, out, _ := e.do(http.MethodGet, "/me/calibration/"+calID, nil, nil); status != http.StatusNotFound {
		t.Fatalf("member b must not read member a's calibration: %d %v", status, out)
	}
	if status, out, _ := e.do(http.MethodPatch, "/me/calibration/"+calID+"/preferences", map[string]any{"place": "tokyo", "month": "any", "version": 1}, nil); status != http.StatusNotFound {
		t.Fatalf("member b must not edit member a's calibration: %d %v", status, out)
	}
	// Staff verification by an already-used invoice does not touch B.
	if status, out := e.staff(http.MethodPost, "/staff/confirm/"+inv, map[string]any{"verified": true, "amountCNY": 700000}); status != http.StatusOK || out["repeated"] != true {
		t.Fatalf("repeat staff confirm: %d %v", status, out)
	}
	// Member B's own listing never includes A's records; public profile never
	// includes contact details.
	status, out, _ := e.do(http.MethodGet, "/orders", nil, nil)
	if status != http.StatusOK || len(out["orders"].([]any)) != 1 {
		t.Fatalf("member b orders leaked: %d %v", status, out)
	}
	_, out, _ = e.do(http.MethodGet, "/me", nil, nil)
	if strings.Contains(rawString(out), "a@example.test") || strings.Contains(rawString(out), "b@example.test") {
		t.Fatalf("self view must not include full contact: %s", rawString(out))
	}
}

func TestCancelOrderReleasesActiveOrder(t *testing.T) {
	e := newTestEnv(t)
	e.register("Cancel", "cancel@example.test")
	status, out, _ := e.do(http.MethodPost, "/orders", map[string]any{"canopy": 0}, map[string]string{"Idempotency-Key": "cancel-order-01"})
	if status != http.StatusCreated {
		t.Fatalf("order: %d", status)
	}
	firstID := out["order"].(map[string]any)["id"].(string)
	inv := out["deposit"].(map[string]any)["invoice"].(string)
	status, _, _ = e.do(http.MethodDelete, "/orders/"+firstID, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("cancel: %d", status)
	}
	// Confirming a cancelled order's invoice is refused.
	status, out = e.staff(http.MethodPost, "/staff/confirm/"+inv, map[string]any{"verified": true, "amountCNY": 700000})
	if status != http.StatusConflict {
		t.Fatalf("cancelled invoice confirm: %d %v", status, out)
	}
	// Patching a cancelled order is refused; a new order is allowed.
	status, out, _ = e.do(http.MethodPatch, "/orders/"+firstID, map[string]any{"canopy": 1}, nil)
	if status != http.StatusConflict {
		t.Fatalf("patch cancelled order: %d %v", status, out)
	}
	status, out, _ = e.do(http.MethodPost, "/orders", map[string]any{"canopy": 1}, map[string]string{"Idempotency-Key": "cancel-order-02"})
	if status != http.StatusCreated || out["order"].(map[string]any)["id"] == firstID {
		t.Fatalf("new order after cancel: %d %v", status, out)
	}
}

func TestOrderCanopyPatchConflictAfterStaffConfirm(t *testing.T) {
	e := newTestEnv(t)
	e.register("Race", "race@example.test")
	status, out, _ := e.do(http.MethodPost, "/orders", map[string]any{"canopy": 0}, map[string]string{"Idempotency-Key": "race-order-0001"})
	if status != http.StatusCreated {
		t.Fatalf("order: %d %v", status, out)
	}
	orderID := out["order"].(map[string]any)["id"].(string)
	inv := out["deposit"].(map[string]any)["invoice"].(string)
	// A pending order can be changed.
	status, out, _ = e.do(http.MethodPatch, "/orders/"+orderID, map[string]any{"canopy": 2}, nil)
	if status != http.StatusOK || out["order"].(map[string]any)["canopy"].(float64) != 2 {
		t.Fatalf("patch pending: %d %v", status, out)
	}
	// Staff verify the receipt (another device may have submitted the transfer).
	status, out = e.staff(http.MethodPost, "/staff/confirm/"+inv, map[string]any{"verified": true, "amountCNY": 700000, "ref": "BANK-RACE"})
	if status != http.StatusOK {
		t.Fatalf("confirm: %d %v", status, out)
	}
	// A stale device still thinks the order is placed and tries to change the
	// canopy: the server must refuse with a conflict and report the confirmed
	// order rather than silently succeeding or rewriting the paid order.
	status, out, _ = e.do(http.MethodPatch, "/orders/"+orderID, map[string]any{"canopy": 1}, nil)
	if status != http.StatusConflict || errCode(out) != "order_decided" {
		t.Fatalf("patch after confirm must conflict: %d %v", status, out)
	}
	if o, ok := out["order"].(map[string]any); !ok || o["canopy"].(float64) != 2 || o["status"] != "confirmed" {
		t.Fatalf("conflict should return the current confirmed order: %v", out)
	}
	// Re-posting a new order with a different canopy after confirmation must
	// not alter the confirmed order either.
	status, out, _ = e.do(http.MethodPost, "/orders", map[string]any{"canopy": 1}, map[string]string{"Idempotency-Key": "race-order-0002"})
	if status != http.StatusOK || out["order"].(map[string]any)["canopy"].(float64) != 2 || out["order"].(map[string]any)["status"] != "confirmed" {
		t.Fatalf("post after confirm must keep the confirmed order: %d %v", status, out)
	}
	status, out, _ = e.do(http.MethodGet, "/me", nil, nil)
	if out["me"].(map[string]any)["tier"] != store.TierBespoke || out["me"].(map[string]any)["canopy"].(float64) != 2 {
		t.Fatalf("member state changed by stale canopy update: %v", out)
	}
}

func TestReservationsAndIsolation(t *testing.T) {
	e := newTestEnv(t)
	e.register("Owner", "owner@example.test")
	_, cal, _ := e.placeAndPay("owner-order-0001", 0)
	id := cal["id"].(string)
	if id == "" {
		t.Fatal("calibration id missing")
	}
	if status, _, _ := e.do(http.MethodPost, "/auth/logout", nil, nil); status != http.StatusOK {
		t.Fatal("logout failed")
	}
	e.register("Other", "other@example.test")
	_, _, _ = e.placeAndPay("other-order-0001", 0)

	// Visit date is validated against the venue time zone.
	loc := mustLocation("Asia/Tokyo")
	now := time.Now().In(loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	date := today.AddDate(0, 0, 12).Format("2006-01-02")
	body := map[string]any{"destination": "tokyo", "date": date, "slot": "10:00"}
	status, out, _ := e.do(http.MethodPost, "/reservations", body, nil)
	if status != http.StatusCreated {
		t.Fatalf("reserve: %d %v", status, out)
	}
	status, out, _ = e.do(http.MethodGet, "/slots?destination=tokyo&date="+date, nil, nil)
	if status != http.StatusOK || len(out["taken"].([]any)) != 1 {
		t.Fatalf("slots: %d %v", status, out)
	}
	// A second active booking is refused for the same member.
	status, out, _ = e.do(http.MethodPost, "/reservations", map[string]any{"destination": "tokyo", "date": date, "slot": "14:30"}, nil)
	if status != http.StatusConflict || errCode(out) != "already_booked" {
		t.Fatalf("second booking: %d %v", status, out)
	}
	// Rescheduling then cancelling frees the slot.
	status, out, _ = e.do(http.MethodPatch, "/reservations/"+reservationID(t, e), map[string]any{"date": date, "slot": "14:30"}, nil)
	if status != http.StatusOK {
		t.Fatalf("reschedule: %d %v", status, out)
	}
	rid := reservationID(t, e)
	status, _, _ = e.do(http.MethodDelete, "/reservations/"+rid, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("cancel booking: %d", status)
	}
	// The freed slot can be booked again by the member.
	if status, out, _ := e.do(http.MethodPost, "/reservations", map[string]any{"destination": "tokyo", "date": date, "slot": "14:30"}, nil); status != http.StatusCreated {
		t.Fatalf("reserve freed slot: %d %v", status, out)
	}
	if status, _, _ := e.do(http.MethodPatch, "/reservations/"+rid, map[string]any{"date": date, "slot": "10:00"}, nil); status != http.StatusNotFound {
		t.Fatalf("cancelled reservation should not be patchable: %d", status)
	}
	// Events and RSVP.
	status, out, _ = e.do(http.MethodGet, "/events", nil, nil)
	if status != http.StatusOK || len(out["events"].([]any)) != 2 {
		t.Fatalf("events: %d %v", status, out)
	}
	status, _, _ = e.do(http.MethodPost, "/rsvps/viewing", map[string]any{"attending": true}, nil)
	if status != http.StatusOK {
		t.Fatalf("rsvp: %d", status)
	}
	status, out, _ = e.do(http.MethodGet, "/reservations", nil, nil)
	if status != http.StatusOK || len(out["rsvps"].([]any)) != 1 {
		t.Fatalf("rsvps: %d %v", status, out)
	}
}

func reservationID(t *testing.T, e *testEnv) string {
	t.Helper()
	status, out, _ := e.do(http.MethodGet, "/reservations", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("reservations: %d", status)
	}
	if out["reservation"] == nil {
		return ""
	}
	return out["reservation"].(map[string]any)["id"].(string)
}

func TestBilingualContentAndEditorialValidation(t *testing.T) {
	if err := loadContent(); err != nil {
		t.Fatal(err)
	}
	if err := loadHospitals(); err != nil {
		t.Fatal(err)
	}
	if len(siteContent.News) != 7 || len(siteContent.Papers) != 6 || len(siteContent.Partners) != 6 || len(siteContent.Frontiers) != 72 {
		t.Fatalf("unexpected counts")
	}
	for _, p := range siteContent.Papers {
		if p.DOI == "" {
			t.Fatalf("paper %s has no DOI", p.ID)
		}
	}
	for _, p := range siteContent.Partners {
		if _, ok := mediaBytes(p.Photo.ID); !ok {
			t.Fatalf("partner %s photo missing", p.ID)
		}
	}
	if len(hospitalList) != 9 {
		t.Fatalf("expected 9 hospitals, got %d", len(hospitalList))
	}
	if hospitalHosts["evil.example"] {
		t.Fatal("unexpected host in allowlist")
	}
}

func TestVisitDateAndSlotValidation(t *testing.T) {
	d := store.Destination{ID: "tokyo", TZ: "Asia/Tokyo", Slots: `["10:00","14:30","18:00"]`}
	now := time.Now().In(mustLocation("Asia/Tokyo"))
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	day := func(n int) string { return today.AddDate(0, 0, n).Format("2006-01-02") }
	for _, tc := range []struct {
		date string
		ok   bool
	}{
		{day(0), false}, {day(1), true}, {day(30), true}, {day(90), true}, {day(91), false},
		{"2027-13-40", false}, {"", false},
	} {
		if got := validVisitDate(d, tc.date); got != tc.ok {
			t.Fatalf("validVisitDate(%q) = %v, want %v", tc.date, got, tc.ok)
		}
	}
	if validVisitSlot(d, "09:00") || validVisitSlot(d, "") || !validVisitSlot(d, "14:30") {
		t.Fatal("slot validation is wrong")
	}
}

func mustLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

func TestDepositAmountsAndBankView(t *testing.T) {
	deposit, balance := depositAmounts(cnyPrice(newTestRateService(7.0, 50000).snapshot()))
	if deposit != 700000 || balance != 6300000 {
		t.Fatalf("deposit/balance: %d %d", deposit, balance)
	}
	if !validPreferenceMonth(time.Now().Format("2006-01")) {
		t.Fatal("current month should be valid")
	}
	if validPreferenceMonth("2000-01") {
		t.Fatal("past month should be invalid")
	}
	if validPreferenceMonth(time.Now().AddDate(0, 8, 0).Format("2006-01")) {
		t.Fatal("too-far month should be invalid")
	}
}

func TestContactNormalizationAndMasking(t *testing.T) {
	for in, want := range map[string]string{
		"  Alice@Example.TEST ": "alice@example.test",
		"+86 138-0000-0000":     "+8613800000000",
		"wx_id-01":              "wx_id-01",
	} {
		got, ok := normalizeContact(in)
		if !ok || got != want {
			t.Fatalf("normalizeContact(%q) = %q,%v want %q", in, got, ok, want)
		}
	}
	for _, bad := range []string{"", "a b", "x@y", "123", strings.Repeat("a", 130)} {
		if _, ok := normalizeContact(bad); ok {
			t.Fatalf("normalizeContact(%q) should fail", bad)
		}
	}
	if maskContact("alex@example.test") != "al***@example.test" || maskContact("+8613800000000") != "+861********00" {
		t.Fatalf("maskContact: %q %q", maskContact("alex@example.test"), maskContact("+8613800000000"))
	}
}

func TestMigrateV7MembersTableAllowsContactOnlyAccounts(t *testing.T) {
	dir := t.TempDir()
	db := filepath.Join(dir, "legacy.db")
	// Build the previous edition's members table by hand: email was declared
	// UNIQUE, which allows only one empty email.
	raw, err := sql.Open("sqlite", db)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Exec(`CREATE TABLE members (
		id TEXT PRIMARY KEY,
		member_no TEXT NOT NULL UNIQUE,
		email TEXT NOT NULL UNIQUE COLLATE NOCASE,
		display_name TEXT NOT NULL,
		tier TEXT NOT NULL DEFAULT 'registered' CHECK (tier IN ('registered', 'bespoke')),
		profile TEXT NOT NULL DEFAULT '{}',
		created_at TEXT NOT NULL,
		upgraded_at TEXT
	)`); err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Exec(`INSERT INTO members (id, member_no, email, display_name, created_at) VALUES ('legacy1', 'ABCDEF0123456789ABCDEF0123456789', 'legacy@example.test', 'Legacy', '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if err := raw.Close(); err != nil {
		t.Fatal(err)
	}
	// Opening through the store rebuilds the table, keeps the account and lets
	// contact-only accounts (empty email column) coexist.
	st, err := store.Open(db)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if m, err := st.MemberByContact("legacy@example.test"); err != nil || m.DisplayName != "Legacy" || m.Tier != store.TierRegistered {
		t.Fatalf("existing member lost: %v %v", m, err)
	}
	for _, id := range []string{"c1", "c2"} {
		if _, err := st.CreateMember(id, "", "Contact "+id); err != nil {
			t.Fatalf("contact-only member %s: %v", id, err)
		}
	}
}

func TestCalibrationContactOwnerOnly(t *testing.T) {
	e := newTestEnv(t)
	a := e.register("Alice", "alice@example.test")
	b := e.register("Bob", "bob@example.test")
	_ = b
	if status, out, _ := e.do(http.MethodGet, "/me/calibration/contact", nil, nil); status != http.StatusOK || out["contact"] != nil {
		t.Fatalf("empty contact: %d %v", status, out)
	}
	body := map[string]any{
		"fullName": "Alice Smith", "preferredName": "Alice", "dateOfBirth": "1988-03-10", "gender": "undisclosed",
		"country": "GB", "city": "London", "phone": "+44 7700 900128", "email": "alice@example.test",
		"language": "English", "channel": "phone", "window": "15:00 – 18:00", "timeZone": "Europe/London",
	}
	if status, _, _ := e.do(http.MethodPut, "/me/calibration/contact", body, map[string]string{csrfHeader: "", csrfHeaderSE: ""}); status != http.StatusForbidden {
		t.Fatalf("csrf: %d", status)
	}
	status, out, raw := e.do(http.MethodPut, "/me/calibration/contact", body, nil)
	if status != http.StatusOK || out["contact"] == nil {
		t.Fatalf("save contact: %d %v", status, out)
	}
	if strings.Contains(rawString(map[string]any{"raw": raw}), "evolution") {
		t.Fatal("reflections must never be logged")
	}
	if status, out, _ := e.do(http.MethodGet, "/me/calibration/contact", nil, nil); status != http.StatusOK || out["contact"].(map[string]any)["phone"] != "+44 7700 900128" {
		t.Fatalf("read contact: %d %v", status, out)
	}
	if status, out, _ := e.do(http.MethodGet, "/me", nil, nil); status != http.StatusOK || out["me"].(map[string]any)["visitContact"] == nil {
		t.Fatalf("visit contact missing in me: %d %v", status, out)
	}
	if status, out, _ := e.do(http.MethodPut, "/me/calibration/contact", map[string]any{
		"fullName": "Bad", "country": "ZZ", "city": "London", "phone": "+44 7700 900128", "email": "bad@example.test",
		"language": "English", "channel": "phone", "window": "any", "timeZone": "Europe/London",
	}, nil); status != http.StatusBadRequest {
		t.Fatalf("invalid country: %d %v", status, out)
	}
	if status, _, _ := e.do(http.MethodGet, "/staff/orders", nil, map[string]string{"X-Staff-Token": "staff-test-token"}); status != http.StatusOK {
		t.Fatalf("staff route: %d", status)
	}
	_ = a
}
