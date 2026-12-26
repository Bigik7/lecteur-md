package app

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUIRenderingFrenchSample(t *testing.T) {
	sample := filepath.Join("..", "..", "testdata", "exemple-francais.md")
	if _, err := os.Stat(sample); err != nil {
		t.Fatal(err)
	}

	srv := newTestServer(t)
	payload, _ := json.Marshal(map[string]string{"path": sample})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/open", bytes.NewReader(payload))
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("open sample: %d %s", rec.Code, rec.Body.String())
	}

	var doc struct {
		HTML  string `json:"html"`
		Title string `json:"title"`
		TOC   []struct {
			Text string `json:"text"`
		} `json:"toc"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Title != "Guide de lecture LecteurMD" {
		t.Errorf("title = %q", doc.Title)
	}
	for _, want := range []string{
		"Guide de lecture LecteurMD",
		"<table>",
		"Ctrl+O",
		`type="checkbox"`,
		"code-block",
		"Copier",
		"/asset?path=",
		"schema-lecture.png",
		"<blockquote>",
	} {
		if !strings.Contains(doc.HTML, want) {
			t.Errorf("sample render missing %q", want)
		}
	}
	if len(doc.TOC) < 6 {
		t.Errorf("expected a rich TOC, got %d entries", len(doc.TOC))
	}

	index := getBody(t, srv, "/")
	for _, want := range []string{"Ouvrir un fichier .md", "Glissez-déposez un fichier ici", "Sommaire", "Récents", "Sombre"} {
		if !strings.Contains(index, want) {
			t.Errorf("index missing %q", want)
		}
	}
}
