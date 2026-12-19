package printsheet

import (
	"strconv"
	"strings"
	"testing"
)

func TestBytes_hasPagesAndXref(t *testing.T) {
	s := Build(sampleTab("[ch]G[/ch]\nhello"))
	b := Bytes(s)
	text := string(b)
	if !strings.HasPrefix(text, "%PDF-1.4") {
		t.Fatalf("header %q", text[:8])
	}
	if !strings.HasSuffix(text, "%%EOF\n") {
		t.Fatalf("tail %q", text[len(text)-12:])
	}
	if strings.Count(text, "/Type /Page ") != 1 {
		t.Fatalf("page objects %d", strings.Count(text, "/Type /Page "))
	}
	if !strings.Contains(text, "/BaseFont /Courier") || !strings.Contains(text, "/BaseFont /Courier-Bold") {
		t.Fatal("missing fonts")
	}
	i := strings.Index(text, "startxref\n")
	if i < 0 {
		t.Fatal("no startxref")
	}
	rest := text[i+len("startxref\n"):]
	nl := strings.Index(rest, "\n")
	off, err := strconv.Atoi(rest[:nl])
	if err != nil {
		t.Fatal(err)
	}
	if off <= 0 || off >= len(text) || !strings.HasPrefix(text[off:], "xref") {
		t.Fatalf("bad xref offset %d", off)
	}
}

func TestBytes_onePageObjPerPage(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 150; i++ {
		b.WriteString("a lyric line\n")
	}
	s := Build(sampleTab(b.String()))
	if len(s.Pages) < 2 {
		t.Fatalf("pages %d", len(s.Pages))
	}
	pdf := string(Bytes(s))
	if got := strings.Count(pdf, "/Type /Page "); got != len(s.Pages) {
		t.Fatalf("page objects %d, pages %d", got, len(s.Pages))
	}
	if !strings.Contains(pdf, "/Count "+strconv.Itoa(len(s.Pages))) {
		t.Fatal("page count missing")
	}
}

func TestPDFString_escapes(t *testing.T) {
	got := pdfString("AC/DC (Live) \\ 100%")
	want := "(AC/DC \\(Live\\) \\\\ 100%)"
	if got != want {
		t.Fatalf("%q", got)
	}
}

func TestPDFString_foldsUnicode(t *testing.T) {
	if got := pdfString("é — “x”"); got != "(\xe9 \x97 \x94x\x94)" {
		t.Fatalf("%q", got)
	}
}

func TestBuild_titleHasArtistAndSong(t *testing.T) {
	s := Build(sampleTab("x"))
	if s.Title != "Willie Nelson — Always On My Mind" {
		t.Fatalf("%q", s.Title)
	}
	if !strings.Contains(s.Meta, "capo 1") || !strings.Contains(s.Meta, "v3") {
		t.Fatalf("%q", s.Meta)
	}
}
