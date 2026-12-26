package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"sync"
)

const (
	maxRecents    = 12
	defaultFontPx = 17
	minFontPx     = 13
	maxFontPx     = 28
	themeLight    = "light"
	themeDark     = "dark"
)

// Settings is persisted between launches.
type Settings struct {
	Theme       string   `json:"theme"`
	FontSize    int      `json:"fontSize"`
	TOCVisible  bool     `json:"tocVisible"`
	RecentFiles []string `json:"recentFiles"`
}

func DefaultSettings() Settings {
	return Settings{
		Theme:      themeLight,
		FontSize:   defaultFontPx,
		TOCVisible: true,
	}
}

func (s Settings) normalized() Settings {
	if s.Theme != themeDark {
		s.Theme = themeLight
	}
	if s.FontSize < minFontPx || s.FontSize > maxFontPx {
		s.FontSize = defaultFontPx
	}
	if s.RecentFiles == nil {
		s.RecentFiles = []string{}
	}
	if len(s.RecentFiles) > maxRecents {
		s.RecentFiles = s.RecentFiles[:maxRecents]
	}
	return s
}

// Store loads and saves settings on disk.
type Store struct {
	path string
	mu   sync.Mutex
	cur  Settings
}

func NewStore(path string) *Store {
	st := &Store{path: path, cur: DefaultSettings()}
	_ = st.Load()
	return st
}

func DefaultConfigPath() string {
	if runtime.GOOS == "windows" {
		if appdata := os.Getenv("APPDATA"); appdata != "" {
			return filepath.Join(appdata, "LecteurMD", "config.json")
		}
	}
	if dir, err := os.UserConfigDir(); err == nil {
		return filepath.Join(dir, "lecteurmd", "config.json")
	}
	return filepath.Join(".", "lecteurmd-config.json")
}

func (s *Store) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := os.ReadFile(s.path)
	if err != nil {
		s.cur = DefaultSettings()
		return err
	}
	var cur Settings
	if err := json.Unmarshal(data, &cur); err != nil {
		s.cur = DefaultSettings()
		return err
	}
	s.cur = cur.normalized()
	return nil
}

func (s *Store) Get() Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cur.normalized()
}

func (s *Store) Save(next Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cur = next.normalized()
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s.cur, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0o644)
}

func (s *Store) RememberFile(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	cur := s.Get()
	out := []string{abs}
	for _, p := range cur.RecentFiles {
		if samePath(p, abs) {
			continue
		}
		out = append(out, p)
		if len(out) >= maxRecents {
			break
		}
	}
	cur.RecentFiles = out
	return s.Save(cur)
}

func samePath(a, b string) bool {
	if runtime.GOOS == "windows" {
		return equalFoldPath(a, b)
	}
	return filepath.Clean(a) == filepath.Clean(b)
}

func equalFoldPath(a, b string) bool {
	return filepath.Clean(a) == filepath.Clean(b) ||
		len(a) == len(b) && (a == b || filepath.Clean(a) == filepath.Clean(b))
}
