package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseArgsFile(t *testing.T) {
	dir := t.TempDir()
	md := filepath.Join(dir, "notes.md")
	if err := os.WriteFile(md, []byte("# Hi\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	opts, err := ParseArgs([]string{md})
	if err != nil {
		t.Fatal(err)
	}
	if opts.File != md {
		t.Errorf("file = %q want %q", opts.File, md)
	}
	if opts.Serve {
		t.Error("serve should be false")
	}
}

func TestParseArgsQuotedWindowsPath(t *testing.T) {
	opts, err := ParseArgs([]string{`"C:\Users\Ada\Documents\guide.md"`})
	if err != nil {
		t.Fatal(err)
	}
	if opts.File != `C:\Users\Ada\Documents\guide.md` {
		t.Errorf("file = %q", opts.File)
	}
}

func TestParseArgsFlags(t *testing.T) {
	opts, err := ParseArgs([]string{"--serve", "--addr", "127.0.0.1:8765", "doc.md"})
	if err != nil {
		t.Fatal(err)
	}
	if !opts.Serve {
		t.Error("expected --serve")
	}
	if opts.Addr != "127.0.0.1:8765" {
		t.Errorf("addr = %q", opts.Addr)
	}
	if opts.File != "doc.md" {
		t.Errorf("file = %q", opts.File)
	}

	opts, err = ParseArgs([]string{"--help"})
	if err != nil {
		t.Fatal(err)
	}
	if !opts.Help {
		t.Error("expected help")
	}

	if _, err := ParseArgs([]string{"--inconnu"}); err == nil {
		t.Error("expected error for unknown flag")
	}
}

func TestParseArgsEmptyOpensWelcome(t *testing.T) {
	opts, err := ParseArgs(nil)
	if err != nil {
		t.Fatal(err)
	}
	if opts.File != "" {
		t.Errorf("expected empty file, got %q", opts.File)
	}
}

func TestChooseInputFilePrefersExisting(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "absent.md")
	present := filepath.Join(dir, "present.md")
	if err := os.WriteFile(present, []byte("ok"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := ChooseInputFile([]string{missing, present})
	if got != present {
		t.Errorf("got %q want %q", got, present)
	}
}

func TestValidateOpenPath(t *testing.T) {
	dir := t.TempDir()
	md := filepath.Join(dir, "ok.md")
	if err := os.WriteFile(md, []byte("# x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := ValidateOpenPath(md); err != nil {
		t.Fatal(err)
	}
	if err := ValidateOpenPath(filepath.Join(dir, "nope.md")); err == nil {
		t.Error("expected missing file error")
	}
	if err := ValidateOpenPath(dir); err == nil {
		t.Error("expected directory error")
	}
	png := filepath.Join(dir, "x.png")
	if err := os.WriteFile(png, []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := ValidateOpenPath(png); err == nil {
		t.Error("expected unsupported type")
	}
}
