// Package printsheet turns a tab into a print-ready sheet: big monospace type,
// narrow margins, and one page when the song fits.
package printsheet

import (
	"fmt"
	"math"
	"strings"

	"geetard/internal/client"
)

// Page sizes in points (1 pt = 1/72 in).
const (
	LetterWidth  = 612.0
	LetterHeight = 792.0
)

const (
	Margin = 36.0 // 0.5 in on every side

	headerFont  = 11.0
	headerLead  = 15.0
	headerBlock = 43.0 // title + meta + rule + gap

	leadRatio = 1.24
	MaxFont   = 30.0
	MinFont   = 7.0
)

// Sizes of the Courier face. Both Courier and Courier-Bold advance 0.6 em.
const charFactor = 0.6

// Span is one run of text on a line. Col is the column where it starts.
type Span struct {
	Text string
	Col  int
	Bold bool
}

// Line is one display line of the sheet.
type Line struct {
	Spans []Span
	Width int
}

// Page holds the lines that fit on one printed page.
type Page struct {
	Lines []Line
}

// Sheet is a laid-out tab, ready to write as a PDF.
type Sheet struct {
	Pages    []Page
	FontSize float64
	Lead     float64 // baseline-to-baseline distance in points
	PageW    float64
	PageH    float64
	Margin   float64
	Title    string
	Meta     string
}

// Build lays out a tab. It picks the largest font that keeps the longest line
// inside the printable width. A short sheet fills one page; a long one uses
// MinFont and continues on more pages.
func Build(tab client.TabDetail) Sheet {
	s := Sheet{
		PageW:  LetterWidth,
		PageH:  LetterHeight,
		Margin: Margin,
		Title:  titleFor(tab),
		Meta:   metaFor(tab),
	}
	lines := sheetLines(tab.Raw)
	for len(lines) > 1 && lines[len(lines)-1].Width == 0 {
		lines = lines[:len(lines)-1]
	}
	if len(lines) == 0 {
		lines = []Line{{}}
	}

	maxCols := 1
	for _, l := range lines {
		if l.Width > maxCols {
			maxCols = l.Width
		}
	}

	printable := s.PageW - 2*s.Margin
	widthSize := printable / (charFactor * float64(maxCols))
	bodyH := s.PageH - 2*s.Margin - headerBlock
	onePage := bodyH / (float64(len(lines)) * leadRatio)

	size := math.Min(widthSize, MaxFont)
	if onePage >= MinFont {
		size = math.Min(size, onePage)
	} else {
		size = math.Min(size, MinFont)
	}
	if size < MinFont && widthSize >= MinFont {
		size = MinFont
	}
	if size < 2 {
		size = 2
	}
	s.FontSize = size

	capacity := int(bodyH/(size*leadRatio) + 1e-9)
	if capacity < 1 {
		capacity = 1
	}
	if len(lines) <= capacity {
		// One page: spread the lines down the sheet so the page is used.
		s.Lead = bodyH / float64(len(lines))
		if cap := size * 2.2; s.Lead > cap {
			s.Lead = cap
		}
		if s.Lead < size*leadRatio {
			s.Lead = size * leadRatio
		}
		s.Pages = []Page{{Lines: lines}}
		return s
	}

	s.Lead = size * leadRatio
	for start := 0; start < len(lines); start += capacity {
		end := start + capacity
		if end > len(lines) {
			end = len(lines)
		}
		s.Pages = append(s.Pages, Page{Lines: lines[start:end]})
	}
	return s
}

// BodyTop is the y of the top edge of the first sheet line.
func (s Sheet) BodyTop() float64 { return s.PageH - s.Margin - headerBlock }

// BodyHeight is the height available for sheet lines on every page.
func (s Sheet) BodyHeight() float64 { return s.BodyTop() - s.Margin }

func sheetLines(raw string) []Line {
	disp := client.Render(raw)
	out := make([]Line, 0, len(disp))
	for _, dl := range disp {
		var spans []Span
		col := 0
		for _, p := range dl.Parts {
			text := expandTabs(p.Text, col)
			if text == "" {
				continue
			}
			spans = append(spans, Span{Text: text, Col: col, Bold: p.Kind == client.KindChord})
			col += len([]rune(text))
		}
		out = append(out, Line{Spans: spans, Width: col})
	}
	return out
}

// expandTabs turns each tab into spaces up to the next 4-column stop.
func expandTabs(s string, col int) string {
	if !strings.Contains(s, "\t") {
		return s
	}
	var b strings.Builder
	for _, r := range s {
		if r != '\t' {
			b.WriteRune(r)
			col++
			continue
		}
		n := 4 - col%4
		b.WriteString(strings.Repeat(" ", n))
		col += n
	}
	return b.String()
}

func titleFor(t client.TabDetail) string {
	switch {
	case t.Artist != "" && t.Song != "":
		return t.Artist + " — " + t.Song
	case t.Song != "":
		return t.Song
	case t.Artist != "":
		return t.Artist
	default:
		return "GEETARD sheet"
	}
}

func metaFor(t client.TabDetail) string {
	var parts []string
	if t.Type != "" {
		parts = append(parts, t.Type)
	}
	if t.Version > 0 {
		parts = append(parts, fmt.Sprintf("v%d", t.Version))
	}
	if t.Capo != "" && t.Capo != "0" {
		parts = append(parts, "capo "+t.Capo)
	}
	if t.Tuning != "" {
		parts = append(parts, t.Tuning)
	}
	if t.Difficulty != "" {
		parts = append(parts, t.Difficulty)
	}
	if t.Rating > 0 {
		parts = append(parts, fmt.Sprintf("★ %.1f", t.Rating))
	}
	return strings.Join(parts, "  ·  ")
}
