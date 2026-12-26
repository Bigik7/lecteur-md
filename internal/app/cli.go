package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"lecteurmd/internal/markdown"
)

const Version = "1.0.0"

// Options is the parsed command line.
type Options struct {
	File    string
	Serve   bool
	Addr    string
	Help    bool
	Version bool
}

// ParseArgs interprets LecteurMD command-line arguments.
// The first existing path, or the first non-flag argument, becomes the file to open.
// This lets Windows pass a .md path when the user drops a file onto the .exe
// or sets LecteurMD as the default Markdown application.
func ParseArgs(args []string) (Options, error) {
	opts := Options{Addr: "127.0.0.1:0"}
	var positional []string

	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--":
			positional = append(positional, args[i+1:]...)
			i = len(args)
		case a == "-h" || a == "--help" || a == "/?":
			opts.Help = true
		case a == "-v" || a == "--version":
			opts.Version = true
		case a == "--serve":
			opts.Serve = true
		case a == "--addr":
			if i+1 >= len(args) {
				return opts, fmt.Errorf("option --addr requiert une adresse")
			}
			i++
			opts.Addr = args[i]
		case strings.HasPrefix(a, "--addr="):
			opts.Addr = strings.TrimPrefix(a, "--addr=")
		case strings.HasPrefix(a, "-"):
			return opts, fmt.Errorf("option inconnue: %s", a)
		default:
			positional = append(positional, a)
		}
	}

	if len(positional) > 0 {
		opts.File = ChooseInputFile(positional)
	}
	return opts, nil
}

// ChooseInputFile picks the document path from positional arguments.
func ChooseInputFile(args []string) string {
	for _, a := range args {
		a = strings.Trim(a, `"'`)
		if a == "" {
			continue
		}
		if info, err := os.Stat(a); err == nil && !info.IsDir() {
			return a
		}
	}
	if len(args) == 0 {
		return ""
	}
	return strings.Trim(args[0], `"'`)
}

// HelpText is the French usage message.
func HelpText() string {
	return `LecteurMD — lecteur de fichiers Markdown

Usage:
  LecteurMD.exe [fichier.md]
  LecteurMD.exe --help

Ouvre un fichier Markdown (.md, .markdown, .txt) dans une fenêtre de lecture.
Sans argument, l'écran d'accueil permet d'ouvrir un fichier ou de le glisser-déposer.
`
}

// ValidateOpenPath checks that a path can be opened as a Markdown document.
func ValidateOpenPath(path string) error {
	if strings.TrimSpace(path) == "" {
		return fmt.Errorf("aucun fichier indiqué")
	}
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("fichier introuvable: %s", path)
	}
	if info.IsDir() {
		return fmt.Errorf("le chemin est un dossier: %s", path)
	}
	if info.Size() > 20<<20 {
		return fmt.Errorf("fichier trop volumineux (maximum 20 Mo)")
	}
	if !markdown.IsMarkdownName(path) {
		ext := strings.ToLower(filepath.Ext(path))
		if ext != "" {
			return fmt.Errorf("type de fichier non pris en charge: %s", ext)
		}
	}
	return nil
}
