package tui

import (
	"strings"

	"charm.land/lipgloss/v2"
	"geetard/internal/theme"
)

const appVersion = "0.3.0"

func (m Model) styles() theme.Styles {
	return theme.SetBorder(theme.Apply(theme.Must(m.Sel.Theme)), m.Sel.Border)
}

// frameWidth is the full width of the screen, kept above a usable minimum.
func (m Model) frameWidth() int {
	w := m.Width
	if w <= 0 {
		w = 80
	}
	if w < 24 {
		w = 24
	}
	return w
}

// boxChrome is the space a box adds around its text: 1 cell border on each
// side, 1 cell padding on each side, and 1 cell margin on each side.
const boxChrome = 6

// contentWidth is the text width inside one full-width box.
func (m Model) contentWidth(st theme.Styles) int {
	w := m.frameWidth() - boxChrome
	if w < 16 {
		w = 16
	}
	return w
}

// boxWidth is the Width() value that makes the box fill the frame.
func (m Model) boxWidth(st theme.Styles) int {
	w := m.frameWidth() - boxChrome + 2
	if w < 16 {
		w = 16
	}
	return w
}

func (m Model) bodyBox(st theme.Styles) lipgloss.Style {
	return st.Box.Width(m.boxWidth(st))
}

// twoBoxWidths splits the frame between the sheet and the diagram sidebar.
// The returned values are Width() values, not text widths.
func (m Model) twoBoxWidths() (sheet, sidebar int) {
	avail := m.frameWidth() - 8
	sheet = avail * 2 / 3
	sidebar = avail - sheet
	if sheet < 12 {
		sheet = 12
	}
	if sidebar < 12 {
		sidebar = 12
	}
	return sheet, sidebar
}

// chrome draws every screen the same way: wordmark and screen name, a rule,
// an optional meta line, the boxed body, and the key footer.
func (m Model) chrome(screen, context, meta, body, keys string) string {
	st := m.styles()
	w := m.frameWidth()

	head := st.Wordmark.Render("GEETARD") + st.Meta.Render(" "+appVersion+" · ") + st.Title.Render(screen)
	if context != "" {
		head += st.Meta.Render(" · ") + st.Body.Render(truncatePlain(context, w/2))
	}

	parts := []string{head, st.Rule.Render(strings.Repeat("─", w))}
	if meta != "" {
		parts = append(parts, st.Meta.Render(truncatePlain(meta, w)), "")
	}
	parts = append(parts, body, "", m.footerLine(st, keys))
	return lipgloss.JoinVertical(lipgloss.Left, parts...)
}

func (m Model) footerLine(st theme.Styles, keys string) string {
	status := m.Status
	if status == "" {
		return st.Footer.Render(keys)
	}
	w := m.frameWidth()
	ks := lipgloss.Width(keys)
	ss := lipgloss.Width(status)
	if ks+ss+3 <= w {
		return st.Footer.Render(keys+strings.Repeat(" ", w-ks-ss)) + st.Status.Render(status)
	}
	return st.Footer.Render(keys) + "\n" + st.Status.Render(status)
}

func truncatePlain(s string, n int) string {
	if n <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	if n == 1 {
		return "…"
	}
	return string(r[:n-1]) + "…"
}
