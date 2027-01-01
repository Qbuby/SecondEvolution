package main

import (
	"crypto/subtle"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"se-server/internal/store"
)

// hospitals.json is the public list of proposed hospitals for Neural Map
// Calibration. It is embedded in the Go binary and served only to signed-in
// members; links are validated at startup.
//
//go:embed hospitals.json
var hospitalsJSON []byte

type hospital struct {
	ID       string    `json:"id"`
	City     bilingual `json:"city"`
	Name     bilingual `json:"name"`
	Services bilingual `json:"services"`
	Lon      float64   `json:"lon"`
	Lat      float64   `json:"lat"`
	URL      string    `json:"url"`
}

var hospitalList []hospital

// hospitalHosts is the allowlist of hospital websites. Every URL in
// hospitals.json must be HTTPS on one of these hosts.
var hospitalHosts = map[string]bool{
	"www.pumch.cn":                   true,
	"www.hksh.com":                   true,
	"www.h.u-tokyo.ac.jp":            true,
	"www.nuh.com.sg":                 true,
	"www.clevelandclinicabudhabi.ae": true,
	"www.usz.ch":                     true,
	"www.uclh.nhs.uk":                true,
	"www.massgeneral.org":            true,
	"www.svhs.org.au":                true,
}

func loadHospitals() error {
	if err := json.Unmarshal(hospitalsJSON, &hospitalList); err != nil {
		return fmt.Errorf("parse hospitals: %w", err)
	}
	seen := map[string]bool{}
	for _, h := range hospitalList {
		if h.ID == "" || seen[h.ID] {
			return fmt.Errorf("duplicate or empty hospital id %q", h.ID)
		}
		seen[h.ID] = true
		u, err := url.Parse(h.URL)
		if err != nil || u.Scheme != "https" || !hospitalHosts[u.Hostname()] {
			return fmt.Errorf("hospital %s: link must be HTTPS on an allowed host, got %q", h.ID, h.URL)
		}
		if h.Name.ZH == "" || h.Name.EN == "" || h.City.ZH == "" || h.City.EN == "" {
			return fmt.Errorf("hospital %s: missing bilingual name or city", h.ID)
		}
	}
	return nil
}

func hospitalByID(id string) (hospital, bool) {
	for _, h := range hospitalList {
		if h.ID == id {
			return h, true
		}
	}
	return hospital{}, false
}

// getCalibrationHospitals returns the reference hospital list. It is visible
// to signed-in members so the preference step can be read before a deposit.
func (s *apiServer) getCalibrationHospitals(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAuth(w, r); !ok {
		return
	}
	apiOK(w, http.StatusOK, map[string]any{"hospitals": hospitalList})
}

// ---------- request bodies ----------

type orderInput struct {
	Canopy *int `json:"canopy"`
}

func validCanopy(n *int) bool { return n != nil && *n >= 0 && *n <= 2 }

// depositView is the self view of a deposit invoice. Bank details are not
// stored on the server: the page directs members to the receiving account
// provided by their private adviser.
func depositView(d store.Deposit) map[string]any {
	return map[string]any{
		"invoice": d.Invoice, "orderId": d.OrderID, "depositCNY": d.DepositCNY,
		"balanceCNY": d.BalanceCNY, "status": d.Status, "purpose": d.Purpose,
		"createdAt": d.CreatedAt.Format(time.RFC3339),
	}
}

// calibrationView is the self view of the calibration service record.
func calibrationView(c store.Calibration) map[string]any {
	place := ""
	if c.Place != "" {
		place = c.Place
	}
	return map[string]any{
		"id": c.ID, "status": c.Status,
		"preferences": map[string]any{"place": place, "month": c.Month},
		"version":     c.Version,
		"createdAt":   c.CreatedAt, "updatedAt": c.UpdatedAt,
	}
}

// defaultDepositPercent is the 10% deposit stated on the public pages.
func depositAmounts(total int64) (deposit, balance int64) {
	deposit = total / 10
	balance = total - deposit
	return
}

// newInvoice returns a short reference the member can quote in a bank
// transfer. It is derived from the order identifier (uppercase, 16 chars).
func newInvoice(orderID string) string {
	s := strings.ToUpper(orderID)
	if len(s) > 12 {
		s = s[:12]
	}
	return "SE-" + s
}

func (s *apiServer) postOrder(w http.ResponseWriter, r *http.Request) {
	m, ok := s.requireAuth(w, r)
	if !ok {
		return
	}
	key := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if len(key) < 8 || len(key) > 128 {
		apiError(w, http.StatusBadRequest, "invalid_input", "Idempotency-Key header is required")
		return
	}
	var in orderInput
	if !decodeBody(w, r, &in) {
		return
	}
	if !validCanopy(in.Canopy) {
		apiError(w, http.StatusBadRequest, "invalid_input", "valid canopy is required")
		return
	}
	// The price, deposit and balance are fixed on the server; the client cannot
	// set tier, price or amounts. The USD list price is converted to CNY at the
	// live rate and frozen into the order when it is created.
	unitCNY := s.systemPriceCNY()
	if unitCNY <= 0 {
		apiError(w, http.StatusServiceUnavailable, "rate_unavailable", "exchange rate unavailable")
		return
	}
	deposit, balance := depositAmounts(unitCNY)
	if existing, err := s.store.OrderByMemberKey(m.ID, key); err == nil {
		out := map[string]any{"order": orderView(existing), "me": s.memberView(m), "bank": s.bankView()}
		if d, err := s.store.DepositByOrder(m.ID, existing.ID); err == nil {
			out["deposit"] = depositView(d)
		}
		apiOK(w, http.StatusOK, out)
		return
	}
	// One order per member: a pending or confirmed order is updated or
	// settled, never duplicated. Cancelled orders allow a fresh attempt.
	if active, err := s.store.ActiveOrderForMember(m.ID); err == nil && active.ID != "" {
		if active.Canopy != *in.Canopy {
			if err := s.store.SetOrderCanopy(m.ID, active.ID, *in.Canopy); err != nil {
				if errors.Is(err, store.ErrOrderDecided) {
					// Another device or staff confirmed/cancelled the order between
					// the read and this write: report the current state instead.
					if fresh, ferr := s.store.OrderByID(m.ID, active.ID); ferr == nil {
						out := map[string]any{"order": orderView(fresh), "me": s.memberView(m), "bank": s.bankView(), "existing": true}
						if d, derr := s.store.DepositByOrder(m.ID, fresh.ID); derr == nil {
							out["deposit"] = depositView(d)
						}
						apiOK(w, http.StatusOK, out)
						return
					}
					apiError(w, http.StatusConflict, "order_decided", "the order can no longer be changed")
					return
				}
				apiError(w, http.StatusInternalServerError, "storage_error", "could not update the order")
				return
			}
			active.Canopy = *in.Canopy
		}
		out := map[string]any{"order": orderView(active), "me": s.memberView(m), "bank": s.bankView(), "existing": true}
		if d, err := s.store.DepositByOrder(m.ID, active.ID); err == nil {
			out["deposit"] = depositView(d)
		}
		apiOK(w, http.StatusOK, out)
		return
	}
	if confirmed, err := s.store.LatestOrderForMember(m.ID); err == nil && confirmed.Status == "confirmed" {
		out := map[string]any{"order": orderView(confirmed), "me": s.memberView(m), "bank": s.bankView(), "existing": true}
		if d, err := s.store.DepositByOrder(m.ID, confirmed.ID); err == nil {
			out["deposit"] = depositView(d)
		}
		apiOK(w, http.StatusOK, out)
		return
	}
	id, err := store.NewID()
	if err != nil {
		apiError(w, http.StatusInternalServerError, "id_error", "could not allocate an order")
		return
	}
	o := store.Order{
		ID: id, MemberID: m.ID, Canopy: *in.Canopy, UnitCNY: unitCNY, TotalCNY: unitCNY,
		DepositCNY: deposit, BalanceCNY: balance, PriceVersion: "v18.4", CreatedAt: time.Now(),
	}
	if err := s.store.InsertOrder(o, key); errors.Is(err, store.ErrTaken) {
		if existing, err := s.store.OrderByMemberKey(m.ID, key); err == nil {
			out := map[string]any{"order": orderView(existing), "me": s.memberView(m), "bank": s.bankView()}
			if d, err := s.store.DepositByOrder(m.ID, existing.ID); err == nil {
				out["deposit"] = depositView(d)
			}
			apiOK(w, http.StatusOK, out)
			return
		}
	}
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not save the order")
		return
	}
	dep := store.Deposit{
		Invoice: newInvoice(id), OrderID: id, MemberID: m.ID, DepositCNY: deposit, BalanceCNY: balance,
		Purpose: "NeuraSilk deposit", CreatedAt: time.Now(),
	}
	if err := s.store.InsertDeposit(dep); err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not save the deposit invoice")
		return
	}
	_ = s.store.AddAudit(m.ID, "order.created", id, "")
	apiOK(w, http.StatusCreated, map[string]any{"order": orderView(o), "me": s.memberView(m), "deposit": depositView(dep), "bank": s.bankView()})
}

// patchOrder updates the canopy while the order is still awaiting payment.
// It never changes tier or amounts.
func (s *apiServer) patchOrder(w http.ResponseWriter, r *http.Request, id string) {
	m, ok := s.requireAuth(w, r)
	if !ok {
		return
	}
	var in orderInput
	if !decodeBody(w, r, &in) {
		return
	}
	if !validCanopy(in.Canopy) {
		apiError(w, http.StatusBadRequest, "invalid_input", "valid canopy is required")
		return
	}
	o, err := s.store.OrderByID(m.ID, id)
	if errors.Is(err, store.ErrNotFound) {
		apiError(w, http.StatusNotFound, "not_found", "order not found")
		return
	}
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not read the order")
		return
	}
	if o.Status != "placed" {
		w.Header().Set("Cache-Control", "private, no-store")
		writeJSON(w, http.StatusConflict, map[string]any{
			"error": map[string]string{"code": "order_decided", "message": "the order can no longer be changed"},
			"order": orderView(o),
		})
		return
	}
	if err := s.store.SetOrderCanopy(m.ID, id, *in.Canopy); err != nil {
		if errors.Is(err, store.ErrOrderDecided) {
			// The order changed state between the read and the write (another
			// device or staff). Return both the conflict and the current order.
			current := orderView(o)
			if fresh, ferr := s.store.OrderByID(m.ID, id); ferr == nil {
				current = orderView(fresh)
			}
			w.Header().Set("Cache-Control", "private, no-store")
			writeJSON(w, http.StatusConflict, map[string]any{
				"error": map[string]string{"code": "order_decided", "message": "the order can no longer be changed"},
				"order": current,
			})
			return
		}
		apiError(w, http.StatusInternalServerError, "storage_error", "could not update the order")
		return
	}
	o.Canopy = *in.Canopy
	apiOK(w, http.StatusOK, map[string]any{"order": orderView(o)})
}

// postOrderTransfer records the member's report that the bank transfer has
// been sent. It does not settle anything: staff verify the receipt and call
// confirm. Repeating it is idempotent.
func (s *apiServer) postOrderTransfer(w http.ResponseWriter, r *http.Request, id string) {
	m, ok := s.requireAuth(w, r)
	if !ok {
		return
	}
	o, err := s.store.OrderByID(m.ID, id)
	if errors.Is(err, store.ErrNotFound) {
		apiError(w, http.StatusNotFound, "not_found", "order not found")
		return
	}
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not read the order")
		return
	}
	if o.Status == "cancelled" {
		apiError(w, http.StatusConflict, "order_decided", "the order has been cancelled")
		return
	}
	updated, err := s.store.MarkTransferNoticed(m.ID, id)
	if errors.Is(err, store.ErrNotFound) {
		// already confirmed by staff: report the current state
		out := map[string]any{"order": orderView(o), "received": "confirmed"}
		if d, err := s.store.DepositByOrder(m.ID, id); err == nil {
			out["deposit"] = depositView(d)
		}
		apiOK(w, http.StatusOK, out)
		return
	}
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not record the transfer notice")
		return
	}
	_ = s.store.AddAudit(m.ID, "transfer.noticed", id, "")
	out := map[string]any{"order": orderView(updated), "received": "noticed"}
	if d, err := s.store.DepositByOrder(m.ID, id); err == nil {
		out["deposit"] = depositView(d)
	}
	apiOK(w, http.StatusOK, out)
}

// getOrder returns the order with its deposit invoice and status.
func (s *apiServer) getOrder(w http.ResponseWriter, r *http.Request, id string) {
	m, ok := s.requireAuth(w, r)
	if !ok {
		return
	}
	o, err := s.store.OrderByID(m.ID, id)
	if errors.Is(err, store.ErrNotFound) {
		apiError(w, http.StatusNotFound, "not_found", "order not found")
		return
	}
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not read the order")
		return
	}
	body := map[string]any{"order": orderView(o)}
	if d, err := s.store.DepositByOrder(m.ID, id); err == nil {
		body["deposit"] = depositView(d)
	}
	apiOK(w, http.StatusOK, body)
}

// getMyCalibration returns the member's calibration record. A registered
// member has none until the deposit is verified: 404 with a clear code.
func (s *apiServer) getMyCalibration(w http.ResponseWriter, r *http.Request) {
	m, ok := s.requireAuth(w, r)
	if !ok {
		return
	}
	c, err := s.store.CalibrationByMember(m.ID)
	if errors.Is(err, store.ErrNotFound) {
		apiError(w, http.StatusNotFound, "calibration_not_started", "no calibration record yet")
		return
	}
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not read the calibration")
		return
	}
	apiOK(w, http.StatusOK, map[string]any{"calibration": calibrationView(c)})
}

func (s *apiServer) postMyCalibration(w http.ResponseWriter, r *http.Request) {
	m, ok := s.requireBespoke(w, r)
	if !ok {
		return
	}
	c, err := s.store.CalibrationByMember(m.ID)
	if errors.Is(err, store.ErrNotFound) {
		apiError(w, http.StatusNotFound, "calibration_not_started", "no calibration record yet")
		return
	}
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not read the calibration")
		return
	}
	apiOK(w, http.StatusOK, map[string]any{"calibration": calibrationView(c)})
}

// getMyCalibrationByID returns one calibration record owned by the member.
func (s *apiServer) getMyCalibrationByID(w http.ResponseWriter, r *http.Request, id string) {
	m, ok := s.requireBespoke(w, r)
	if !ok {
		return
	}
	c, err := s.store.CalibrationByID(m.ID, id)
	if errors.Is(err, store.ErrNotFound) {
		apiError(w, http.StatusNotFound, "not_found", "calibration not found")
		return
	}
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not read the calibration")
		return
	}
	apiOK(w, http.StatusOK, map[string]any{"calibration": calibrationView(c)})
}

// patchCalibrationPreferences stores the optional preferred hospital and
// month. An empty string clears the preference. This endpoint never accepts
// clinical data, provider status, tier or deposit changes.
func (s *apiServer) patchCalibrationPreferences(w http.ResponseWriter, r *http.Request, id string) {
	m, ok := s.requireBespoke(w, r)
	if !ok {
		return
	}
	var in struct {
		Place   *string `json:"place"`
		Month   *string `json:"month"`
		Version *int    `json:"version"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	c, err := s.store.CalibrationByID(m.ID, id)
	if errors.Is(err, store.ErrNotFound) {
		apiError(w, http.StatusNotFound, "not_found", "calibration not found")
		return
	}
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not read the calibration")
		return
	}
	place := c.Place
	month := c.Month
	if in.Place != nil {
		v := strings.TrimSpace(*in.Place)
		if v != "" {
			if _, ok := hospitalByID(v); !ok {
				apiError(w, http.StatusBadRequest, "invalid_input", "unknown hospital")
				return
			}
		}
		place = v
	}
	if in.Month != nil {
		v := strings.TrimSpace(*in.Month)
		if v == "" {
			v = "any"
		}
		if v != "any" {
			if !validPreferenceMonth(v) {
				apiError(w, http.StatusBadRequest, "invalid_input", "month must be within the next six months")
				return
			}
		}
		month = v
	}
	expected := c.Version
	if in.Version != nil {
		if *in.Version != c.Version {
			apiError(w, http.StatusConflict, "version_conflict", "the preferences were changed elsewhere; reload first")
			return
		}
	}
	updated, okUpdate, err := s.store.UpdateCalibrationPreferences(m.ID, id, place, month, expected)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not save preferences")
		return
	}
	if !okUpdate {
		apiError(w, http.StatusConflict, "version_conflict", "the preferences were changed elsewhere; reload first")
		return
	}
	_ = s.store.AddAudit(m.ID, "calibration.preferences", id, fmt.Sprintf("%s/%s", place, month))
	apiOK(w, http.StatusOK, map[string]any{"calibration": calibrationView(updated)})
}

// validPreferenceMonth accepts "YYYY-MM" from the current month up to six
// months ahead (venue-neutral, server clock).
func validPreferenceMonth(v string) bool {
	t, err := time.Parse("2006-01", v)
	if err != nil {
		return false
	}
	now := time.Now()
	cur := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	return !t.Before(cur) && t.Before(cur.AddDate(0, 7, 0))
}

// ---------- staff deposit verification ----------

// getStaffDeposits lists deposit invoices awaiting verification, optionally
// filtered by status (?status=pending|paid|all).
func (s *apiServer) getStaffDeposits(w http.ResponseWriter, r *http.Request) {
	if !s.staffAuthorized(r) {
		apiError(w, http.StatusForbidden, "forbidden", "staff access required")
		return
	}
	status := r.URL.Query().Get("status")
	if status == "all" {
		status = ""
	}
	rows, err := s.store.Deposits(status)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not list deposits")
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, d := range rows {
		v := depositView(d)
		if d.PaidAt != nil {
			v["paidAt"] = d.PaidAt.Format(time.RFC3339)
		}
		if o, err := s.store.OrderByID("", d.OrderID); err == nil {
			v["canopy"] = o.Canopy
			v["orderStatus"] = o.Status
			v["transferNoticed"] = o.TransferNoticed != nil
			if o.TransferNoticed != nil {
				v["transferNoticedAt"] = o.TransferNoticed.Format(time.RFC3339)
			}
		}
		if m, err := s.store.MemberByID(d.MemberID); err == nil {
			v["member"] = map[string]any{"id": m.ID, "displayName": m.DisplayName, "tier": m.Tier}
		}
		out = append(out, v)
	}
	apiOK(w, http.StatusOK, map[string]any{"deposits": out})
}

// postStaffConfirm records a verified bank transfer for an invoice. The
// request body carries the verified amount in CNY and an optional bank
// reference. An amount that does not match the invoice is rejected with
// `amount_mismatch` and nothing changes; such cases stay for manual review.
// Repeating the confirmation for a paid invoice is idempotent.
func (s *apiServer) postStaffConfirm(w http.ResponseWriter, r *http.Request, invoice string) {
	if !s.staffAuthorized(r) {
		apiError(w, http.StatusForbidden, "forbidden", "staff access required")
		return
	}
	var in struct {
		AmountCNY *int64 `json:"amountCNY"`
		Ref       string `json:"ref"`
		Verified  bool   `json:"verified"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	in.Ref = strings.TrimSpace(in.Ref)
	if len(in.Ref) > 80 || utf8.RuneCountInString(in.Ref) > 80 {
		apiError(w, http.StatusBadRequest, "invalid_input", "reference too long")
		return
	}
	d, err := s.store.DepositByInvoice(invoice)
	if errors.Is(err, store.ErrNotFound) {
		apiError(w, http.StatusNotFound, "not_found", "deposit invoice not found")
		return
	}
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not read the deposit")
		return
	}
	if !in.Verified || in.AmountCNY == nil {
		apiError(w, http.StatusBadRequest, "invalid_input", "verified amount and flag are required")
		return
	}
	if *in.AmountCNY != d.DepositCNY {
		apiError(w, http.StatusBadRequest, "amount_mismatch", "the received amount does not match the deposit invoice; keep it for manual review")
		return
	}
	verifiedBy := "staff"
	outcome, order, cal, err := s.store.ConfirmDeposit(invoice, verifiedBy, in.Ref, -1)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not confirm the deposit")
		return
	}
	switch outcome {
	case "missing":
		apiError(w, http.StatusNotFound, "not_found", "deposit invoice not found")
	case "cancelled":
		apiError(w, http.StatusConflict, "order_decided", "the order or deposit has been cancelled")
	case "paid", "already_paid":
		apiOK(w, http.StatusOK, map[string]any{
			"invoice": invoice, "status": "paid", "repeated": outcome == "already_paid",
			"order": orderView(order), "calibration": calibrationView(cal),
		})
	default:
		apiError(w, http.StatusInternalServerError, "storage_error", "unexpected confirmation state")
	}
}

// ---------- staff calibration follow-up ----------

// getStaffCalibrations lists calibration service records and their team task.
func (s *apiServer) getStaffCalibrations(w http.ResponseWriter, r *http.Request) {
	if !s.staffAuthorized(r) {
		apiError(w, http.StatusForbidden, "forbidden", "staff access required")
		return
	}
	rows, err := s.store.Calibrations()
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not list calibrations")
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, c := range rows {
		v := calibrationView(c)
		v["followup"] = c.Followup
		v["followupNote"] = c.FollowupNote
		if m, err := s.store.MemberByID(c.MemberID); err == nil {
			v["member"] = map[string]any{"id": m.ID, "displayName": m.DisplayName, "tier": m.Tier}
		}
		out = append(out, v)
	}
	apiOK(w, http.StatusOK, map[string]any{"calibrations": out})
}

// postStaffCalibrationFollowup lets staff assign or close the team task. It
// never changes the member's preferences, tier or deposit.
func (s *apiServer) postStaffCalibrationFollowup(w http.ResponseWriter, r *http.Request, id string) {
	if !s.staffAuthorized(r) {
		apiError(w, http.StatusForbidden, "forbidden", "staff access required")
		return
	}
	var in struct {
		Followup string `json:"followup"`
		Note     string `json:"note"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	if in.Followup != "pending" && in.Followup != "assigned" && in.Followup != "done" {
		apiError(w, http.StatusBadRequest, "invalid_input", "followup must be pending, assigned or done")
		return
	}
	if utf8.RuneCountInString(in.Note) > 300 {
		apiError(w, http.StatusBadRequest, "invalid_input", "note too long")
		return
	}
	ok, err := s.store.SetCalibrationFollowup(id, in.Followup, strings.TrimSpace(in.Note))
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not update the follow-up")
		return
	}
	if !ok {
		apiError(w, http.StatusNotFound, "not_found", "calibration not found")
		return
	}
	apiOK(w, http.StatusOK, map[string]any{"id": id, "followup": in.Followup})
}

// safeConstantEqual is used where a length-independent compare is wanted.
func safeConstantEqual(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
