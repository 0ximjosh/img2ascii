package render

import (
	_ "embed"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/image/font/sfnt"
)

//go:embed JetBrainsMono-Regular.ttf
var jetBrainsMonoTTF []byte

// loadTTF returns the regular face for family. Ghostty falls back to its
// embedded JetBrains Mono when that family is not installed; so do we.
func loadTTF(family string) []byte {
	if b := findFamily(family); b != nil {
		return b
	}
	if !strings.EqualFold(family, "JetBrains Mono") {
		if b := findFamily("JetBrains Mono"); b != nil {
			return b
		}
	}
	return jetBrainsMonoTTF
}

func ghosttyFont() (family string, size float64) {
	family = "JetBrains Mono"
	size = 13
	haveFamily := false
	// shortcut: config-file includes are not loaded, follow them when font-family lives in a split file.
	for _, path := range ghosttyConfigPaths() {
		b, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(b), "\n") {
			key, val, ok := splitKV(line)
			if !ok {
				continue
			}
			switch key {
			case "font-family":
				if val == "" {
					family = "JetBrains Mono"
					haveFamily = false
					continue
				}
				if !haveFamily {
					family = val
					haveFamily = true
				}
			case "font-size":
				if val == "" {
					size = 13
					continue
				}
				if n, err := strconv.ParseFloat(val, 64); err == nil && n > 0 {
					size = n
				}
			}
		}
	}
	return family, size
}

func ghosttyConfigPaths() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	xdg := os.Getenv("XDG_CONFIG_HOME")
	if xdg == "" {
		xdg = filepath.Join(home, ".config")
	}
	app := filepath.Join(home, "Library", "Application Support", "com.mitchellh.ghostty")
	return []string{
		filepath.Join(xdg, "ghostty", "config.ghostty"),
		filepath.Join(xdg, "ghostty", "config"),
		filepath.Join(app, "config.ghostty"),
		filepath.Join(app, "config"),
	}
}

func splitKV(line string) (key, val string, ok bool) {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") {
		return "", "", false
	}
	key, val, ok = strings.Cut(line, "=")
	if !ok {
		return "", "", false
	}
	key = strings.TrimSpace(key)
	val = strings.TrimSpace(val)
	if len(val) >= 2 && val[0] == '"' && val[len(val)-1] == '"' {
		val = val[1 : len(val)-1]
	}
	return key, val, true
}

func fontDirs() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return []string{"/Library/Fonts"}
	}
	return []string{
		filepath.Join(home, "Library", "Fonts"),
		"/Library/Fonts",
		filepath.Join(home, ".local", "share", "fonts"),
		"/opt/homebrew/share/fonts",
	}
}

func findFamily(family string) []byte {
	var regular, other []byte
	for _, dir := range fontDirs() {
		_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			switch strings.ToLower(filepath.Ext(path)) {
			case ".ttf", ".otf":
			default:
				return nil
			}
			info, err := d.Info()
			// shortcut: skips .ttc collections and files over 2MB.
			if err != nil || info.Size() == 0 || info.Size() > 2<<20 {
				return nil
			}
			b, err := os.ReadFile(path)
			if err != nil {
				return nil
			}
			fam, sub, ok := faceNames(b)
			if !ok || !strings.EqualFold(fam, family) {
				return nil
			}
			switch strings.ToLower(sub) {
			case "", "regular", "roman":
				if regular == nil {
					regular = b
				}
			default:
				if other == nil {
					other = b
				}
			}
			return nil
		})
	}
	if regular != nil {
		return regular
	}
	return other
}

func faceNames(b []byte) (family, sub string, ok bool) {
	f, err := sfnt.Parse(b)
	if err != nil {
		return "", "", false
	}
	var buf sfnt.Buffer
	family = fontName(f, &buf, sfnt.NameIDTypographicFamily)
	if family == "" {
		family = fontName(f, &buf, sfnt.NameIDFamily)
	}
	sub = fontName(f, &buf, sfnt.NameIDTypographicSubfamily)
	if sub == "" {
		sub = fontName(f, &buf, sfnt.NameIDSubfamily)
	}
	return family, sub, family != ""
}

func fontName(f *sfnt.Font, buf *sfnt.Buffer, id sfnt.NameID) string {
	s, err := f.Name(buf, id)
	if err != nil {
		return ""
	}
	return s
}
