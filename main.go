package main

import (
	"bufio"
	"bytes"
	"compress/zlib"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ---- Data model -------------------------------------------------------------

type Span struct {
	Text string
	Bold bool
	Link string
}

type Item struct {
	Title   string
	Bullets [][]Span
}

type Section struct {
	Title      string
	Items      []Item
	Paragraphs [][]Span
}

type Resume struct {
	Name     string
	Header   [][]Span
	Sections []Section
}

// ---- Parser -----------------------------------------------------------------

func parseMarkdown(src string) Resume {
	var r Resume
	scanner := bufio.NewScanner(strings.NewReader(src))

	var curSection *Section
	var curItem *Item
	inHeader := true

	flushItem := func() {
		if curItem != nil && curSection != nil {
			curSection.Items = append(curSection.Items, *curItem)
			curItem = nil
		}
	}
	flushSection := func() {
		flushItem()
		if curSection != nil {
			r.Sections = append(r.Sections, *curSection)
			curSection = nil
		}
	}

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		switch {
		case strings.HasPrefix(line, "# "):
			r.Name = strings.TrimPrefix(line, "# ")
		case strings.HasPrefix(line, "## "):
			flushSection()
			inHeader = false
			curSection = &Section{Title: strings.TrimPrefix(line, "## ")}
		case strings.HasPrefix(line, "### "):
			flushItem()
			curItem = &Item{Title: strings.TrimPrefix(line, "### ")}
		case strings.HasPrefix(line, "- "):
			spans := parseInline(strings.TrimPrefix(line, "- "))
			if curItem != nil {
				curItem.Bullets = append(curItem.Bullets, spans)
			} else if curSection != nil {
				curSection.Paragraphs = append(curSection.Paragraphs, spans)
			}
		case line == "":
			// skip
		default:
			spans := parseInline(line)
			if inHeader {
				r.Header = append(r.Header, spans)
			} else if curItem != nil {
				curItem.Bullets = append(curItem.Bullets, spans)
			} else if curSection != nil {
				curSection.Paragraphs = append(curSection.Paragraphs, spans)
			}
		}
	}
	flushSection()
	return r
}

func parseInline(s string) []Span {
	s = strings.ReplaceAll(s, "\u2013", "-")
	s = strings.ReplaceAll(s, "\u2014", "--")

	var spans []Span
	for len(s) > 0 {
		if bi := strings.Index(s, "**"); bi != -1 {
			if bi > 0 {
				pre := s[:bi]
				// If preceding text ends with an opening paren or similar,
				// mark it so wrapSpans won't insert a space before the bold word.
				spans = append(spans, Span{Text: pre})
			}
			s = s[bi+2:]
			end := strings.Index(s, "**")
			if end == -1 {
				spans = append(spans, Span{Text: s, Bold: true})
				return spans
			}
			boldText := s[:end]
			s = s[end+2:]
			if len(s) > 0 && s[0] != ' ' && s[0] != ',' && s[0] != '.' && s[0] != ')' && s[0] != ':' && s[0] != ';' {
				boldText += " "
			}
			spans = append(spans, Span{Text: boldText, Bold: true})
			continue
		}
		if li := strings.Index(s, "["); li != -1 {
			if li > 0 {
				spans = append(spans, Span{Text: s[:li]})
			}
			s = s[li+1:]
			cb := strings.Index(s, "]")
			if cb != -1 && len(s) > cb+1 && s[cb+1] == '(' {
				linkText := s[:cb]
				s = s[cb+2:]
				cp := strings.Index(s, ")")
				if cp != -1 {
					spans = append(spans, Span{Text: linkText, Link: s[:cp]})
					s = s[cp+1:]
					continue
				}
			}
			spans = append(spans, Span{Text: "[" + s})
			return spans
		}
		spans = append(spans, Span{Text: s})
		return spans
	}
	return spans
}

func splitItemTitle(s string) (string, string) {
	if idx := strings.LastIndex(s, "|"); idx != -1 {
		return strings.TrimSpace(s[:idx]), strings.TrimSpace(s[idx+1:])
	}
	return strings.TrimSpace(s), ""
}

// ---- Font metrics (Helvetica WinAnsiEncoding) -------------------------------

var wNormal = [95]int{
	278, 278, 355, 556, 556, 889, 667, 191, 333, 333, 389, 584, 278, 333, 278, 278,
	556, 556, 556, 556, 556, 556, 556, 556, 556, 556, 278, 278, 584, 584, 584, 556,
	1015, 667, 667, 722, 722, 667, 611, 778, 722, 278, 500, 667, 556, 833, 722, 778,
	667, 778, 722, 667, 611, 722, 667, 944, 667, 667, 611,
	333, 278, 333, 584, 556, 278,
	556, 556, 500, 556, 556, 278, 556, 556, 222, 222, 500, 222, 833, 556, 556, 556,
	556, 333, 500, 278, 556, 500, 722, 500, 500, 500,
	334, 260, 334, 584,
}

var wBold = [95]int{
	278, 333, 474, 556, 556, 889, 722, 238, 333, 333, 389, 584, 278, 333, 278, 278,
	556, 556, 556, 556, 556, 556, 556, 556, 556, 556, 333, 333, 584, 584, 584, 611,
	975, 722, 722, 722, 722, 667, 611, 778, 722, 278, 556, 722, 611, 833, 722, 778,
	667, 778, 722, 667, 611, 722, 667, 944, 667, 667, 611,
	333, 278, 333, 584, 556, 278,
	556, 611, 556, 611, 556, 333, 611, 611, 278, 278, 556, 278, 889, 611, 611, 611,
	611, 389, 556, 333, 611, 556, 778, 556, 556, 500,
	334, 260, 334, 584,
}

func glyphW(ch rune, bold bool, size float64) float64 {
	if ch < 32 || ch > 126 {
		return size * 0.556
	}
	w := wNormal[ch-32]
	if bold {
		w = wBold[ch-32]
	}
	return float64(w) * size / 1000.0
}

func strW(s string, bold bool, size float64) float64 {
	var w float64
	for _, ch := range s {
		w += glyphW(ch, bold, size)
	}
	return w
}

// ---- Word wrap --------------------------------------------------------------

func wrapSpans(spans []Span, maxW, size float64) [][]Span {
	type tok struct {
		text string
		bold bool
		link string
	}
	var tokens []tok
	for _, sp := range spans {
		for _, w := range strings.Fields(sp.Text) {
			// If this word starts with punctuation (e.g. "," or "."),
			// remove the trailing space from the previous token so it
			// doesn't render as "Go ," instead of "Go,".
			if len(tokens) > 0 && len(w) > 0 {
				prev := tokens[len(tokens)-1].text
				first := rune(w[0])
				// Strip trailing space when this word starts with closing punctuation
				if first == ',' || first == '.' || first == ':' || first == ';' || first == ')' {
					tokens[len(tokens)-1].text = strings.TrimSuffix(prev, " ")
				}
				// Strip trailing space when previous token ended with opening paren
				bare := strings.TrimSuffix(prev, " ")
				if len(bare) > 0 && bare[len(bare)-1] == '(' {
					tokens[len(tokens)-1].text = bare
				}
			}
			tokens = append(tokens, tok{w + " ", sp.Bold, sp.Link})
		}
	}

	var lines [][]Span
	var cur []Span
	var curW float64

	for _, t := range tokens {
		tw := strW(t.text, t.bold, size)
		if curW+tw > maxW && len(cur) > 0 {
			lines = append(lines, cur)
			cur = nil
			curW = 0
		}
		cur = append(cur, Span{Text: t.text, Bold: t.bold, Link: t.link})
		curW += tw
	}
	if len(cur) > 0 {
		lines = append(lines, cur)
	}
	return lines
}

// ---- PDF builder ------------------------------------------------------------

const (
	pgW = 612.0
	pgH = 792.0
	ml  = 54.0  // margin left
	mr  = 558.0 // margin right
	mt  = 50.0  // margin top
	mb  = 50.0  // margin bottom
	tw  = mr - ml

	szName = 20.0
	szSub  = 9.5
	szSec  = 9.5
	szJob  = 10.0
	szBody = 9.5

	lhBody = 13.5
	lhJob  = 14.5

	bIndent = 10.0
	bGap    = 8.0
	bullet  = "\x95" // WinAnsi bullet
)

type link struct {
	page    int
	x, y   float64
	w, h   float64
	url    string
}

type pgBuf struct {
	num   int
	buf   bytes.Buffer
	links []link
}

type doc struct {
	pages []*pgBuf
	cur   *pgBuf
	y     float64
}

func newDoc() *doc {
	d := &doc{}
	d.newPage()
	return d
}

func (d *doc) newPage() {
	pg := &pgBuf{num: len(d.pages) + 1}
	d.pages = append(d.pages, pg)
	d.cur = pg
	d.y = mt
}

func (d *doc) breakIfNeeded(h float64) {
	if d.y+h > pgH-mb {
		d.newPage()
	}
}

func (d *doc) pdfY(y float64) float64 { return pgH - y }

func (d *doc) hline(x1, y, x2, lw float64) {
	fmt.Fprintf(&d.cur.buf, "%.2f w %.2f %.2f m %.2f %.2f l S\n",
		lw, x1, d.pdfY(y), x2, d.pdfY(y))
}

// drawSpans renders mixed-style text in one BT block.
// Using a single BT/ET with inline Tf switches ensures pdftotext
// can extract text with correct word spacing.
func (d *doc) drawSpans(spans []Span, x, baselineY, size float64) float64 {
	b := &d.cur.buf
	fmt.Fprintf(b, "BT\n/F1 %.1f Tf\n%.2f %.2f Td\n", size, x, d.pdfY(baselineY))
	bold := false
	cx := x
	for _, sp := range spans {
		if sp.Text == "" {
			continue
		}
		if sp.Bold != bold {
			bold = sp.Bold
			f := "/F1"
			if bold {
				f = "/F2"
			}
			fmt.Fprintf(b, "%s %.1f Tf\n", f, size)
		}
		w := strW(sp.Text, sp.Bold, size)
		fmt.Fprintf(b, "(%s) Tj\n", escape(sp.Text))
		if sp.Link != "" {
			d.cur.links = append(d.cur.links, link{
				page: d.cur.num,
				x: cx, y: baselineY - size - 1,
				w: w, h: size + 3,
				url: sp.Link,
			})
		}
		cx += w
	}
	b.WriteString("ET\n")
	return cx
}

func (d *doc) text(s string, bold bool, x, baseline, size float64) {
	f := "/F1"
	if bold {
		f = "/F2"
	}
	fmt.Fprintf(&d.cur.buf, "BT\n%s %.1f Tf\n%.2f %.2f Td\n(%s) Tj\nET\n",
		f, size, x, d.pdfY(baseline), escape(s))
}

func (d *doc) textR(s string, bold bool, baseline, size float64) {
	d.text(s, bold, mr-strW(s, bold, size), baseline, size)
}

// escape makes a string safe to embed in a PDF literal string (...).
// It handles WinAnsiEncoding (Latin-1 superset): ASCII passes through,
// non-ASCII Latin-1 passes as raw bytes, above U+00FF becomes '-'.
// The bullet constant (0x95) is handled specially since it's not valid UTF-8.
func escape(s string) string {
	// Normalise unicode punctuation to ASCII or WinAnsi equivalents
	s = strings.ReplaceAll(s, "\u2013", "-")
	s = strings.ReplaceAll(s, "\u2014", "--")
	// PDF literal string escapes (must come before byte iteration)
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "(", "\\(")
	s = strings.ReplaceAll(s, ")", "\\)")

	var buf []byte
	for i := 0; i < len(s); {
		b := s[i]
		if b < 0x80 {
			buf = append(buf, b)
			i++
		} else if b == 0xE2 && i+2 < len(s) && s[i+1] == 0x80 {
			// UTF-8 U+2022 BULLET = E2 80 A2 -> WinAnsi 0x95
			if s[i+2] == 0xA2 {
				buf = append(buf, 0x95)
				i += 3
				continue
			}
			buf = append(buf, '-')
			i += 3
		} else if b >= 0x80 && b < 0xC0 {
			// Continuation byte or raw Latin-1 — pass through
			buf = append(buf, b)
			i++
		} else if b >= 0xC0 && b < 0xE0 && i+1 < len(s) {
			// 2-byte UTF-8 sequence -> Latin-1 if in range
			r := rune(b&0x1F)<<6 | rune(s[i+1]&0x3F)
			if r < 256 {
				buf = append(buf, byte(r))
			} else {
				buf = append(buf, '-')
			}
			i += 2
		} else {
			buf = append(buf, '-')
			i++
		}
	}
	return string(buf)
}

// ---- Resume layout ----------------------------------------------------------

func (d *doc) render(r Resume) {
	// Name (centered, large)
	d.y += 6
	nw := strW(r.Name, true, szName)
	d.text(r.Name, true, ml+(tw-nw)/2, d.y+szName, szName)
	d.y += szName + 5

	// Contact lines (centered)
	for _, spans := range r.Header {
		var lw float64
		for _, sp := range spans {
			lw += strW(sp.Text, sp.Bold, szSub)
		}
		d.drawSpans(spans, ml+(tw-lw)/2, d.y+szSub, szSub)
		d.y += lhBody
	}
	d.y += 3
	d.hline(ml, d.y, mr, 0.6)
	d.y += 8

	for _, sec := range r.Sections {
		d.breakIfNeeded(szSec + lhBody + 10)

		// Section heading: all-caps bold + thin rule
		d.text(strings.ToUpper(sec.Title), true, ml, d.y+szSec, szSec)
		d.y += szSec + 3
		d.hline(ml, d.y, mr, 0.35)
		d.y += 6

		// Free paragraphs (Summary, Languages, etc.)
		for _, para := range sec.Paragraphs {
			for _, line := range wrapSpans(para, tw, szBody) {
				d.breakIfNeeded(lhBody)
				d.drawSpans(line, ml, d.y+szBody, szBody)
				d.y += lhBody
			}
			d.y += 1
		}

		// Items: job/education entries
		for i, item := range sec.Items {
			d.breakIfNeeded(lhJob + lhBody)
			if i > 0 {
				d.y += 2
			}
			title, date := splitItemTitle(item.Title)
			d.text(title, true, ml, d.y+szJob, szJob)
			if date != "" {
				d.textR(date, false, d.y+szJob, szBody)
			}
			d.y += lhJob

			for _, bul := range item.Bullets {
				for li, line := range wrapSpans(bul, tw-bIndent-bGap, szBody) {
					d.breakIfNeeded(lhBody)
					if li == 0 {
						d.text(bullet, false, ml+bIndent, d.y+szBody, szBody)
					}
					d.drawSpans(line, ml+bIndent+bGap, d.y+szBody, szBody)
					d.y += lhBody
				}
			}
		}
		d.y += 8
	}
}

// ---- PDF file serialization -------------------------------------------------

func (d *doc) save(path string) error {
	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")

	off := map[int]int{}
	next := 1

	alloc := func() int { id := next; next++; return id }

	catID := alloc()
	pgsID := alloc()
	f1ID := alloc()
	f2ID := alloc()

	pgIDs := make([]int, len(d.pages))
	stIDs := make([]int, len(d.pages))
	for i := range d.pages {
		pgIDs[i] = alloc()
		stIDs[i] = alloc()
	}

	type ann struct {
		annID int
		actID int
		lnk   link
	}
	var anns []ann
	pgAnns := make([][]int, len(d.pages))
	for _, pg := range d.pages {
		for _, lk := range pg.links {
			a := ann{annID: alloc(), actID: alloc(), lnk: lk}
			anns = append(anns, a)
			pgAnns[pg.num-1] = append(pgAnns[pg.num-1], a.annID)
		}
	}

	wo := func(id int, s string) {
		off[id] = buf.Len()
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", id, s)
	}
	ws := func(id int, data []byte) {
		var z bytes.Buffer
		zw := zlib.NewWriter(&z)
		zw.Write(data)
		zw.Close()
		off[id] = buf.Len()
		fmt.Fprintf(&buf, "%d 0 obj\n<</Length %d /Filter /FlateDecode>>\nstream\n",
			id, z.Len())
		buf.Write(z.Bytes())
		buf.WriteString("\nendstream\nendobj\n")
	}

	wo(catID, fmt.Sprintf("<</Type /Catalog /Pages %d 0 R>>", pgsID))

	var kids strings.Builder
	kids.WriteByte('[')
	for i, id := range pgIDs {
		if i > 0 {
			kids.WriteByte(' ')
		}
		fmt.Fprintf(&kids, "%d 0 R", id)
	}
	kids.WriteByte(']')
	wo(pgsID, fmt.Sprintf("<</Type /Pages /Kids %s /Count %d>>", kids.String(), len(d.pages)))

	wo(f1ID, "<</Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding>>")
	wo(f2ID, "<</Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding>>")

	for i, pg := range d.pages {
		ws(stIDs[i], pg.buf.Bytes())

		annotStr := ""
		if len(pgAnns[i]) > 0 {
			var ab strings.Builder
			ab.WriteByte('[')
			for j, id := range pgAnns[i] {
				if j > 0 {
					ab.WriteByte(' ')
				}
				fmt.Fprintf(&ab, "%d 0 R", id)
			}
			ab.WriteByte(']')
			annotStr = " /Annots " + ab.String()
		}

		wo(pgIDs[i], fmt.Sprintf(
			"<</Type /Page /Parent %d 0 R /MediaBox [0 0 %.0f %.0f]"+
				" /Contents %d 0 R"+
				" /Resources <</Font <</F1 %d 0 R /F2 %d 0 R>>>>%s>>",
			pgsID, pgW, pgH, stIDs[i], f1ID, f2ID, annotStr,
		))
	}

	for _, a := range anns {
		lk := a.lnk
		y1 := pgH - lk.y - lk.h
		y2 := pgH - lk.y
		wo(a.actID, fmt.Sprintf("<</Type /Action /S /URI /URI (%s)>>", escape(lk.url)))
		wo(a.annID, fmt.Sprintf(
			"<</Type /Annot /Subtype /Link /Rect [%.2f %.2f %.2f %.2f] /Border [0 0 0] /A %d 0 R>>",
			lk.x, y1, lk.x+lk.w, y2, a.actID,
		))
	}

	totalObjs := next - 1
	xref := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n", totalObjs+1)
	buf.WriteString("0000000000 65535 f \n")
	for id := 1; id <= totalObjs; id++ {
		fmt.Fprintf(&buf, "%010d 00000 n \n", off[id])
	}
	fmt.Fprintf(&buf, "trailer\n<</Size %d /Root %d 0 R>>\n", totalObjs+1, catID)
	fmt.Fprintf(&buf, "startxref\n%d\n%%%%EOF\n", xref)

	return os.WriteFile(path, buf.Bytes(), 0644)
}

// ---- Main -------------------------------------------------------------------

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: resumebuilder <input.md> [output.pdf]")
		os.Exit(1)
	}
	mdPath := os.Args[1]
	outPath := strings.TrimSuffix(mdPath, filepath.Ext(mdPath)) + ".pdf"
	if len(os.Args) >= 3 {
		outPath = os.Args[2]
	}

	data, err := os.ReadFile(mdPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	resume := parseMarkdown(string(data))

	fmt.Printf("Name:    %s\n", resume.Name)
	fmt.Printf("Header:  %d line(s)\n", len(resume.Header))
	for i, sec := range resume.Sections {
		fmt.Printf("Section %d: [%s]  items=%d  paras=%d\n",
			i+1, sec.Title, len(sec.Items), len(sec.Paragraphs))
		for _, item := range sec.Items {
			title, date := splitItemTitle(item.Title)
			fmt.Printf("  - %q | %q  (%d bullets)\n", title, date, len(item.Bullets))
		}
	}

	d := newDoc()
	d.render(resume)

	if err := d.save(outPath); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("OK  %s  (%d page)\n", outPath, len(d.pages))
}
