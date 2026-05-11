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

func main() {}
