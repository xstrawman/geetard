package printsheet

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"geetard/internal/client"
)

// FileName is a safe, readable PDF name for a tab.
func FileName(tab client.TabDetail) string {
	base := sanitize(strings.TrimSpace(tab.Artist + " - " + strings.TrimSpace(tab.Song)))
	if strings.TrimSpace(tab.Song) == "" || base == "" {
		base = "GEETARD sheet"
	}
	if tab.Version > 1 {
		base += fmt.Sprintf(" (v%d)", tab.Version)
	}
	if r := []rune(base); len(r) > 120 {
		base = string(r[:120])
	}
	return base + ".pdf"
}

// Write lays out the tab, writes the PDF into dir, and returns the path.
func Write(dir string, tab client.TabDetail) (string, error) {
	if dir == "" {
		return "", fmt.Errorf("no print folder")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, FileName(tab))
	if err := os.WriteFile(path, Bytes(Build(tab)), 0o644); err != nil {
		return "", err
	}
	return path, nil
}

func sanitize(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range s {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
			dash = false
		case r == ' ' || r == '-' || r == '_' || r == '&' || r == '\'' || r == ',':
			b.WriteRune(r)
			dash = false
		default:
			if !dash {
				b.WriteByte('-')
				dash = true
			}
		}
	}
	return strings.Trim(strings.TrimSpace(b.String()), "-")
}
