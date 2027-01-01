package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"se-server/internal/store"
)

// Editorial and product content for the members edition. It is embedded in the
// server binary from content.json and served only to signed-in members; none
// of it is part of the public static build. Links are validated before the
// server starts serving.
//
//go:embed content.json
var contentJSON []byte

type editorialContent struct {
	Product   productContent  `json:"product"`
	Partners  []partnerRecord `json:"partners"`
	News      []journalRecord `json:"news"`
	Papers    []journalRecord `json:"papers"`
	Frontiers []frontierPaper `json:"frontiers"`
	Baseline  map[string]any  `json:"baseline"`
}

type productContent struct {
	PriceUSD       int64   `json:"priceUSD"`
	PriceCNY       int64   `json:"priceCNY"`
	PriceBTC       float64 `json:"priceBTC"`
	USDCNY         float64 `json:"usdCny,omitempty"`
	BTCUSD         float64 `json:"btcUsd,omitempty"`
	RateUpdatedAt  string  `json:"rateUpdatedAt,omitempty"`
	RateStale      bool    `json:"rateStale,omitempty"`
	DepositPercent int     `json:"depositPercent"`
	Images         struct {
		Canopies   string `json:"canopies"`
		Cocoon     string `json:"cocoon"`
		Commission string `json:"commission"`
		NeuraSilk  string `json:"neurasilk"`
	} `json:"images"`
	NeuraSilk   bic `json:"neurasilk"`
	Capsule     bic `json:"capsule"`
	Calibration bic `json:"calibration"`
}

// bic is one bilingual content object; keys are zh and en.
type bic map[string]any

// bi encodes a bilingual text column as {"zh": "...", "en": "..."}.
func bi(zh, en string) string {
	b, _ := json.Marshal(map[string]string{"zh": zh, "en": en})
	return string(b)
}

type photoRecord struct {
	ID    string `json:"id"`
	Label bic    `json:"label"`
	Focus string `json:"focus"`
	Shape string `json:"shape"`
}

type partnerRecord struct {
	ID        string      `json:"id"`
	Name      bic         `json:"name"`
	Country   bic         `json:"country"`
	Field     bic         `json:"field"`
	Expertise bic         `json:"expertise"`
	Photo     photoRecord `json:"photo"`
	NewsID    string      `json:"newsId"`
}

type frontierPaper struct {
	ID       string `json:"id"`
	Topic    string `json:"topic"`
	Year     int    `json:"year"`
	Journal  string `json:"journal"`
	Author   string `json:"author"`
	Title    bic    `json:"title"`
	DOI      string `json:"doi"`
	URL      string `json:"url"`
	Abstract bic    `json:"abstract"`
	Date     string `json:"date,omitempty"`
}

type journalRecord struct {
	ID         string      `json:"id"`
	Kind       string      `json:"kind,omitempty"`
	Source     bic         `json:"source"`
	SourceNote bic         `json:"sourceNote,omitempty"`
	Date       string      `json:"date,omitempty"`
	Year       string      `json:"year,omitempty"`
	Author     bic         `json:"author,omitempty"`
	Title      bic         `json:"title"`
	Blurb      bic         `json:"blurb"`
	URL        string      `json:"url"`
	DOI        string      `json:"doi,omitempty"`
	Photo      photoRecord `json:"photo"`
}

var siteContent editorialContent

// linkHosts is the allowlist for outbound editorial links.
var linkHosts = map[string]bool{
	"spiber.inc": true, "www.amsilk.com": true, "www.gaoxitech.com": true,
	"www.heraeus.com": true, "nachrichten.idw-online.de": true, "canhealthnetwork.ca": true,
	"pubmed.ncbi.nlm.nih.gov": true, "www.sciencedirect.com": true, "doi.org": true,
	"proceedings.neurips.cc": true, "myanthealth.com": true,
}

func loadContent() error {
	if err := json.Unmarshal(contentJSON, &siteContent); err != nil {
		return fmt.Errorf("parse content: %w", err)
	}
	for i := range siteContent.News {
		siteContent.News[i].Kind = "news"
	}
	for i := range siteContent.Papers {
		siteContent.Papers[i].Kind = "paper"
	}
	// Converted prices are filled from live rates when content is served.
	siteContent.Product.PriceCNY = 0
	siteContent.Product.PriceBTC = 0
	return validateContent()
}

func validateContent() error {
	if siteContent.Product.PriceUSD != priceSystemUSD {
		return fmt.Errorf("content price %d USD does not match server price %d USD", siteContent.Product.PriceUSD, priceSystemUSD)
	}
	if siteContent.Product.DepositPercent != 10 {
		return fmt.Errorf("content deposit percent %d does not match server 10", siteContent.Product.DepositPercent)
	}
	seen := map[string]bool{}
	check := func(id, rawURL string) error {
		if id == "" || seen[id] {
			return fmt.Errorf("duplicate or empty editorial id %q", id)
		}
		seen[id] = true
		u, err := url.Parse(rawURL)
		if err != nil || u.Scheme != "https" || !linkHosts[u.Hostname()] {
			return fmt.Errorf("journal %s: link must be HTTPS on an allowed host, got %q", id, rawURL)
		}
		return nil
	}
	for _, n := range siteContent.News {
		if err := check(n.ID, n.URL); err != nil {
			return err
		}
	}
	for _, p := range siteContent.Papers {
		if err := check(p.ID, p.URL); err != nil {
			return err
		}
		if p.DOI == "" {
			return fmt.Errorf("paper %s has no DOI", p.ID)
		}
	}
	for _, p := range siteContent.Partners {
		if p.ID == "" || !seen[p.NewsID] {
			return fmt.Errorf("partner %s points at missing news %s", p.ID, p.NewsID)
		}
		if _, ok := mediaBytes(p.Photo.ID); !ok {
			return fmt.Errorf("partner %s: missing photo %s", p.ID, p.Photo.ID)
		}
	}
	for _, n := range siteContent.News {
		if _, ok := mediaBytes(n.Photo.ID); !ok {
			return fmt.Errorf("news %s: missing photo %s", n.ID, n.Photo.ID)
		}
	}
	for _, p := range siteContent.Papers {
		if _, ok := mediaBytes(p.Photo.ID); !ok {
			return fmt.Errorf("paper %s: missing photo %s", p.ID, p.Photo.ID)
		}
	}
	seenFrontier := map[string]bool{}
	for _, p := range siteContent.Frontiers {
		if p.ID == "" || seenFrontier[p.ID] || p.Title["zh"] == "" || p.Title["en"] == "" {
			return fmt.Errorf("invalid frontier paper %q", p.ID)
		}
		seenFrontier[p.ID] = true
		if err := check(p.ID, p.URL); err != nil {
			return err
		}
	}
	if len(siteContent.Frontiers) < 70 {
		return fmt.Errorf("expected ~72 frontier papers, got %d", len(siteContent.Frontiers))
	}
	for _, id := range []string{"canopies", "cocoon", "commission", "neurasilk", "visor"} {
		if _, ok := mediaBytes(id); !ok {
			return fmt.Errorf("missing product image %s", id)
		}
	}
	return nil
}

// contentView copies the embedded content and fills the converted CNY and BTC
// prices from the live rate snapshot.
func (s *apiServer) contentView() editorialContent {
	c := siteContent
	snap := s.rateSnap()
	c.Product.PriceCNY = cnyPrice(snap)
	c.Product.PriceBTC = btcPrice(snap)
	c.Product.USDCNY = snap.USDCNY
	c.Product.BTCUSD = snap.BTCUSD
	c.Product.RateUpdatedAt = snap.UpdatedAt
	c.Product.RateStale = snap.Stale
	return c
}

// getContent returns every member-only page payload in one response: product
// copy, partner roster with photos and stories, news and papers.
func (s *apiServer) getContent(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAuth(w, r); !ok {
		return
	}
	apiOK(w, http.StatusOK, map[string]any{"content": s.contentView(), "destinations": seedDestinations, "events": seedEvents})
}

// getPartnerStories returns the partner's news item to signed-in members.
func (s *apiServer) getPartnerStories(w http.ResponseWriter, r *http.Request, key string) {
	if _, ok := s.requireAuth(w, r); !ok {
		return
	}
	for _, p := range siteContent.Partners {
		if p.ID != key {
			continue
		}
		for _, n := range siteContent.News {
			if n.ID == p.NewsID {
				apiOK(w, http.StatusOK, map[string]any{"entries": []journalRecord{n}})
				return
			}
		}
	}
	apiError(w, http.StatusNotFound, "not_found", "partner not found")
}

// Concept destinations for the Life Capsule network. Local dates and times.
var seedDestinations = []store.Destination{
	{ID: "shanghai", Name: bi("上海", "Shanghai"), Venue: bi("梧桐庭院", "Plane Tree Court"), Lng: 121.47, Lat: 31.23, TZ: "Asia/Shanghai", TZLabel: bi("UTC +8", "UTC +8"), Slots: `["10:00","14:30","18:00"]`},
	{ID: "tokyo", Name: bi("东京", "Tokyo"), Venue: bi("青山别邸", "Aoyama House"), Lng: 139.69, Lat: 35.68, TZ: "Asia/Tokyo", TZLabel: bi("JST", "JST"), Slots: `["10:00","14:30","18:00"]`},
	{ID: "geneva", Name: bi("日内瓦", "Geneva"), Venue: bi("湖畔别馆", "Lake House"), Lng: 6.14, Lat: 46.20, TZ: "Europe/Zurich", TZLabel: bi("CET", "CET"), Slots: `["10:00","14:30","18:00"]`},
	{ID: "newyork", Name: bi("纽约", "New York"), Venue: bi("哈德逊河畔", "Hudson House"), Lng: -74.00, Lat: 40.71, TZ: "America/New_York", TZLabel: bi("ET", "ET"), Slots: `["10:00","14:30","18:00"]`},
}

// Private events for bespoke members.
var seedEvents = []store.Event{
	{ID: "viewing", Name: bi("NeuraSilk 工艺预展", "NeuraSilk atelier preview"),
		Detail: bi("织造团队将展示 NeuraSilk 样衣，演示电极阵列的体表定位方法，以及柔性电路的织入工艺。", "The textile team will present NeuraSilk samples and demonstrate electrode placement and how flexible circuits are woven in."),
		At:     bi("上海　·　2027 年 3 月 12 日", "Shanghai　·　12 March 2027")},
	{ID: "dinner", Name: bi("神经科学晚宴 · 时间知觉", "Neuroscience dinner · The perception of time"),
		Detail: bi("神经科学研究者将介绍如何在冥想研究中比较主观时长与实际经过的时间。", "Neuroscientists will discuss how researchers compare perceived and elapsed time during meditation."),
		At:     bi("日内瓦　·　2027 年 5 月 21 日", "Geneva　·　21 May 2027")},
}
