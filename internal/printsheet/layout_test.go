package printsheet

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"geetard/internal/client"
)

func sampleTab(raw string) client.TabDetail {
	return client.TabDetail{
		Path:    "willie-nelson/always-on-my-mind",
		Artist:  "Willie Nelson",
		Song:    "Always On My Mind",
		Version: 3,
		Type:    "Chords",
		Capo:    "1",
		Tuning:  "E A D G B E (Standard)",
		Raw:     raw,
	}
}

func TestBuild_keepsChordColumns(t *testing.T) {
	s := Build(sampleTab("[tab][ch]G[/ch]      [ch]D[/ch]\nMaybe I didn't love you[/tab]"))
	if len(s.Pages) != 1 {
		t.Fatalf("pages %d", len(s.Pages))
	}
	lines := s.Pages[0].Lines
	if len(lines) != 2 {
		t.Fatalf("lines %+v", lines)
	}
	if lines[0].Spans[0].Text != "G" || !lines[0].Spans[0].Bold || lines[0].Spans[0].Col != 0 {
		t.Fatalf("first span %+v", lines[0].Spans[0])
	}
	if lines[0].Spans[1].Bold {
		t.Fatalf("gap must not be bold: %+v", lines[0].Spans[1])
	}
	if len(lines[0].Spans) != 3 || !lines[0].Spans[2].Bold || lines[0].Spans[2].Col != 7 {
		t.Fatalf("chord spans %+v", lines[0].Spans)
	}
	if lines[1].Spans[0].Bold {
		t.Fatalf("body must not be bold: %+v", lines[1].Spans[0])
	}
}

func TestBuild_usesBigFontForShortSheet(t *testing.T) {
	s := Build(sampleTab("[ch]G[/ch]\nhello"))
	if s.FontSize != MaxFont {
		t.Fatalf("font %v", s.FontSize)
	}
	if len(s.Pages) != 1 {
		t.Fatalf("pages %d", len(s.Pages))
	}
}

func TestBuild_fontFitsPrintableWidth(t *testing.T) {
	long := strings.Repeat("x", 60)
	s := Build(sampleTab("[ch]G[/ch]\n" + long))
	if len(s.Pages) != 1 {
		t.Fatal("expected one page")
	}
	maxX := 0.0
	for _, line := range s.Pages[0].Lines {
		for _, sp := range line.Spans {
			x := s.Margin + float64(sp.Col)*s.FontSize*charFactor
			if w := x + float64(len([]rune(sp.Text)))*s.FontSize*charFactor; w > maxX {
				maxX = w
			}
		}
	}
	if maxX > s.PageW-s.Margin+0.01 {
		t.Fatalf("text at %.2f exceeds right margin %.2f", maxX, s.PageW-s.Margin)
	}
}

func TestBuild_onePageFillsHeight(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 24; i++ {
		b.WriteString("a lyric line\n")
	}
	s := Build(sampleTab(b.String()))
	if len(s.Pages) != 1 {
		t.Fatalf("pages %d", len(s.Pages))
	}
	if s.Lead < s.FontSize*leadRatio-0.01 {
		t.Fatalf("lead %v below the line height for font %v", s.Lead, s.FontSize)
	}
	if used := float64(len(s.Pages[0].Lines)) * s.Lead; used < s.BodyHeight()*0.99 {
		t.Fatalf("sheet uses %v of %v points", used, s.BodyHeight())
	}
}

func TestBuild_paginatesLongSheet(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 200; i++ {
		b.WriteString("a lyric line\r\n")
	}
	s := Build(sampleTab(b.String()))
	if len(s.Pages) < 2 {
		t.Fatalf("pages %d", len(s.Pages))
	}
	if s.FontSize < MinFont && s.FontSize > 5 {
		t.Fatalf("font too small for a paginated sheet: %v", s.FontSize)
	}
	seen := 0
	for _, p := range s.Pages {
		seen += len(p.Lines)
	}
	if seen != 200 {
		t.Fatalf("lost lines: %d", seen)
	}
}

func TestBuild_tabsExpand(t *testing.T) {
	s := Build(sampleTab("[ch]G[/ch]\tD"))
	line := s.Pages[0].Lines[0]
	// G at column 0. The tab after it moves D to column 4.
	if line.Width != 5 {
		t.Fatalf("width %d, spans %+v", line.Width, line.Spans)
	}
	sp := line.Spans
	if len(sp) != 2 || sp[1].Text != "   D" || strings.ContainsAny(sp[1].Text, "\t") {
		t.Fatalf("spans %+v", sp)
	}
}

func TestFileName_sanitizes(t *testing.T) {
	tab := client.TabDetail{Artist: "AC/DC", Song: "Back In Black: Live?", Version: 2}
	got := FileName(tab)
	if got != "AC-DC - Back In Black- Live (v2).pdf" {
		t.Fatalf("%q", got)
	}
}

func TestWrite_createsPDF(t *testing.T) {
	dir := t.TempDir()
	path, err := Write(dir, sampleTab("[ch]G[/ch]\nhello"))
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(path) != dir || !strings.HasSuffix(path, ".pdf") {
		t.Fatalf("%q", path)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(b), "%PDF-1.4") {
		t.Fatalf("%q", string(b[:12]))
	}
}
