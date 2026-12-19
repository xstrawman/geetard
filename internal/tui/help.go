package tui

const helpBody = `terminal GEETARD talks to tabs.utilibre.org (and fallback freetar instances).
It never requests ultimate-guitar.com.

/ search     enter open     n/p page
l library    j/k scroll     space page
a autoscroll [ ] speed      p print
s settings   t theme        ? help
q back/quit

Print writes a PDF for one-man-band use: Letter page,
big Courier type, 0.5 in margins, chords and lyrics on
one sheet when the song fits.

Wide chord sheets use 2–3 columns. Every opened tab is saved.`

func helpView(m Model) string {
	st := m.styles()
	box := m.bodyBox(st)
	body := box.Render(st.Body.Render(helpBody))
	return m.chrome("help", "keys · catalog · print", "v"+appVersion, body, "esc back · q quit")
}
