package app

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"lecteurmd/internal/markdown"
	"lecteurmd/internal/ui"
)

// DialogFunc opens a native file picker and returns the chosen path.
type DialogFunc func() (string, error)

// OpenExternalFunc opens a URL in the default browser.
type OpenExternalFunc func(string) error

// Server serves the reader UI and JSON API on loopback.
type Server struct {
	store        *Store
	openDialog   DialogFunc
	openExternal OpenExternalFunc

	mu       sync.Mutex
	current  *markdown.Document
	lastPath string
}

func NewServer(store *Store) *Server {
	return &Server{store: store}
}

func (s *Server) SetDialog(fn DialogFunc) { s.openDialog = fn }

func (s *Server) SetOpenExternal(fn OpenExternalFunc) { s.openExternal = fn }

func (s *Server) Current() *markdown.Document {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.current
}

func (s *Server) OpenPath(path string) (*markdown.Document, error) {
	if err := ValidateOpenPath(path); err != nil {
		return nil, err
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		return nil, fmt.Errorf("lecture impossible: %w", err)
	}
	doc, err := markdown.Render(data, abs)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.current = doc
	s.lastPath = abs
	s.mu.Unlock()
	_ = s.store.RememberFile(abs)
	return doc, nil
}

func (s *Server) OpenContent(name, content string) (*markdown.Document, error) {
	if name == "" {
		name = "document.md"
	}
	doc, err := markdown.Render([]byte(content), name)
	if err != nil {
		return nil, err
	}
	doc.Warnings = append(doc.Warnings, "Le fichier a été lu sans chemin complet : les images locales relatives peuvent être absentes.")
	s.mu.Lock()
	s.current = doc
	s.lastPath = ""
	s.mu.Unlock()
	return doc, nil
}

func (s *Server) Reload() (*markdown.Document, error) {
	s.mu.Lock()
	path := s.lastPath
	s.mu.Unlock()
	if path == "" {
		return nil, fmt.Errorf("aucun fichier à recharger")
	}
	return s.OpenPath(path)
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleIndex)
	mux.HandleFunc("/app.css", s.handleAsset("assets/app.css", "text/css; charset=utf-8"))
	mux.HandleFunc("/app.js", s.handleAsset("assets/app.js", "text/javascript; charset=utf-8"))
	mux.HandleFunc("/chroma.css", s.handleChroma)
	mux.HandleFunc("/asset", s.handleLocalAsset)
	mux.HandleFunc("/api/state", s.handleState)
	mux.HandleFunc("/api/open", s.handleOpen)
	mux.HandleFunc("/api/open-content", s.handleOpenContent)
	mux.HandleFunc("/api/dialog", s.handleDialog)
	mux.HandleFunc("/api/reload", s.handleReload)
	mux.HandleFunc("/api/settings", s.handleSettings)
	mux.HandleFunc("/api/external", s.handleExternal)
	return mux
}

func (s *Server) Listen(addr string) (net.Listener, string, error) {
	if addr == "" {
		addr = "127.0.0.1:0"
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, "", err
	}
	url := "http://" + ln.Addr().String() + "/"
	return ln, url, nil
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	s.handleAsset("assets/index.html", "text/html; charset=utf-8")(w, r)
}

func (s *Server) handleAsset(name, ctype string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data, err := fs.ReadFile(ui.Assets, name)
		if err != nil {
			http.Error(w, "ressource introuvable", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", ctype)
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(data)
	}
}

func (s *Server) handleChroma(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = io.WriteString(w, markdown.HighlightCSS())
}

func (s *Server) handleLocalAsset(w http.ResponseWriter, r *http.Request) {
	raw := r.URL.Query().Get("path")
	if raw == "" {
		http.Error(w, "chemin manquant", http.StatusBadRequest)
		return
	}
	path, err := url.QueryUnescape(raw)
	if err != nil {
		path = raw
	}
	path = filepath.Clean(path)
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		http.NotFound(w, r)
		return
	}
	if !isSafeAsset(path) {
		http.Error(w, "type de fichier refusé", http.StatusForbidden)
		return
	}
	ctype := mime.TypeByExtension(strings.ToLower(filepath.Ext(path)))
	if ctype == "" {
		ctype = "application/octet-stream"
	}
	w.Header().Set("Content-Type", ctype)
	http.ServeFile(w, r, path)
}

func isSafeAsset(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg", ".bmp", ".ico", ".avif":
		return true
	default:
		return false
	}
}

type stateResponse struct {
	Settings Settings           `json:"settings"`
	Document *markdown.Document `json:"document"`
	Version  string             `json:"version"`
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, stateResponse{
		Settings: s.store.Get(),
		Document: s.Current(),
		Version:  Version,
	})
}

func (s *Server) handleOpen(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "méthode refusée", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Path string `json:"path"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "requête invalide")
		return
	}
	doc, err := s.OpenPath(req.Path)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, doc)
}

func (s *Server) handleOpenContent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "méthode refusée", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Name    string `json:"name"`
		Content string `json:"content"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 20<<20)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "requête invalide")
		return
	}
	doc, err := s.OpenContent(req.Name, req.Content)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, doc)
}

func (s *Server) handleDialog(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "méthode refusée", http.StatusMethodNotAllowed)
		return
	}
	if s.openDialog == nil {
		writeError(w, http.StatusServiceUnavailable, "sélecteur de fichiers indisponible")
		return
	}
	path, err := s.openDialog()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if path == "" {
		writeJSON(w, http.StatusOK, map[string]any{"cancelled": true})
		return
	}
	doc, err := s.OpenPath(path)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, doc)
}

func (s *Server) handleReload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "méthode refusée", http.StatusMethodNotAllowed)
		return
	}
	doc, err := s.Reload()
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, doc)
}

func (s *Server) handleSettings(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, s.store.Get())
	case http.MethodPost:
		var next Settings
		if err := json.NewDecoder(r.Body).Decode(&next); err != nil {
			writeError(w, http.StatusBadRequest, "réglages invalides")
			return
		}
		cur := s.store.Get()
		next.RecentFiles = cur.RecentFiles
		if err := s.store.Save(next); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, s.store.Get())
	default:
		http.Error(w, "méthode refusée", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleExternal(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "méthode refusée", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "requête invalide")
		return
	}
	u, err := url.Parse(req.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https" && u.Scheme != "mailto") {
		writeError(w, http.StatusBadRequest, "lien externe invalide")
		return
	}
	if s.openExternal == nil {
		writeError(w, http.StatusServiceUnavailable, "ouverture externe indisponible")
		return
	}
	if err := s.openExternal(req.URL); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
