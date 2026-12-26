package main

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"runtime"

	"github.com/crgimenes/glaze"

	"lecteurmd/internal/app"
)

func main() {
	opts, err := app.ParseArgs(os.Args[1:])
	if err != nil {
		fail(err.Error())
		os.Exit(2)
	}
	if opts.Help {
		fmt.Print(app.HelpText())
		return
	}
	if opts.Version {
		fmt.Println("LecteurMD", app.Version)
		return
	}

	store := app.NewStore(app.DefaultConfigPath())
	srv := app.NewServer(store)
	srv.SetOpenExternal(openExternal)

	if opts.File != "" {
		if _, err := srv.OpenPath(opts.File); err != nil {
			if opts.Serve {
				fail(err.Error())
				os.Exit(1)
			}
			// Keep going: the welcome screen will show, and the UI can report later.
			fmt.Fprintln(os.Stderr, err.Error())
		}
	}

	ln, url, err := srv.Listen(opts.Addr)
	if err != nil {
		fail("Impossible de démarrer le lecteur: " + err.Error())
		os.Exit(1)
	}

	go func() {
		if err := http.Serve(ln, srv.Handler()); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}()

	if opts.Serve {
		fmt.Println(url)
		select {}
	}

	if err := runWindow(srv, url); err != nil {
		fail(err.Error())
		os.Exit(1)
	}
}

func runWindow(srv *app.Server, url string) error {
	w, err := glaze.New(false)
	if err != nil {
		return fmt.Errorf("Impossible d'ouvrir la fenêtre de lecture.\n\nSur Windows 11, le runtime Microsoft Edge WebView2 doit être présent (il est préinstallé).\n\nDétail: %v", err)
	}
	defer w.Destroy()

	srv.SetDialog(func() (string, error) {
		return w.OpenFile(glaze.FileDialogOptions{
			Title: "Ouvrir un fichier Markdown",
			Filters: []glaze.FileFilter{
				{Name: "Markdown", Extensions: []string{"md", "markdown", "txt"}},
				{Name: "Tous les fichiers", Extensions: []string{"*"}},
			},
		})
	})

	w.SetTitle("LecteurMD")
	w.SetSize(1280, 840, glaze.HintNone)
	w.Navigate(url)
	w.Run()
	return nil
}

func openExternal(raw string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", raw)
	case "darwin":
		cmd = exec.Command("open", raw)
	default:
		cmd = exec.Command("xdg-open", raw)
	}
	return cmd.Start()
}

func fail(msg string) {
	showError(msg)
}
