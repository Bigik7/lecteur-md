package app

import (
	"path/filepath"
	"testing"
)

func TestSettingsPersistThemeAndRecents(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	st := NewStore(path)
	cur := st.Get()
	cur.Theme = "dark"
	cur.FontSize = 20
	cur.TOCVisible = false
	if err := st.Save(cur); err != nil {
		t.Fatal(err)
	}
	if err := st.RememberFile("/tmp/un.md"); err != nil {
		t.Fatal(err)
	}
	if err := st.RememberFile("/tmp/deux.md"); err != nil {
		t.Fatal(err)
	}
	if err := st.RememberFile("/tmp/un.md"); err != nil {
		t.Fatal(err)
	}

	st2 := NewStore(path)
	got := st2.Get()
	if got.Theme != "dark" || got.FontSize != 20 || got.TOCVisible {
		t.Errorf("reloaded settings = %#v", got)
	}
	if len(got.RecentFiles) != 2 || got.RecentFiles[0] != "/tmp/un.md" {
		t.Errorf("recents = %#v", got.RecentFiles)
	}
}

func TestSettingsNormalizeInvalid(t *testing.T) {
	s := Settings{Theme: "neon", FontSize: 99}.normalized()
	if s.Theme != "light" || s.FontSize != defaultFontPx {
		t.Errorf("normalized = %#v", s)
	}
}
