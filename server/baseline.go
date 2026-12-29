package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"se-server/internal/store"
)

type recordInput struct {
	System     int    `json:"system"`
	Kind       string `json:"kind"`
	Item       string `json:"item"`
	Agency     string `json:"agency"`
	Date       string `json:"date"`
	Time       string `json:"time"`
	Method     string `json:"method"`
	Site       string `json:"site"`
	Value      string `json:"value"`
	Unit       string `json:"unit"`
	Range      string `json:"range"`
	Rate       string `json:"rate"`
	Channels   string `json:"channels"`
	Duration   string `json:"duration"`
	Instrument string `json:"instrument"`
	Reference  string `json:"reference"`
	Band       string `json:"band"`
	Ref        string `json:"ref"`
}

var numericValue = regexp.MustCompile(`^(?:[<>≤≥]=?\s*)?[+-]?(?:\d+\.?\d*|\.\d+)(?:[eE][-+]?\d+)?$`)
var positiveNumber = regexp.MustCompile(`^\d+(?:\.\d+)?$`)

func trimInput(in *recordInput) {
	in.Kind = strings.TrimSpace(in.Kind)
	for _, p := range []*string{&in.Item, &in.Agency, &in.Date, &in.Time, &in.Method, &in.Site, &in.Value, &in.Unit, &in.Range, &in.Rate, &in.Channels, &in.Duration, &in.Instrument, &in.Reference, &in.Band, &in.Ref} {
		*p = strings.TrimSpace(*p)
	}
}

func validRecord(in recordInput) bool {
	if in.System < 0 || in.System > 14 {
		return false
	}
	if in.Kind != "number" && in.Kind != "text" && in.Kind != "signal" {
		return false
	}
	need := []struct {
		v   string
		max int
		req bool
	}{
		{in.Item, 120, true}, {in.Agency, 160, true}, {in.Date, 10, true}, {in.Method, 120, true},
		{in.Site, 160, in.Kind == "signal"}, {in.Value, 1800, true},
		{in.Time, 16, false}, {in.Instrument, 120, false}, {in.Reference, 120, false},
		{in.Band, 80, false}, {in.Ref, 80, false}, {in.Range, 120, false},
	}
	for _, f := range need {
		if f.req && f.v == "" {
			return false
		}
		if utf8.RuneCountInString(f.v) > f.max {
			return false
		}
	}
	switch in.Kind {
	case "number":
		if in.Unit == "" || utf8.RuneCountInString(in.Unit) > 24 || !numericValue.MatchString(in.Value) {
			return false
		}
	case "signal":
		if !positiveNumber.MatchString(in.Rate) || !positiveNumber.MatchString(in.Duration) || !positiveNumber.MatchString(in.Channels) {
			return false
		}
		if utf8.RuneCountInString(in.Rate) > 24 || utf8.RuneCountInString(in.Duration) > 24 || utf8.RuneCountInString(in.Channels) > 12 {
			return false
		}
	}
	if !validPastDate(in.Date) {
		return false
	}
	return true
}

func validPastDate(date string) bool {
	d, err := time.Parse("2006-01-02", date)
	if err != nil {
		return false
	}
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	return !d.After(today)
}

func recordView(r store.BaselineRecord) map[string]any {
	return map[string]any{
		"id": r.ID, "system": r.System, "kind": r.Kind, "item": r.Item, "agency": r.Agency,
		"date": r.Date, "time": r.Time, "method": r.Method, "site": r.Site, "value": r.Value,
		"unit": r.Unit, "range": r.RangeText, "rate": r.Rate, "channels": r.Channels,
		"duration": r.Duration, "instrument": r.Instrument, "reference": r.Reference,
		"band": r.Band, "ref": r.Ref,
	}
}

func (s *apiServer) getBaseline(w http.ResponseWriter, r *http.Request) {
	m, ok := s.requireAuth(w, r)
	if !ok {
		return
	}
	rows, err := s.store.BaselineRecords(m.ID)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not list records")
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, rec := range rows {
		out = append(out, recordView(rec))
	}
	var assessment any
	if a, err := s.store.Assessment(m.ID); err == nil {
		assessment = assessmentView(a)
	} else if !errors.Is(err, store.ErrNotFound) {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not read assessment")
		return
	}
	apiOK(w, http.StatusOK, map[string]any{"records": out, "assessment": assessment})
}

func (s *apiServer) postBaselineRecord(w http.ResponseWriter, r *http.Request) {
	m, ok := s.requireAuth(w, r)
	if !ok {
		return
	}
	var in recordInput
	if !decodeBody(w, r, &in) {
		return
	}
	trimInput(&in)
	if !validRecord(in) {
		apiError(w, http.StatusBadRequest, "invalid_input", "invalid record")
		return
	}
	id, err := store.NewID()
	if err != nil {
		apiError(w, http.StatusInternalServerError, "id_error", "could not allocate a record")
		return
	}
	rec := store.BaselineRecord{
		ID: id, MemberID: m.ID, System: in.System, Kind: in.Kind, Item: in.Item, Agency: in.Agency,
		Date: in.Date, Time: in.Time, Method: in.Method, Site: in.Site, Value: in.Value, Unit: in.Unit,
		RangeText: in.Range, Rate: in.Rate, Channels: in.Channels, Duration: in.Duration,
		Instrument: in.Instrument, Reference: in.Reference, Band: in.Band, Ref: in.Ref,
	}
	if err := s.store.InsertBaselineRecord(rec); err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not save the record")
		return
	}
	apiOK(w, http.StatusCreated, map[string]any{"record": recordView(rec)})
}

func (s *apiServer) patchBaselineRecord(w http.ResponseWriter, r *http.Request, id string) {
	m, ok := s.requireAuth(w, r)
	if !ok {
		return
	}
	var in recordInput
	if !decodeBody(w, r, &in) {
		return
	}
	trimInput(&in)
	if !validRecord(in) {
		apiError(w, http.StatusBadRequest, "invalid_input", "invalid record")
		return
	}
	current, err := s.store.BaselineRecord(m.ID, id)
	if errors.Is(err, store.ErrNotFound) {
		apiError(w, http.StatusNotFound, "not_found", "record not found")
		return
	}
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not read the record")
		return
	}
	current.System, current.Kind, current.Item, current.Agency = in.System, in.Kind, in.Item, in.Agency
	current.Date, current.Time, current.Method, current.Site = in.Date, in.Time, in.Method, in.Site
	current.Value, current.Unit, current.RangeText = in.Value, in.Unit, in.Range
	current.Rate, current.Channels, current.Duration = in.Rate, in.Channels, in.Duration
	current.Instrument, current.Reference, current.Band, current.Ref = in.Instrument, in.Reference, in.Band, in.Ref
	updated, err := s.store.UpdateBaselineRecord(current)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not save the record")
		return
	}
	if !updated {
		apiError(w, http.StatusNotFound, "not_found", "record not found")
		return
	}
	apiOK(w, http.StatusOK, map[string]any{"record": recordView(current)})
}

func (s *apiServer) deleteBaselineRecord(w http.ResponseWriter, r *http.Request, id string) {
	m, ok := s.requireAuth(w, r)
	if !ok {
		return
	}
	removed, err := s.store.DeleteBaselineRecord(m.ID, id)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not delete the record")
		return
	}
	if !removed {
		apiError(w, http.StatusNotFound, "not_found", "record not found")
		return
	}
	apiOK(w, http.StatusOK, map[string]any{"ok": true})
}

type assessmentInput struct {
	Areas        []int  `json:"areas"`
	City         string `json:"city"`
	ProviderType int    `json:"providerType"`
	Place        string `json:"place"`
	Date         string `json:"date"`
	Slot         int    `json:"slot"`
	Memo         string `json:"memo"`
}

func assessmentView(a store.Assessment) map[string]any {
	var areas []int
	_ = json.Unmarshal([]byte(a.Areas), &areas)
	if areas == nil {
		areas = []int{}
	}
	return map[string]any{
		"id": a.ID, "areas": areas, "city": a.City, "providerType": a.ProviderType,
		"place": a.Place, "date": a.Date, "slot": a.Slot, "memo": a.Memo,
	}
}

func validAssessment(in assessmentInput) bool {
	if len(in.Areas) == 0 {
		return false
	}
	seen := map[int]bool{}
	for _, a := range in.Areas {
		if a < 0 || a > 14 || seen[a] {
			return false
		}
		seen[a] = true
	}
	if in.City == "" || utf8.RuneCountInString(in.City) > 80 {
		return false
	}
	if in.ProviderType < 0 || in.ProviderType > 4 {
		return false
	}
	if in.ProviderType == 4 && (in.Place == "" || utf8.RuneCountInString(in.Place) > 160) {
		return false
	}
	if utf8.RuneCountInString(in.Place) > 160 || utf8.RuneCountInString(in.Memo) > 500 {
		return false
	}
	if in.Slot < 0 || in.Slot > 2 {
		return false
	}
	d, err := time.Parse("2006-01-02", in.Date)
	if err != nil {
		return false
	}
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	return !d.Before(today.AddDate(0, 0, 1))
}

func (s *apiServer) getAssessment(w http.ResponseWriter, r *http.Request) {
	m, ok := s.requireAuth(w, r)
	if !ok {
		return
	}
	a, err := s.store.Assessment(m.ID)
	if errors.Is(err, store.ErrNotFound) {
		apiOK(w, http.StatusOK, map[string]any{"assessment": nil})
		return
	}
	if err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not read assessment")
		return
	}
	apiOK(w, http.StatusOK, map[string]any{"assessment": assessmentView(a)})
}

func (s *apiServer) putAssessment(w http.ResponseWriter, r *http.Request) {
	m, ok := s.requireAuth(w, r)
	if !ok {
		return
	}
	var in assessmentInput
	if !decodeBody(w, r, &in) {
		return
	}
	in.City, in.Place, in.Memo = strings.TrimSpace(in.City), strings.TrimSpace(in.Place), strings.TrimSpace(in.Memo)
	if in.ProviderType != 4 {
		in.Place = ""
	}
	if !validAssessment(in) {
		apiError(w, http.StatusBadRequest, "invalid_input", "invalid assessment request")
		return
	}
	areas, _ := json.Marshal(in.Areas)
	id := m.ID + "-assessment"
	a := store.Assessment{ID: id, MemberID: m.ID, Areas: string(areas), City: in.City, ProviderType: in.ProviderType, Place: in.Place, Date: in.Date, Slot: in.Slot, Memo: in.Memo}
	if err := s.store.SaveAssessment(a); err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not save assessment")
		return
	}
	apiOK(w, http.StatusOK, map[string]any{"assessment": assessmentView(a)})
}

func (s *apiServer) deleteAssessment(w http.ResponseWriter, r *http.Request) {
	m, ok := s.requireAuth(w, r)
	if !ok {
		return
	}
	if _, err := s.store.DeleteAssessment(m.ID); err != nil {
		apiError(w, http.StatusInternalServerError, "storage_error", "could not withdraw assessment")
		return
	}
	apiOK(w, http.StatusOK, map[string]any{"ok": true})
}
