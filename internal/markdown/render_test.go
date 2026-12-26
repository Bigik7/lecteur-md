package markdown

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderGFMFeatures(t *testing.T) {
	src := []byte(`# Titre principal

Paragraphe avec **gras**, *italique* et ~~barré~~.

## Listes

- un
- deux
  - imbriqué

1. premier
2. second

- [x] tâche faite
- [ ] tâche à faire

## Tableau

| Nom | Rôle |
| --- | --- |
| Ada | Lecture |
| Lin | Rendu |

> Une citation utile.

---

## Code

` + "```go\npackage main\nfunc main() {}\n```" + `

[Lien externe](https://example.com)

![Locale](images/schema.png)
`)

	doc, err := Render(src, filepath.Join("docs", "guide.md"))
	if err != nil {
		t.Fatal(err)
	}
	html := doc.HTML
	checks := []string{
		"<h1",
		"<strong>gras</strong>",
		"<em>italique</em>",
		"<del>barré</del>",
		"<ul>",
		"<ol>",
		`type="checkbox"`,
		"<table>",
		"<blockquote>",
		"<hr",
		`class="code-block"`,
		`data-copy`,
		`href="https://example.com"`,
		`/asset?path=`,
	}
	for _, want := range checks {
		if !strings.Contains(html, want) {
			t.Errorf("HTML missing %q\n%s", want, html)
		}
	}
	if strings.Contains(html, `src="images/schema.png"`) {
		t.Errorf("relative image was not rewritten: %s", html)
	}
	if len(doc.TOC) < 4 {
		t.Fatalf("expected TOC headings, got %#v", doc.TOC)
	}
	if doc.TOC[0].Text != "Titre principal" || doc.TOC[0].Level != 1 {
		t.Errorf("unexpected first heading: %#v", doc.TOC[0])
	}
	if doc.Title != "Titre principal" {
		t.Errorf("title = %q", doc.Title)
	}
}

func TestResolveLocalRef(t *testing.T) {
	doc := filepath.Join("C:", "notes", "projet", "readme.md")
	// Use OS-independent Join for the expected relative resolution.
	doc = filepath.Join(string(filepath.Separator), "notes", "projet", "readme.md")

	got, local := ResolveLocalRef(doc, "images/photo.png")
	if !local {
		t.Fatal("expected local image")
	}
	want := filepath.Join(string(filepath.Separator), "notes", "projet", "images", "photo.png")
	if got != want {
		t.Errorf("relative: got %q want %q", got, want)
	}

	got, local = ResolveLocalRef(doc, "../assets/logo.svg")
	if !local {
		t.Fatal("expected parent-relative image")
	}
	want = filepath.Join(string(filepath.Separator), "notes", "assets", "logo.svg")
	if got != want {
		t.Errorf("parent relative: got %q want %q", got, want)
	}

	got, local = ResolveLocalRef(doc, "images/photo%20ete.png")
	if !local {
		t.Fatal("expected escaped local image")
	}
	want = filepath.Join(string(filepath.Separator), "notes", "projet", "images", "photo ete.png")
	if got != want {
		t.Errorf("escaped: got %q want %q", got, want)
	}

	for _, ext := range []string{
		"https://cdn.example/a.png",
		"http://example.com/a.png",
		"data:image/png;base64,aaa",
		"#section",
		"mailto:a@b.c",
	} {
		if _, local := ResolveLocalRef(doc, ext); local {
			t.Errorf("%q should be treated as external", ext)
		}
	}
}

func TestResolveLocalRefWindowsStyle(t *testing.T) {
	got, local := ResolveLocalRef(`C:\docs\guide.md`, `images\schema.png`)
	if !local {
		t.Fatal("expected local")
	}
	if !strings.Contains(got, "schema.png") {
		t.Errorf("got %q", got)
	}

	got, local = ResolveLocalRef(`/tmp/guide.md`, `C:/docs/img.png`)
	if !local {
		t.Fatal("expected windows absolute path to be local")
	}
	if !strings.Contains(strings.ReplaceAll(got, "\\", "/"), "docs/img.png") && !strings.Contains(got, "img.png") {
		t.Errorf("got %q", got)
	}
}

func TestIsMarkdownName(t *testing.T) {
	yes := []string{"a.md", "A.MD", "note.markdown", "x.txt", `C:\tmp\f.MD`}
	no := []string{"a.png", "md", "file.exe", ""}
	for _, n := range yes {
		if !IsMarkdownName(n) {
			t.Errorf("%q should be accepted", n)
		}
	}
	for _, n := range no {
		if IsMarkdownName(n) {
			t.Errorf("%q should be rejected", n)
		}
	}
}

func TestRenderFromDiskSample(t *testing.T) {
	dir := t.TempDir()
	imgDir := filepath.Join(dir, "images")
	if err := os.Mkdir(imgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(imgDir, "dot.png"), []byte{0x89, 0x50, 0x4E, 0x47}, 0o644); err != nil {
		t.Fatal(err)
	}
	mdPath := filepath.Join(dir, "exemple.md")
	src := []byte("# Exemple\n\n![point](images/dot.png)\n")
	if err := os.WriteFile(mdPath, src, 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := Render(src, mdPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(doc.HTML, "/asset?path=") {
		t.Errorf("rendered HTML does not rewrite the local image\n%s", doc.HTML)
	}
	if strings.Contains(doc.HTML, `src="images/dot.png"`) {
		t.Errorf("relative image path still present\n%s", doc.HTML)
	}
}

func TestHighlightCSSContainsThemes(t *testing.T) {
	css := HighlightCSS()
	if !strings.Contains(css, ".theme-light") || !strings.Contains(css, ".theme-dark") {
		t.Fatalf("theme-scoped chroma CSS missing")
	}
}
