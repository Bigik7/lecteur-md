package markdown

import (
	"bytes"
	"fmt"
	"html"
	"net/url"
	"path"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// Heading is one entry in the document table of contents.
type Heading struct {
	Level int    `json:"level"`
	ID    string `json:"id"`
	Text  string `json:"text"`
}

// Document is a rendered Markdown file ready for the UI.
type Document struct {
	Path     string    `json:"path"`
	Name     string    `json:"name"`
	Title    string    `json:"title"`
	Dir      string    `json:"dir"`
	HTML     string    `json:"html"`
	TOC      []Heading `json:"toc"`
	Warnings []string  `json:"warnings,omitempty"`
}

// Render converts Markdown source to HTML with GitHub Flavored Markdown,
// syntax-highlighted fenced code, heading IDs, and local image URLs rewritten
// so the desktop UI can load them from the document directory.
func Render(source []byte, docPath string) (*Document, error) {
	source = bytes.TrimPrefix(source, []byte{0xEF, 0xBB, 0xBF})
	if !utf8.Valid(source) {
		source = decodeWindows1252(source)
	}

	md := goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,
			extension.Footnote,
			highlighting.NewHighlighting(
				highlighting.WithStyle("github"),
				highlighting.WithGuessLanguage(true),
				highlighting.WithFormatOptions(
					chromahtml.WithClasses(true),
					chromahtml.WithLineNumbers(false),
				),
				highlighting.WithWrapperRenderer(codeWrapper),
			),
		),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
		),
		goldmark.WithRendererOptions(),
	)

	reader := text.NewReader(source)
	doc := md.Parser().Parse(reader)
	rewriteLocalImages(doc, docPath)

	var buf bytes.Buffer
	if err := md.Renderer().Render(&buf, source, doc); err != nil {
		return nil, fmt.Errorf("rendu Markdown: %w", err)
	}

	toc := collectTOC(doc, source)
	title := ""
	if len(toc) > 0 {
		title = toc[0].Text
	}
	name := filepath.Base(docPath)
	if name == "." || name == string(filepath.Separator) || name == "" {
		name = "document.md"
	}
	if title == "" {
		title = strings.TrimSuffix(name, filepath.Ext(name))
	}

	return &Document{
		Path:  docPath,
		Name:  name,
		Title: title,
		Dir:   filepath.Dir(docPath),
		HTML:  buf.String(),
		TOC:   toc,
	}, nil
}

// HighlightCSS returns chroma CSS for light and dark themes, scoped so both
// can live in the same page.
func HighlightCSS() string {
	light := chromaCSS("github")
	dark := chromaCSS("github-dark")
	if dark == "" {
		dark = chromaCSS("monokai")
	}
	return "/* light */\n" + prefixCSS(light, ".theme-light") + "\n/* dark */\n" + prefixCSS(dark, ".theme-dark")
}

func chromaCSS(styleName string) string {
	style := styles.Get(styleName)
	if style == nil {
		return ""
	}
	formatter := chromahtml.New(chromahtml.WithClasses(true))
	var buf bytes.Buffer
	_ = formatter.WriteCSS(&buf, style)
	return buf.String()
}

func prefixCSS(css, prefix string) string {
	var out strings.Builder
	for _, line := range strings.Split(css, "\n") {
		trim := strings.TrimSpace(line)
		if trim == "" {
			out.WriteByte('\n')
			continue
		}
		if strings.HasPrefix(trim, "/*") {
			if i := strings.Index(trim, "*/"); i >= 0 {
				trim = strings.TrimSpace(trim[i+2:])
			} else {
				continue
			}
		}
		if trim == "" {
			continue
		}
		if i := strings.Index(trim, "{"); i >= 0 {
			selectors := strings.Split(trim[:i], ",")
			kept := selectors[:0]
			for _, sel := range selectors {
				sel = strings.TrimSpace(sel)
				if sel == "" {
					continue
				}
				kept = append(kept, prefix+" "+sel)
			}
			out.WriteString(strings.Join(kept, ", "))
			out.WriteString(" ")
			out.WriteString(strings.TrimSpace(trim[i:]))
			out.WriteByte('\n')
			continue
		}
		out.WriteString(trim)
		out.WriteByte('\n')
	}
	return out.String()
}

func codeWrapper(w util.BufWriter, c highlighting.CodeBlockContext, entering bool) {
	if entering {
		lang := "texte"
		if l, ok := c.Language(); ok && len(l) > 0 {
			lang = string(l)
		}
		_, _ = w.WriteString(`<div class="code-block"><div class="code-toolbar"><span class="code-lang">`)
		_, _ = w.WriteString(html.EscapeString(lang))
		_, _ = w.WriteString(`</span><button type="button" class="copy-btn" data-copy>Copier</button></div>`)
		return
	}
	_, _ = w.WriteString(`</div>`)
}

func rewriteLocalImages(doc ast.Node, docPath string) {
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		img, ok := n.(*ast.Image)
		if !ok {
			return ast.WalkContinue, nil
		}
		dest := string(img.Destination)
		resolved, local := ResolveLocalRef(docPath, dest)
		if !local {
			return ast.WalkContinue, nil
		}
		img.Destination = []byte("/asset?path=" + url.QueryEscape(resolved))
		return ast.WalkContinue, nil
	})
}

func collectTOC(doc ast.Node, source []byte) []Heading {
	var toc []Heading
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		h, ok := n.(*ast.Heading)
		if !ok {
			return ast.WalkContinue, nil
		}
		id := ""
		if v, ok := h.AttributeString("id"); ok {
			switch t := v.(type) {
			case []byte:
				id = string(t)
			case string:
				id = t
			}
		}
		text := headingText(h, source)
		if id == "" {
			id = slugify(text)
		}
		toc = append(toc, Heading{Level: h.Level, ID: id, Text: text})
		return ast.WalkContinue, nil
	})
	return toc
}

func headingText(h *ast.Heading, source []byte) string {
	var b strings.Builder
	_ = ast.Walk(h, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch t := n.(type) {
		case *ast.Text:
			b.Write(t.Segment.Value(source))
		case *ast.String:
			b.Write(t.Value)
		}
		return ast.WalkContinue, nil
	})
	return strings.TrimSpace(b.String())
}

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	lastDash := false
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			lastDash = false
			continue
		}
		if !lastDash {
			b.WriteByte('-')
			lastDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

// ResolveLocalRef resolves a Markdown image or link destination against the
// directory of the open document. External URLs (http, https, data, mailto)
// are reported as non-local.
func ResolveLocalRef(docPath, ref string) (string, bool) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return "", false
	}
	lower := strings.ToLower(ref)
	if strings.HasPrefix(lower, "http://") ||
		strings.HasPrefix(lower, "https://") ||
		strings.HasPrefix(lower, "data:") ||
		strings.HasPrefix(lower, "mailto:") ||
		strings.HasPrefix(lower, "app:") ||
		strings.HasPrefix(ref, "#") {
		return "", false
	}
	if strings.HasPrefix(lower, "file:") {
		u, err := url.Parse(ref)
		if err != nil {
			return "", false
		}
		p := u.Path
		if p == "" {
			p = u.Opaque
		}
		if decoded, err := url.PathUnescape(p); err == nil {
			p = decoded
		}
		return filepath.Clean(filepath.FromSlash(p)), true
	}

	cleaned := ref
	if i := strings.IndexAny(cleaned, "?#"); i >= 0 {
		cleaned = cleaned[:i]
	}
	if decoded, err := url.PathUnescape(cleaned); err == nil {
		cleaned = decoded
	}
	cleaned = strings.ReplaceAll(cleaned, "\\", "/")
	cleaned = filepath.FromSlash(cleaned)

	if filepath.IsAbs(cleaned) {
		return filepath.Clean(cleaned), true
	}
	// Windows absolute path written with forward slashes, e.g. C:/docs/img.png
	slash := strings.ReplaceAll(cleaned, "\\", "/")
	if len(slash) >= 3 && slash[1] == ':' && slash[2] == '/' {
		return filepath.Clean(cleaned), true
	}

	base := "."
	if docPath != "" {
		base = filepath.Dir(docPath)
	}
	return filepath.Clean(filepath.Join(base, cleaned)), true
}

// IsMarkdownName reports whether a file name looks like a readable document.
func IsMarkdownName(name string) bool {
	ext := strings.ToLower(path.Ext(strings.ReplaceAll(name, "\\", "/")))
	switch ext {
	case ".md", ".markdown", ".mdown", ".mkd", ".txt":
		return true
	default:
		return false
	}
}

func decodeWindows1252(b []byte) []byte {
	// Map the Windows-1252 C1 range, then treat remaining bytes as Latin-1.
	var out bytes.Buffer
	out.Grow(len(b))
	for _, c := range b {
		if c < 0x80 {
			out.WriteByte(c)
			continue
		}
		r := windows1252[c]
		if r == 0 {
			r = rune(c)
		}
		out.WriteRune(r)
	}
	return out.Bytes()
}

var windows1252 = map[byte]rune{
	0x80: '€', 0x82: '‚', 0x83: 'ƒ', 0x84: '„', 0x85: '…', 0x86: '†', 0x87: '‡',
	0x88: 'ˆ', 0x89: '‰', 0x8A: 'Š', 0x8B: '‹', 0x8C: 'Œ', 0x8E: 'Ž',
	0x91: '‘', 0x92: '’', 0x93: '“', 0x94: '”', 0x95: '•', 0x96: '–', 0x97: '—',
	0x98: '˜', 0x99: '™', 0x9A: 'š', 0x9B: '›', 0x9C: 'œ', 0x9E: 'ž', 0x9F: 'Ÿ',
}
