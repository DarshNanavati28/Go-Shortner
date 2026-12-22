package main

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode"
)

type store struct {
	mu    sync.RWMutex
	links map[string]string
}

func writeJSON(w http.ResponseWriter, status int, value map[string]string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}

func problem(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func (s *store) shorten(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 16<<10))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			problem(w, 413, "Request body exceeds 16 KiB.")
		} else {
			problem(w, 400, "Could not read request body.")
		}
		return
	}
	var input struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(body, &input); err != nil {
		problem(w, 400, "Send a JSON object with a string field named url.")
		return
	}
	target := strings.TrimSpace(input.URL)
	if target == "" {
		problem(w, 400, "The url field is required.")
		return
	}
	u, err := url.Parse(target)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" ||
		strings.Contains(target, "\\") || strings.IndexFunc(target, unicode.IsSpace) >= 0 {
		problem(w, 400, "Use an absolute HTTP or HTTPS URL with a hostname and no unescaped spaces.")
		return
	}

	digest := sha256.Sum256([]byte(target))
	code := base64.RawURLEncoding.EncodeToString(digest[:6])
	s.mu.Lock()
	existing, found := s.links[code]
	if !found {
		s.links[code] = target
	}
	s.mu.Unlock()
	if found && existing != target {
		problem(w, 409, "This code already belongs to a different URL.")
		return
	}
	writeJSON(w, 200, map[string]string{"code": code})
}

func (s *store) redirect(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	target, found := s.links[r.PathValue("code")]
	s.mu.RUnlock()
	if !found {
		problem(w, 404, "Unknown short code.")
		return
	}
	http.Redirect(w, r, target, http.StatusFound)
}

func main() {
	s := &store{links: make(map[string]string)}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/shorten", s.shorten)
	mux.HandleFunc("GET /{code}", s.redirect)
	server := &http.Server{
		Addr:              "127.0.0.1:3000",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Print("URL shortener listening at http://127.0.0.1:3000")
	log.Fatal(server.ListenAndServe())
}
