package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"se-server/internal/store"
)

// priceKit is the legacy add-on price in CNY. The complete system price is
// fixed in USD (priceSystemUSD) and converted to CNY at live rates.
const priceKit = 5999

// maxQty keeps the total well inside int64 and matches a plausible enquiry.
const maxQty = 1000

// csrfHeader is required on every mutating request. A cross-site form post
// cannot set a custom header without a preflight, so this blocks CSRF.
const csrfHeader = "X-Requested-With"
const csrfValue = "se"

// style describes one Cocoon style.
type style struct {
	ID    string
	ZH    string
	EN    string
	Price int64
}

var styles = []style{
	{ID: "system", ZH: "天丝茧服整套系统", EN: "SE Cocoon System"},
}

func lookupStyle(id string) (style, bool) {
	for _, s := range styles {
		if s.ID == id {
			return s, true
		}
	}
	return style{}, false
}

type createRequestInput struct {
	Style   string       `json:"style"`
	Qty     *json.Number `json:"qty"`
	Client  string       `json:"client"`
	City    string       `json:"city"`
	Contact string       `json:"contact"`
	Notes   string       `json:"notes"`
	Lang    string       `json:"lang"`
	Local   bool         `json:"local"`
}

type requestJSON struct {
	ID        string `json:"id"`
	Style     string `json:"style"`
	Qty       int    `json:"qty"`
	Client    string `json:"client"`
	City      string `json:"city"`
	Contact   string `json:"contact"`
	Notes     string `json:"notes"`
	Local     bool   `json:"local"`
	TotalCNY  int64  `json:"totalCNY"`
	Text      string `json:"text"`
	CreatedAt string `json:"createdAt"`
}

func (s *server) createRequest(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get(csrfHeader) != csrfValue {
		writeError(w, http.StatusForbidden, "forbidden", "missing "+csrfHeader+" header")
		return
	}

	var in createRequestInput
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
	if err := dec.Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "bad_json", "request body must be JSON")
		return
	}

	// v4 is a single complete system; the client no longer sends a style.
	// Accept an empty style and any legacy value as the one system.
	if in.Style == "" {
		in.Style = "system"
	}
	st, ok := lookupStyle(in.Style)
	if !ok {
		st = styles[0]
	}
	st.Price = s.api.systemPriceCNY()
	if st.Price <= 0 {
		writeError(w, http.StatusServiceUnavailable, "rate_unavailable", "exchange rate unavailable")
		return
	}

	qty, err := parseQty(in.Qty)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_qty", err.Error())
		return
	}

	fields := []struct {
		name  string
		value *string
		max   int
	}{
		{"client", &in.Client, 90},
		{"city", &in.City, 70},
		{"contact", &in.Contact, 100},
		{"notes", &in.Notes, 800},
	}
	for _, f := range fields {
		v := strings.TrimSpace(*f.value)
		if utf8.RuneCountInString(v) > f.max {
			writeError(w, http.StatusBadRequest, "field_too_long", f.name+" exceeds "+strconv.Itoa(f.max)+" characters")
			return
		}
		*f.value = v
	}

	id, err := store.NewID()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "id_error", "could not allocate an identifier")
		return
	}

	en := in.Lang == "en"
	total := int64(qty) * st.Price
	created := time.Now().UTC()

	rec := store.Request{
		ID:        id,
		Style:     st.ID,
		Qty:       qty,
		Client:    in.Client,
		City:      in.City,
		Contact:   in.Contact,
		Notes:     in.Notes,
		Local:     in.Local,
		TotalCNY:  total,
		Text:      requestText(en, st, qty, total, in.Client, in.City, in.Contact, in.Notes),
		CreatedAt: created,
	}
	if err := s.store.Insert(rec); err != nil {
		writeError(w, http.StatusInternalServerError, "storage_error", "could not save the request")
		return
	}

	writeJSON(w, http.StatusCreated, requestJSON{
		ID:        rec.ID,
		Style:     rec.Style,
		Qty:       rec.Qty,
		Client:    rec.Client,
		City:      rec.City,
		Contact:   rec.Contact,
		Notes:     rec.Notes,
		Local:     rec.Local,
		TotalCNY:  rec.TotalCNY,
		Text:      rec.Text,
		CreatedAt: created.Format(time.RFC3339),
	})
}

func parseQty(n *json.Number) (int, error) {
	if n == nil {
		return 0, errors.New("quantity is required")
	}
	qty, err := strconv.Atoi(n.String())
	if err != nil || qty < 1 {
		return 0, errors.New("quantity must be a whole number of at least 1")
	}
	if qty > maxQty {
		return 0, errors.New("quantity must not exceed " + strconv.Itoa(maxQty))
	}
	return qty, nil
}

// requestText renders the shareable bespoke request sheet.
func requestText(en bool, st style, qty int, total int64, client, city, contact, notes string) string {
	var brand, title string
	var unitLabel, qtyLabel, totalLabel, clientLabel, cityLabel, contactLabel, notesLabel, foot string
	var includedLabel, included string

	if en {
		brand, title = "SecondEvolution (SE)", "Custom request"
		unitLabel, qtyLabel, totalLabel = "System price", "Quantity (sets)", "Estimated total"
		clientLabel, cityLabel, contactLabel, notesLabel = "Client", "Delivery city", "Contact", "Preferences"
		foot = "For discussion only. Specifications, deployment and timing to be confirmed."
		includedLabel = "Included"
		included = "Full-coverage sensing suit (hood, face mask, gloves), cocoon sleeping bag with oxygen chamber and data port, filament data cable, compute unit and on-site deployment"
	} else {
		brand, title = "第二次进化 SecondEvolution (SE)", "天丝茧服 · 定制需求单"
		unitLabel, qtyLabel, totalLabel = "整套单价", "数量（套）", "按定价合计"
		clientLabel, cityLabel, contactLabel, notesLabel = "称呼或机构", "交付城市", "联系方式", "定制需求"
		foot = "本单用于沟通需求，尺寸、部署条件与交期另行确认。"
		includedLabel = "全套包括"
		included = "贴身采集服（织帽、面罩、分指手套）、茧状睡袋（含氧舱与数据接口）、丝状数据线、算力设备及本地部署"
	}

	name := st.ZH
	if en {
		name = st.EN
	}

	values := []string{
		cash(st.Price, en),
		included,
		strconv.Itoa(qty),
		cash(total, en),
		client, city, contact, notes,
	}
	rowLabels := []string{unitLabel, includedLabel, qtyLabel, totalLabel, clientLabel, cityLabel, contactLabel, notesLabel}

	out := make([]string, 0, len(values)+4)
	out = append(out, brand+"   "+title+" · "+name, "")
	for i, v := range values {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, rowLabels[i]+"   "+v)
		}
	}
	out = append(out, "", foot)
	return strings.Join(out, "\n")
}

// cash formats an amount the way the site does: ¥3,650,000 or CNY 3,650,000.
func cash(n int64, en bool) string {
	digits := strconv.FormatInt(n, 10)
	var b strings.Builder
	for i := 0; i < len(digits); i++ {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteByte(digits[i])
	}
	if en {
		return "CNY " + b.String()
	}
	return "¥" + b.String()
}

func unitSuffix(en bool) string {
	if en {
		return " per set"
	}
	return " / 套"
}
