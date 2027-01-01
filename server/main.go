// Command se-server serves the SecondEvolution (SE) site: the static front end
// plus a small JSON API for bespoke requests.
package main

import (
	"encoding/json"
	"log"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
	_ "time/tzdata" // venue time zones on any host

	"se-server/internal/store"
)

type server struct {
	store *store.Store
	dist  string
	api   *apiServer
}

func main() {
	addr := env("SE_ADDR", "127.0.0.1:8080")
	dist := env("SE_DIST", "dist")
	dbPath := env("SE_DB", "data/se.db")

	absDist, err := filepath.Abs(dist)
	if err != nil {
		log.Fatalf("resolve dist: %v", err)
	}
	if _, err := os.Stat(filepath.Join(absDist, "index.html")); err != nil {
		log.Fatalf("no index.html under %s (build the front end first): %v", absDist, err)
	}

	// Fonts and film are served by the same process; make sure they get the
	// right MIME types even where the host's tables are missing or disagree
	// (Go's own table maps .webm to audio/webm).
	_ = mime.AddExtensionType(".woff", "font/woff")
	_ = mime.AddExtensionType(".woff2", "font/woff2")
	_ = mime.AddExtensionType(".mp4", "video/mp4")
	_ = mime.AddExtensionType(".webm", "video/webm")

	st, err := store.Open(dbPath)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	defer st.Close()

	if err := loadContent(); err != nil {
		log.Fatalf("invalid content: %v", err)
	}
	if err := loadHospitals(); err != nil {
		log.Fatalf("invalid hospitals: %v", err)
	}
	if err := st.SeedContent(seedDestinations, seedEvents); err != nil {
		log.Fatalf("seed content: %v", err)
	}

	cfg := loadAPIConfig()
	ac, err := loadAuthConfig(cfg.siteURL)
	if err != nil {
		log.Fatalf("auth config: %v", err)
	}
	s := &server{store: st, dist: absDist, api: &apiServer{store: st, cfg: cfg, limiter: newAttemptLimiter(), auth: ac, rates: newRateService()}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.health)
	mux.HandleFunc("GET /api/product", s.product)
	mux.HandleFunc("POST /api/requests", s.createRequest)
	mux.HandleFunc("/api/v1/", s.api.handle)
	if showKitDownloads {
		mux.HandleFunc("GET /api/kit/brief.md", s.kitBrief)
		mux.HandleFunc("GET /api/kit/sample.csv", s.kitSample)
		mux.HandleFunc("GET /api/kit/source.js", s.kitSource)
	}
	mux.HandleFunc("/", s.static)

	log.Printf("se-server listening on %s (dist=%s db=%s)", addr, absDist, dbPath)
	srv := &http.Server{
		Addr:              addr,
		Handler:           withHeaders(mux),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

func (s *server) health(w http.ResponseWriter, r *http.Request) {
	n, err := s.store.Count()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "storage_error", "database unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"requests":  n,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}

func (s *server) product(w http.ResponseWriter, r *http.Request) {
	unitCNY := s.api.systemPriceCNY()
	list := make([]map[string]any, 0, len(styles))
	for _, st := range styles {
		list = append(list, map[string]any{
			"id":           st.ID,
			"name":         map[string]string{"zh": st.ZH, "en": st.EN},
			"unitPriceCNY": unitCNY,
			"unitPriceUSD": priceSystemUSD,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"styles":   list,
		"kit":      map[string]any{"name": map[string]string{"zh": "SE BCI-16", "en": "SE BCI-16"}, "unitPriceCNY": priceKit},
		"currency": "USD",
	})
}

// legacyRoutes are the paths of the previous multi-page site. The site is a
// single page now, so they redirect home and old links keep working.
var legacyRoutes = map[string]bool{
	"design":   true,
	"hardware": true,
	"support":  true,
	"about":    true,
	"buy":      true,
	"kitdocs":  true,
	"studio16": true,
	"download": true,
	"open":     true,
	"breath":   true,
}

// static serves the static site. The page ships as pre-rendered HTML, so
// crawlers get real content without executing JavaScript.
func (s *server) static(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		writeError(w, http.StatusNotFound, "not_found", "unknown endpoint")
		return
	}
	rel := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")

	if legacyRoutes[rel] {
		http.Redirect(w, r, "/", http.StatusMovedPermanently)
		return
	}

	// Correct content types for the SEO files (ServeFile would sniff HTML).
	switch rel {
	case "robots.txt":
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	case "sitemap.xml":
		w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	case "llms.txt":
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	}

	if rel != "" {
		full := filepath.Join(s.dist, filepath.FromSlash(rel))
		if info, err := os.Stat(full); err == nil && !info.IsDir() {
			s.serveFile(w, r, full, rel)
			return
		}
	}
	// Unknown extensionless path → home page.
	s.serveFile(w, r, filepath.Join(s.dist, "index.html"), "index.html")
}

func (s *server) serveFile(w http.ResponseWriter, r *http.Request, full, rel string) {
	switch {
	case strings.HasPrefix(rel, "assets/"):
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	case strings.HasSuffix(rel, "index.html"), rel == "styles.css", rel == "app.js":
		w.Header().Set("Cache-Control", "no-cache")
	case rel == "robots.txt" || rel == "sitemap.xml" || rel == "llms.txt":
		w.Header().Set("Cache-Control", "public, max-age=3600")
	default:
		w.Header().Set("Cache-Control", "public, max-age=86400")
	}
	http.ServeFile(w, r, full)
}

func withHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "SAMEORIGIN")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")
		// secondevolution.cn is served over HTTPS by nginx; HSTS lasts one year.
		if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
			h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if status == http.StatusNoContent {
		return
	}
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write json: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]string{"error": code, "message": message})
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
