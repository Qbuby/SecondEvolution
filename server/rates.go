package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// priceSystemUSD is the fixed list price of the complete set in US dollars.
// Bitcoin and renminbi equivalents are converted from live market rates at
// request time and are shown for reference only.
const priceSystemUSD int64 = 1000000

// rateSnapshot is the latest known set of exchange rates and the converted
// prices derived from them.
type rateSnapshot struct {
	USDCNY    float64 `json:"usdCny"`
	BTCUSD    float64 `json:"btcUsd"`
	UpdatedAt string  `json:"updatedAt,omitempty"`
	Stale     bool    `json:"stale,omitempty"`
	SourceCNY string  `json:"-"`
	SourceBTC string  `json:"-"`
}

type rateSource struct {
	name  string
	url   string
	parse func([]byte) (float64, error)
}

// rateService caches live FX and bitcoin quotes for a short window so that a
// burst of member requests does not hammer public providers. When every
// provider fails it keeps serving the last known rates and marks them stale.
type rateService struct {
	client       *http.Client
	ttl          time.Duration
	retry        time.Duration
	now          func() time.Time
	cnyProviders []rateSource
	btcProviders []rateSource

	mu      sync.Mutex
	cached  rateSnapshot
	lastOK  time.Time
	lastTry time.Time
	lastErr string
}

func newRateService() *rateService {
	return &rateService{
		client: &http.Client{Timeout: 6 * time.Second},
		ttl:    60 * time.Second,
		retry:  10 * time.Second,
		now:    time.Now,
		cnyProviders: []rateSource{
			{name: "open.er-api.com", url: "https://open.er-api.com/v6/latest/USD", parse: parseERAPICNY},
			{name: "frankfurter.dev", url: "https://api.frankfurter.dev/v1/latest?base=USD&symbols=CNY", parse: parseFrankfurterCNY},
		},
		btcProviders: []rateSource{
			{name: "coinbase", url: "https://api.coinbase.com/v2/prices/BTC-USD/spot", parse: parseCoinbaseBTC},
			{name: "kraken", url: "https://api.kraken.com/0/public/Ticker?pair=XBTUSD", parse: parseKrakenBTC},
			{name: "bitstamp", url: "https://www.bitstamp.net/api/v2/ticker/btcusd/", parse: parseBitstampBTC},
			{name: "coingecko", url: "https://api.coingecko.com/api/v3/simple/price?ids=bitcoin&vs_currencies=usd", parse: parseCoinGeckoBTC},
			{name: "binance", url: "https://api.binance.com/api/v3/ticker/price?symbol=BTCUSDT", parse: parseBinanceBTC},
			{name: "okx", url: "https://www.okx.com/api/v5/market/ticker?instId=BTC-USDT", parse: parseOKXBTC},
			{name: "bybit", url: "https://api.bybit.com/v5/market/tickers?category=spot&symbol=BTCUSDT", parse: parseBybitBTC},
		},
	}
}

// newTestRateService returns a rate service pinned to the supplied quotes so
// tests never depend on external networks.
func newTestRateService(usdCny, btcUsd float64) *rateService {
	rs := newRateService()
	rs.cached = rateSnapshot{
		USDCNY:    usdCny,
		BTCUSD:    btcUsd,
		UpdatedAt: "2027-01-01T00:00:00Z",
		SourceCNY: "test",
		SourceBTC: "test",
	}
	rs.lastOK = rs.now()
	rs.lastTry = rs.lastOK
	rs.ttl = 365 * 24 * time.Hour
	rs.retry = 365 * 24 * time.Hour
	return rs
}

func validUSDCNY(v float64) bool { return v >= 1 && v <= 20 }
func validBTCUSD(v float64) bool { return v >= 100 && v <= 10000000 }

func parseFrankfurterCNY(b []byte) (float64, error) {
	var out struct {
		Rates map[string]float64 `json:"rates"`
	}
	if err := json.Unmarshal(b, &out); err != nil {
		return 0, err
	}
	v, ok := out.Rates["CNY"]
	if !ok || v <= 0 {
		return 0, fmt.Errorf("frankfurter: no CNY rate")
	}
	return v, nil
}

func parseERAPICNY(b []byte) (float64, error) {
	var out struct {
		Result string             `json:"result"`
		Rates  map[string]float64 `json:"rates"`
	}
	if err := json.Unmarshal(b, &out); err != nil {
		return 0, err
	}
	if out.Result != "" && out.Result != "success" {
		return 0, fmt.Errorf("er-api: result %q", out.Result)
	}
	v, ok := out.Rates["CNY"]
	if !ok || v <= 0 {
		return 0, fmt.Errorf("er-api: no CNY rate")
	}
	return v, nil
}

func parseCoinbaseBTC(b []byte) (float64, error) {
	var out struct {
		Data struct {
			Amount string `json:"amount"`
		} `json:"data"`
	}
	if err := json.Unmarshal(b, &out); err != nil {
		return 0, err
	}
	return strconv.ParseFloat(out.Data.Amount, 64)
}

func parseKrakenBTC(b []byte) (float64, error) {
	var out struct {
		Result map[string]struct {
			C []string `json:"c"`
		} `json:"result"`
	}
	if err := json.Unmarshal(b, &out); err != nil {
		return 0, err
	}
	for _, key := range []string{"XXBTZUSD", "XBTUSD"} {
		if tick, ok := out.Result[key]; ok && len(tick.C) > 0 {
			return strconv.ParseFloat(tick.C[0], 64)
		}
	}
	for _, tick := range out.Result {
		if len(tick.C) > 0 {
			return strconv.ParseFloat(tick.C[0], 64)
		}
	}
	return 0, fmt.Errorf("kraken: no ticker")
}

func parseBitstampBTC(b []byte) (float64, error) {
	var out struct {
		Last string `json:"last"`
	}
	if err := json.Unmarshal(b, &out); err != nil {
		return 0, err
	}
	return strconv.ParseFloat(out.Last, 64)
}

func parseCoinGeckoBTC(b []byte) (float64, error) {
	var out struct {
		Bitcoin struct {
			USD float64 `json:"usd"`
		} `json:"bitcoin"`
	}
	if err := json.Unmarshal(b, &out); err != nil {
		return 0, err
	}
	if out.Bitcoin.USD <= 0 {
		return 0, fmt.Errorf("coingecko: no price")
	}
	return out.Bitcoin.USD, nil
}

func parseBinanceBTC(b []byte) (float64, error) {
	var out struct {
		Price string `json:"price"`
	}
	if err := json.Unmarshal(b, &out); err != nil {
		return 0, err
	}
	return strconv.ParseFloat(out.Price, 64)
}

func parseOKXBTC(b []byte) (float64, error) {
	var out struct {
		Data []struct {
			Last string `json:"last"`
		} `json:"data"`
	}
	if err := json.Unmarshal(b, &out); err != nil {
		return 0, err
	}
	if len(out.Data) == 0 {
		return 0, fmt.Errorf("okx: no ticker")
	}
	return strconv.ParseFloat(out.Data[0].Last, 64)
}

func parseBybitBTC(b []byte) (float64, error) {
	var out struct {
		Result struct {
			List []struct {
				Last string `json:"lastPrice"`
			} `json:"list"`
		} `json:"result"`
	}
	if err := json.Unmarshal(b, &out); err != nil {
		return 0, err
	}
	if len(out.Result.List) == 0 {
		return 0, fmt.Errorf("bybit: no ticker")
	}
	return strconv.ParseFloat(out.Result.List[0].Last, 64)
}

func fetchRate(ctx context.Context, client *http.Client, src rateSource) (float64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, src.url, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "SecondEvolution/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("%s: status %d", src.name, resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 256<<10))
	if err != nil {
		return 0, err
	}
	v, err := src.parse(body)
	if err != nil {
		return 0, err
	}
	if math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
		return 0, fmt.Errorf("%s: invalid rate", src.name)
	}
	return v, nil
}

// firstValidRate races all providers and returns the first valid quote. The
// remaining requests are cancelled as soon as one succeeds.
func firstValidRate(ctx context.Context, client *http.Client, sources []rateSource, valid func(float64) bool) (float64, string, error) {
	if len(sources) == 0 {
		return 0, "", fmt.Errorf("no rate sources")
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	type result struct {
		value float64
		src   string
		err   error
	}
	ch := make(chan result, len(sources))
	for _, src := range sources {
		go func(src rateSource) {
			v, err := fetchRate(ctx, client, src)
			if err == nil && !valid(v) {
				err = fmt.Errorf("%s returned out-of-range rate %v", src.name, v)
			}
			ch <- result{value: v, src: src.name, err: err}
		}(src)
	}
	var firstErr error
	for range sources {
		r := <-ch
		if r.err == nil {
			return r.value, r.src, nil
		}
		if firstErr == nil {
			firstErr = r.err
		}
	}
	return 0, "", firstErr
}

// snapshot returns the current rates, refreshing them if the cache is older
// than the TTL. Network calls happen under the lock so concurrent requests
// share one refresh instead of stampeding providers.
func (rs *rateService) snapshot() rateSnapshot {
	if rs == nil {
		return rateSnapshot{}
	}
	rs.mu.Lock()
	defer rs.mu.Unlock()
	now := rs.now()
	if !rs.lastOK.IsZero() && rs.cached.USDCNY > 0 && rs.cached.BTCUSD > 0 && now.Sub(rs.lastOK) < rs.ttl {
		return rs.cached
	}
	if !rs.lastTry.IsZero() && now.Sub(rs.lastTry) < rs.retry {
		snap := rs.cached
		if snap.USDCNY == 0 || snap.BTCUSD == 0 || now.Sub(rs.lastOK) >= rs.ttl {
			if snap.USDCNY > 0 || snap.BTCUSD > 0 {
				snap.Stale = true
			}
		}
		return snap
	}
	rs.lastTry = now
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	cny, cnySrc, cnyErr := firstValidRate(ctx, rs.client, rs.cnyProviders, validUSDCNY)
	btc, btcSrc, btcErr := firstValidRate(ctx, rs.client, rs.btcProviders, validBTCUSD)
	if cnyErr == nil && cny > 0 {
		rs.cached.USDCNY = cny
		rs.cached.SourceCNY = cnySrc
	}
	if btcErr == nil && btc > 0 {
		rs.cached.BTCUSD = btc
		rs.cached.SourceBTC = btcSrc
	}
	if cnyErr == nil || btcErr == nil {
		rs.cached.UpdatedAt = now.UTC().Format(time.RFC3339)
		rs.cached.Stale = cnyErr != nil || btcErr != nil
		rs.lastOK = now
	} else if rs.cached.USDCNY > 0 || rs.cached.BTCUSD > 0 {
		rs.cached.Stale = true
	}
	msg := ""
	if cnyErr != nil || btcErr != nil {
		msg = fmt.Sprintf("exchange rates: cny=%v btc=%v", cnyErr, btcErr)
	}
	if msg != rs.lastErr {
		if msg != "" {
			log.Printf("WARNING %s", msg)
		} else {
			log.Printf("exchange rates: live quotes available")
		}
		rs.lastErr = msg
	}
	return rs.cached
}

// cnyPrice converts the fixed USD price to whole renminbi.
func cnyPrice(snap rateSnapshot) int64 {
	if snap.USDCNY <= 0 {
		return 0
	}
	return int64(math.Round(float64(priceSystemUSD) * snap.USDCNY))
}

// btcPrice converts the fixed USD price to bitcoin, rounded to 4 decimals.
func btcPrice(snap rateSnapshot) float64 {
	if snap.BTCUSD <= 0 {
		return 0
	}
	return math.Round(float64(priceSystemUSD)/snap.BTCUSD*10000) / 10000
}

func (s *apiServer) rateSnap() rateSnapshot {
	if s == nil || s.rates == nil {
		return rateSnapshot{}
	}
	return s.rates.snapshot()
}

func (s *apiServer) systemPriceCNY() int64 {
	return cnyPrice(s.rateSnap())
}

// getRates returns the live converted prices to signed-in members so the
// pricing step can refresh without reloading the whole content payload.
func (s *apiServer) getRates(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAuth(w, r); !ok {
		return
	}
	snap := s.rateSnap()
	apiOK(w, http.StatusOK, map[string]any{
		"priceUSD":  priceSystemUSD,
		"priceCNY":  cnyPrice(snap),
		"priceBTC":  btcPrice(snap),
		"usdCny":    snap.USDCNY,
		"btcUsd":    snap.BTCUSD,
		"updatedAt": snap.UpdatedAt,
		"stale":     snap.Stale,
	})
}
