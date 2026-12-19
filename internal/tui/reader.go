package tui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"geetard/internal/client"
	"geetard/internal/config"
	"geetard/internal/printsheet"
	"geetard/internal/theme"
)

type autoTick struct{}

func autoCmd(ms int) tea.Cmd {
	if ms < 100 {
		ms = 100
	}
	return tea.Tick(time.Duration(ms)*time.Millisecond, func(time.Time) tea.Msg {
		return autoTick{}
	})
}

func (m Model) updateAutoTick() (tea.Model, tea.Cmd) {
	if !m.AutoOn || m.State != StateReader {
		return m, nil
	}
	m.Scroll++
	m = m.clampScroll()
	return m, autoCmd(m.AutoMs)
}

func (m Model) updateReaderKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "j", "down":
		m = m.scrollBy(1)
	case "k", "up":
		m = m.scrollBy(-1)
	case "space":
		m = m.scrollBy(m.pageSize())
	case "a":
		m.AutoOn = !m.AutoOn
		if m.AutoOn {
			return m, autoCmd(m.AutoMs)
		}
	case "[":
		m.AutoMs += 50
		m.AutoMs = clampAutoMs(m.AutoMs)
	case "]":
		m.AutoMs -= 50
		m.AutoMs = clampAutoMs(m.AutoMs)
	case "p":
		path, err := printsheet.Write(m.PrintDir, m.Tab)
		if err != nil {
			m.Status = "print failed: " + err.Error()
		} else {
			m.Status = "printed " + path
		}
	}
	return m, nil
}

func (m Model) scrollBy(delta int) Model {
	m.Scroll += delta
	return m.clampScroll()
}

func (m Model) clampScroll() Model {
	max := len(m.Lines) - m.pageSize()
	if max < 0 {
		max = 0
	}
	if m.Scroll < 0 {
		m.Scroll = 0
	}
	if m.Scroll > max {
		m.Scroll = max
	}
	return m
}

func (m Model) readerAvailWidth() int {
	w := m.contentWidth(m.styles())
	if m.Sel.Diagrams == "sidebar" && m.frameWidth() >= 80 && len(m.Tab.Shapes) > 0 {
		sheet, _ := m.twoBoxWidths()
		w = sheet - m.styles().Box.GetHorizontalPadding()
	}
	if w < 20 {
		w = 20
	}
	return w
}

func (m Model) readerCols() int {
	return sheetColumns(m.readerAvailWidth(), m.Lines)
}

func (m Model) pageSize() int {
	n := sheetVisible(m) * m.readerCols()
	if n < 1 {
		return 1
	}
	return n
}

func sheetVisible(m Model) int {
	n := m.Height - 11
	if n < 3 {
		return 3
	}
	return n
}

func clampAutoMs(ms int) int {
	if ms < 100 {
		return 100
	}
	if ms > 2000 {
		return 2000
	}
	return ms
}

func readerView(m Model) string {
	st := m.styles()
	box := m.bodyBox(st)
	sheet := renderSheet(m, st)
	diagrams := renderDiagrams(st, m.Tab.Shapes)
	body := layoutReaderBody(m, st, box, sheet, diagrams)

	context := strings.TrimSpace(m.Tab.Artist + " — " + m.Tab.Song)
	if strings.TrimSpace(m.Tab.Song) == "" {
		context = strings.TrimSpace(m.Tab.Artist)
	}
	meta := tabMetaLine(m.Tab)
	if m.AutoOn {
		if meta != "" {
			meta += "  ·  "
		}
		meta += fmt.Sprintf("autoscroll %dms", m.AutoMs)
	}
	return m.chrome("read", context, meta, body,
		"j/k scroll · space page · a autoscroll · p print · s settings · ? help · q back")
}

func tabMetaLine(t client.TabDetail) string {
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

func layoutReaderBody(m Model, st theme.Styles, box lipgloss.Style, sheet, diagrams string) string {
	mode := m.Sel.Diagrams
	sidebar := mode == "sidebar" && m.frameWidth() >= 80 && diagrams != ""
	below := diagrams != "" && (mode == "below" || (mode == "sidebar" && m.frameWidth() < 80))
	switch {
	case sidebar:
		sheetW, diagW := m.twoBoxWidths()
		left := st.Box.Width(sheetW).Render(sheet)
		right := st.Box.Width(diagW).Render(diagrams)
		return lipgloss.JoinHorizontal(lipgloss.Top, left, right)
	case below:
		return lipgloss.JoinVertical(lipgloss.Left, box.Render(diagrams), box.Render(sheet))
	default:
		return box.Render(sheet)
	}
}

func renderSheet(m Model, st theme.Styles) string {
	rows := sheetVisible(m)
	cols := m.readerCols()
	if cols < 1 {
		cols = 1
	}
	avail := m.readerAvailWidth()
	colW := avail / cols
	if colW < 8 {
		colW = 8
	}
	var blocks []string
	for c := 0; c < cols; c++ {
		start := m.Scroll + c*rows
		if start < 0 {
			start = 0
		}
		end := start + rows
		if start > len(m.Lines) {
			start = len(m.Lines)
		}
		if end > len(m.Lines) {
			end = len(m.Lines)
		}
		blocks = append(blocks, renderLineRange(m.Lines[start:end], st, config.DensityGap(m.Sel.Density)))
	}
	if cols == 1 {
		return blocks[0]
	}
	styled := make([]string, 0, cols)
	for _, b := range blocks {
		styled = append(styled, lipgloss.NewStyle().Width(colW).MaxWidth(colW).Render(b))
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, styled...)
}

func renderLineRange(lines []client.DisplayLine, st theme.Styles, gap int) string {
	var b strings.Builder
	for i, line := range lines {
		if i > 0 {
			for range gap {
				b.WriteByte('\n')
			}
		}
		b.WriteString(renderDisplayLine(st, line))
		b.WriteByte('\n')
	}
	return strings.TrimRight(b.String(), "\n")
}

func renderDisplayLine(st theme.Styles, line client.DisplayLine) string {
	var b strings.Builder
	for _, p := range line.Parts {
		switch p.Kind {
		case client.KindChord:
			b.WriteString(st.Chord.Render(p.Text))
		default:
			b.WriteString(st.Body.Render(p.Text))
		}
	}
	return b.String()
}

func renderDiagrams(st theme.Styles, shapes []client.ChordShape) string {
	if len(shapes) == 0 {
		return ""
	}
	var b strings.Builder
	for i, sh := range shapes {
		if i > 0 {
			b.WriteByte('\n')
		}
		if sh.Name != "" {
			b.WriteString(st.Chord.Render(sh.Name))
			b.WriteByte('\n')
		}
		for _, line := range sh.Lines {
			b.WriteString(st.Body.Render(line))
			b.WriteByte('\n')
		}
	}
	return strings.TrimRight(b.String(), "\n")
}
