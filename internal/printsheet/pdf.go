package printsheet

import (
	"bytes"
	"fmt"
	"strings"
)

// Bytes writes a Sheet as a PDF 1.4 file. It uses the built-in Courier faces,
// so it needs no fonts and no outside library.
func Bytes(s Sheet) []byte {
	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n%\xE2\xE3\xCF\xD3\n")

	nPages := len(s.Pages)
	if nPages == 0 {
		nPages = 1
	}
	pageObj := make([]int, nPages)
	contentObj := make([]int, nPages)
	for i := 0; i < nPages; i++ {
		pageObj[i] = 6 + 2*i
		contentObj[i] = 7 + 2*i
	}

	offsets := map[int]int{}
	obj := func(num int, body string) {
		offsets[num] = buf.Len()
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", num, body)
	}

	kids := make([]string, nPages)
	for i, o := range pageObj {
		kids[i] = fmt.Sprintf("%d 0 R", o)
	}
	obj(1, "<< /Type /Catalog /Pages 2 0 R >>")
	obj(2, fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), nPages))
	obj(3, "<< /Type /Font /Subtype /Type1 /BaseFont /Courier /Encoding /WinAnsiEncoding >>")
	obj(4, "<< /Type /Font /Subtype /Type1 /BaseFont /Courier-Bold /Encoding /WinAnsiEncoding >>")
	obj(5, fmt.Sprintf("<< /Title %s /Producer (GEETARD) /Creator (GEETARD) >>", pdfString(s.Title)))

	for i := 0; i < nPages; i++ {
		stream := pageContent(s, i)
		obj(pageObj[i], fmt.Sprintf(
			"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %.2f %.2f] /Resources << /Font << /F1 3 0 R /F2 4 0 R >> >> /Contents %d 0 R >>",
			s.PageW, s.PageH, contentObj[i],
		))
		obj(contentObj[i], fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(stream), stream))
	}

	total := 6 + 2*nPages
	xref := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n", total)
	buf.WriteString("0000000000 65535 f \n")
	for n := 1; n < total; n++ {
		fmt.Fprintf(&buf, "%010d 00000 n \n", offsets[n])
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R /Info 5 0 R >>\nstartxref\n%d\n%%%%EOF\n", total, xref)
	return buf.Bytes()
}

func pageContent(s Sheet, page int) string {
	var b strings.Builder

	titleY := s.PageH - s.Margin - headerFont
	writeText(&b, "F2", headerFont, s.Margin, titleY, clipRunes(s.Title, maxChars(s, headerFont)))

	metaY := titleY - headerLead
	if s.Meta != "" {
		writeText(&b, "F1", headerFont, s.Margin, metaY, clipRunes(s.Meta, maxChars(s, headerFont)))
	}

	ruleY := metaY - 7
	fmt.Fprintf(&b, "0.7 w %.2f %.2f m %.2f %.2f l S\n", s.Margin, ruleY, s.PageW-s.Margin, ruleY)

	bodyTop := s.BodyTop()
	lead := s.Lead
	if lead <= 0 {
		lead = s.FontSize * leadRatio
	}
	if page < len(s.Pages) {
		for i, line := range s.Pages[page].Lines {
			baseline := bodyTop - s.FontSize - float64(i)*lead
			for _, sp := range line.Spans {
				x := s.Margin + float64(sp.Col)*s.FontSize*charFactor
				font := "F1"
				if sp.Bold {
					font = "F2"
				}
				writeText(&b, font, s.FontSize, x, baseline, sp.Text)
			}
		}
	}

	if len(s.Pages) > 1 {
		label := fmt.Sprintf("%d/%d", page+1, len(s.Pages))
		y := s.Margin * 0.45
		x := s.PageW - s.Margin - float64(len(label))*7*charFactor
		writeText(&b, "F1", 7, x, y, label)
	}
	return b.String()
}

func writeText(b *strings.Builder, font string, size, x, y float64, text string) {
	if text == "" {
		return
	}
	fmt.Fprintf(b, "BT /%s %.2f Tf 1 0 0 1 %.2f %.2f Tm %s Tj ET\n", font, size, x, y, pdfString(text))
}

func maxChars(s Sheet, size float64) int {
	n := int((s.PageW - 2*s.Margin) / (charFactor * size))
	if n < 1 {
		return 1
	}
	return n
}

func clipRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	if n < 2 {
		return string(r[:n])
	}
	return string(r[:n-1]) + "…"
}

// pdfString makes a PDF literal string. Characters outside WinAnsi fall back
// to a close glyph or a question mark.
func pdfString(s string) string {
	var b strings.Builder
	b.WriteByte('(')
	for _, r := range s {
		switch r {
		case '\\', '(', ')':
			b.WriteByte('\\')
			b.WriteRune(r)
		case '\n', '\r', '\t':
			b.WriteByte(' ')
		default:
			if r < 0x20 {
				continue
			}
			if r > 0xFF {
				r = foldRune(r)
			}
			b.WriteByte(byte(r))
		}
	}
	b.WriteByte(')')
	return b.String()
}

func foldRune(r rune) rune {
	switch r {
	case '‘', '’', '‚', '‛':
		return 0x92
	case '“', '”', '„', '‟':
		return 0x94
	case '–':
		return 0x96
	case '—':
		return 0x97
	case '…':
		return 0x85
	case '•':
		return 0x95
	case '★':
		return '*'
	}
	return '?'
}
