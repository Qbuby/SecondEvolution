package main

import (
	"embed"
	"io/fs"
	"net/http"
	"regexp"
)

// Protected images (product renders and editorial photographs) are embedded in
// the server binary and served only to signed-in members. They are never part
// of the public static build.
//
//go:embed media/*.webp
var mediaFS embed.FS

var mediaIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

// mediaBytes returns the WebP bytes for a media identifier. Identifiers are
// validated and can never escape the embedded directory.
func mediaBytes(id string) ([]byte, bool) {
	if !mediaIDPattern.MatchString(id) {
		return nil, false
	}
	b, err := fs.ReadFile(mediaFS, "media/"+id+".webp")
	if err != nil {
		return nil, false
	}
	return b, true
}

// serveMedia streams one protected image to an authenticated member.
func (s *apiServer) serveMedia(w http.ResponseWriter, r *http.Request, id string) {
	if _, ok := s.requireAuth(w, r); !ok {
		return
	}
	b, ok := mediaBytes(id)
	if !ok {
		apiError(w, http.StatusNotFound, "not_found", "media not found")
		return
	}
	w.Header().Set("Content-Type", "image/webp")
	w.Header().Set("Content-Length", itoa(len(b)))
	w.Header().Set("Cache-Control", "private, no-store")
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(b)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
