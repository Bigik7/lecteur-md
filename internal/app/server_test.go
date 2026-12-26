package app

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUIWelcomeFrench(t *testing.T) {
	srv := newTestServer(t)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("status %d", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		"LecteurMD",
		"Ouvrir un fichier .md",
		"Glissez-déposez",
		"Sommaire",
		"Récents",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("welcome UI missing %q", want)
		}
	}
}

func TestUIAssetsAndRendererHooks(t *testing.T) {
	srv := newTestServer(t)
	for _, path := range []string{"/app.css", "/app.js", "/chroma.css"} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != 200 {
			t.Errorf("%s status %d", path, rec.Code)
		}
		if rec.Body.Len() < 20 {
			t.Errorf("%s too small", path)
		}
	}
	js := getBody(t, srv, "/app.js")
	for _, want := range []string{"ctrlKey", "openDialog", "theme", "fontSize", "F5", "print"} {
		if !strings.Contains(js, want) {
			t.Errorf("app.js missing %q", want)
		}
	}
}

func TestOpenMarkdownAndRelativeImage(t *testing.T) {
	dir := t.TempDir()
	imgDir := filepath.Join(dir, "images")
	if err := os.Mkdir(imgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	png := []byte{
		0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x00, 0x00, 0x00, 0x0D,
		0x49, 0x48, 0x44, 0x52, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x02, 0x00, 0x00, 0x00, 0x90, 0x77, 0x53, 0xDE, 0x00, 0x00, 0x00,
		0x0C, 0x49, 0x44, 0x41, 0x54, 0x08, 0xD7, 0x63, 0xF8, 0xCF, 0xC0, 0x00,
		0x00, 0x00, 0x03, 0x00, 0x01, 0x18, 0xDD, 0x8D, 0xB4, 0x00, 0x00, 0x00,
		0x00, 0x49, 0x45, 0x4E, 0x44, 0xAE, 0x42, 0x60, 0x82,
	}
	imgPath := filepath.Join(imgDir, "schema.png")
	if err := os.WriteFile(imgPath, png, 0o644); err != nil {
		t.Fatal(err)
	}
	mdPath := filepath.Join(dir, "guide.md")
	src := "# Guide\n\n| A | B |\n| --- | --- |\n| 1 | 2 |\n\n- [ ] item\n\n```js\nconsole.log(1)\n```\n\n![schéma](images/schema.png)\n"
	if err := os.WriteFile(mdPath, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	srv := newTestServer(t)
	payload, _ := json.Marshal(map[string]string{"path": mdPath})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/open", bytes.NewReader(payload))
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("open status %d: %s", rec.Code, rec.Body.String())
	}
	var doc struct {
		HTML string `json:"html"`
		Name string `json:"name"`
		TOC  []any  `json:"toc"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Name != "guide.md" {
		t.Errorf("name = %q", doc.Name)
	}
	for _, want := range []string{"<table>", `type="checkbox"`, "code-block", "/asset?path="} {
		if !strings.Contains(doc.HTML, want) {
			t.Errorf("rendered HTML missing %q\n%s", want, doc.HTML)
		}
	}

	abs, _ := filepath.Abs(imgPath)
	assetURL := "/asset?path=" + url.QueryEscape(abs)
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, assetURL, nil)
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("asset status %d", rec.Code)
	}
	if rec.Body.Len() != len(png) {
		t.Errorf("asset size %d want %d", rec.Body.Len(), len(png))
	}

	state := getBody(t, srv, "/api/state")
	if !strings.Contains(state, "guide.md") {
		t.Errorf("state missing current document: %s", state)
	}
	if !strings.Contains(state, "recentFiles") {
		t.Errorf("state missing recents: %s", state)
	}
}

func TestSettingsAPIPersistsTheme(t *testing.T) {
	srv := newTestServer(t)
	body := `{"theme":"dark","fontSize":21,"tocVisible":true}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/settings", strings.NewReader(body))
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	got := getBody(t, srv, "/api/settings")
	if !strings.Contains(got, `"theme":"dark"`) && !strings.Contains(got, `"theme": "dark"`) {
		t.Errorf("theme not persisted: %s", got)
	}
}

func newTestServer(t *testing.T) *Server {
	t.Helper()
	store := NewStore(filepath.Join(t.TempDir(), "config.json"))
	return NewServer(store)
}

func getBody(t *testing.T, srv *Server, path string) string {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("%s status %d", path, rec.Code)
	}
	b, _ := io.ReadAll(rec.Body)
	return string(b)
}
