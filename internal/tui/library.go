package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"geetard/internal/client"
	"geetard/internal/library"
)

func (m Model) openLibrary() (tea.Model, tea.Cmd) {
	list, err := library.List(m.LibraryDir)
	m.Saved = list
	m.LibCursor = 0
	m.Prev = m.State
	m.State = StateLibrary
	m.Status = ""
	if err != nil {
		m.Status = err.Error()
	}
	return m, nil
}

func (m Model) updateLibraryKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "j", "down":
		if n := len(m.Saved); n > 0 && m.LibCursor < n-1 {
			m.LibCursor++
		}
	case "k", "up":
		if m.LibCursor > 0 {
			m.LibCursor--
		}
	case "enter", "space":
		if i := m.LibCursor; i >= 0 && i < len(m.Saved) {
			tab := m.Saved[i].Tab()
			m.Tab = tab
			m.Lines = client.Render(tab.Raw)
			m.Scroll = 0
			m.AutoOn = m.Sel.Autoscroll == "on"
			m.State = StateReader
			m.Status = ""
			if m.AutoOn {
				return m, autoCmd(m.AutoMs)
			}
			return m, nil
		}
	}
	return m, nil
}

func libraryView(m Model) string {
	st := m.styles()
	box := m.bodyBox(st)

	var b strings.Builder
	if len(m.Saved) == 0 {
		b.WriteString(st.Body.Render("No saved tabs yet. Open a song from search; it is kept here."))
	} else {
		head := fmt.Sprintf("  %-22s %-32s %-8s", "ARTIST", "SONG", "TYPE")
		b.WriteString(st.Meta.Render(head))
		b.WriteString("\n")
		b.WriteString(st.Rule.Render(strings.Repeat("─", len([]rune(head)))))
		b.WriteString("\n")

		rows := searchVisible(m)
		start := 0
		if m.LibCursor >= rows {
			start = m.LibCursor - rows + 1
		}
		end := start + rows
		if end > len(m.Saved) {
			end = len(m.Saved)
		}
		for i := start; i < end; i++ {
			r := m.Saved[i]
			line := fmt.Sprintf("%-22s %-32s %-8s", r.Artist, r.Song, r.Type)
			if i == m.LibCursor {
				b.WriteString(st.Selected.Render("▸ " + line))
			} else {
				b.WriteString(st.Body.Render("  " + line))
			}
			b.WriteByte('\n')
		}
	}

	meta := ""
	if n := len(m.Saved); n > 0 {
		meta = fmt.Sprintf("%d saved", n)
	}
	return m.chrome("library", "", meta, box.Render(strings.TrimRight(b.String(), "\n")),
		"enter open · j/k move · q back")
}
