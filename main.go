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

func main() {}
