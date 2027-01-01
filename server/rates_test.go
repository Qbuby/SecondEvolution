package main

import (
	"context"
	"math"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestParseRateProviders(t *testing.T) {
	cases := []struct {
		name  string
		parse func([]byte) (float64, error)
		body  string
		want  float64
	}{
		{"er-api", parseERAPICNY, `{"result":"success","rates":{"CNY":6.676298}}`, 6.676298},
		{"frankfurter", parseFrankfurterCNY, `{"amount":1,"base":"USD","rates":{"CNY":6.6665}}`, 6.6665},
		{"coinbase", parseCoinbaseBTC, `{"data":{"amount":"49161.16","base":"BTC","currency":"USD"}}`, 49161.16},
		{"kraken", parseKrakenBTC, `{"result":{"XXBTZUSD":{"c":["49161.30000","10"]}}}`, 49161.3},
		{"bitstamp", parseBitstampBTC, `{"last":"49159.01"}`, 49159.01},
		{"coingecko", parseCoinGeckoBTC, `{"bitcoin":{"usd":49178}}`, 49178},
		{"binance", parseBinanceBTC, `{"symbol":"BTCUSDT","price":"49228.45000000"}`, 49228.45},
		{"okx", parseOKXBTC, `{"code":"0","data":[{"instId":"BTC-USDT","last":"49505"}]}`, 49505},
		{"bybit", parseBybitBTC, `{"retCode":0,"result":{"list":[{"symbol":"BTCUSDT","lastPrice":"49506.4"}]}}`, 49506.4},
	}
	for _, tc := range cases {
		got, err := tc.parse([]byte(tc.body))
		if err != nil || math.Abs(got-tc.want) > 1e-6 {
			t.Fatalf("%s: got %v err %v, want %v", tc.name, got, err, tc.want)
		}
	}
	for _, tc := range []struct {
		name  string
		parse func([]byte) (float64, error)
		body  string
	}{
		{"er-api", parseERAPICNY, `{"result":"error","rates":{}}`},
		{"frankfurter", parseFrankfurterCNY, `{"rates":{"USD":1}}`},
		{"coinbase", parseCoinbaseBTC, `{"data":{"amount":""}}`},
		{"kraken", parseKrakenBTC, `{"result":{}}`},
		{"coingecko", parseCoinGeckoBTC, `{"bitcoin":{"usd":0}}`},
	} {
		if _, err := tc.parse([]byte(tc.body)); err == nil {
			t.Fatalf("%s: expected error for %s", tc.name, tc.body)
		}
	}
}

func TestPriceConversion(t *testing.T) {
	snap := rateSnapshot{USDCNY: 6.6665, BTCUSD: 49161.3}
	if got := cnyPrice(snap); got != 6666500 {
		t.Fatalf("cny price = %d, want 6666500", got)
	}
	if got := btcPrice(snap); got != 20.3412 {
		t.Fatalf("btc price = %v, want 20.3412", got)
	}
	if cnyPrice(rateSnapshot{}) != 0 || btcPrice(rateSnapshot{}) != 0 {
		t.Fatal("missing rates must convert to zero")
	}
}

func TestRateFallbackAndStaleCache(t *testing.T) {
	var badHits, goodHits atomic.Int32
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		badHits.Add(1)
		http.Error(w, "down", http.StatusBadGateway)
	}))
	defer bad.Close()
	good := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		goodHits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"result":"success","rates":{"CNY":6.5}}`))
	}))
	defer good.Close()
	btc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"amount":"50000"}}`))
	}))
	defer btc.Close()

	now := time.Now()
	rs := newRateService()
	rs.now = func() time.Time { return now }
	rs.cnyProviders = []rateSource{
		{name: "bad", url: bad.URL, parse: parseERAPICNY},
		{name: "good", url: good.URL, parse: parseERAPICNY},
	}
	rs.btcProviders = []rateSource{{name: "btc", url: btc.URL, parse: parseCoinbaseBTC}}

	snap := rs.snapshot()
	if snap.USDCNY != 6.5 || snap.BTCUSD != 50000 || snap.Stale || snap.UpdatedAt == "" {
		t.Fatalf("first snapshot = %+v", snap)
	}
	if cnyPrice(snap) != 6500000 || btcPrice(snap) != 20 {
		t.Fatalf("converted prices wrong: cny=%d btc=%v", cnyPrice(snap), btcPrice(snap))
	}
	if badHits.Load() != 1 || goodHits.Load() != 1 {
		t.Fatalf("provider hits bad=%d good=%d", badHits.Load(), goodHits.Load())
	}

	// Within the TTL no provider is contacted again.
	now = now.Add(20 * time.Second)
	snap2 := rs.snapshot()
	if snap2.USDCNY != 6.5 || badHits.Load() != 1 || goodHits.Load() != 1 {
		t.Fatalf("cache should serve without fetching: %+v hits=%d/%d", snap2, badHits.Load(), goodHits.Load())
	}

	// After the TTL all providers fail; the last known rates stay available and
	// are flagged stale.
	bad.Close()
	good.Close()
	btc.Close()
	now = now.Add(2 * time.Minute)
	stale := rs.snapshot()
	if stale.USDCNY != 6.5 || stale.BTCUSD != 50000 || !stale.Stale {
		t.Fatalf("stale snapshot = %+v", stale)
	}
}

func TestRateServiceTimeout(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping timeout test in short mode")
	}
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer slow.Close()
	rs := &rateService{
		client:       &http.Client{Timeout: 100 * time.Millisecond},
		ttl:          time.Minute,
		retry:        time.Second,
		now:          time.Now,
		cnyProviders: []rateSource{{name: "slow", url: slow.URL, parse: parseERAPICNY}},
		btcProviders: []rateSource{{name: "slow", url: slow.URL, parse: parseCoinbaseBTC}},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, _, err := firstValidRate(ctx, rs.client, rs.cnyProviders, validUSDCNY); err == nil {
		t.Fatal("expected timeout error")
	}
}
