# 📄 Resume Builder
![Go](https://img.shields.io/badge/Go-1.22-blue?logo=go&logoColor=white)
![Claude](https://img.shields.io/badge/Claude_Code-555?logo=claude)
![Interface](https://img.shields.io/badge/Interface-CLI-lightgrey)
![Type](https://img.shields.io/badge/Type-PDF%20Generator-purple)
![Dependencies](https://img.shields.io/badge/Dependencies-None-success)
![Output](https://img.shields.io/badge/Output-ATS%20Friendly-yellow)
![Status](https://img.shields.io/badge/Status-Complete-success)

A CLI tool that converts a Markdown file into a clean, ATS-friendly PDF resume — built in Go with zero external dependencies.

Write your resume once in a simple `.md` file, then generate a polished PDF in one command. Swap keywords and tailor it to each role by editing plain text.

## What it does

When you run the tool, it:

1. Reads a Markdown file following a simple convention
2. Parses sections, job entries, bullet points, bold text, and links
3. Computes font metrics and word-wraps all text to fit the page
4. Generates a valid PDF 1.4 file with real searchable text
5. Embeds clickable hyperlink annotations for any `[text](url)` links
6. Writes the PDF next to the input file (or to a custom output path)

## How it works (high level)

```
Parse .md file
      ↓
Build Resume struct (sections → items → bullets → spans)
      ↓
Layout: word-wrap, measure text, track Y position
      ↓
Emit PDF content streams (Helvetica, WinAnsiEncoding)
      ↓
Assemble PDF objects + xref table + link annotations
      ↓
Write .pdf file
```

## Markdown format

```markdown
# Full Name
email@example.com | [LinkedIn](https://linkedin.com/in/you) | City, Country

## Experience
### Job Title @ Company | Jan 2022 - Present
- Did something impactful with **measurable result**
- Built X using **Go** and **Kubernetes**

## Education
### Degree @ University | 2018 - 2022
- Relevant detail

## Languages
- **Go** - Expert
- **Python** - Advanced
```

| Syntax | Meaning |
|---|---|
| `#` | Your name (centered, large) |
| `##` | Section heading (all-caps with rule) |
| `### Title @ Company \| Date` | Job or education entry |
| `-` | Bullet point |
| `**text**` | Bold keyword |
| `[text](url)` | Clickable link |

## Features

- **ATS-safe** — real searchable text, no images, no tables, built-in fonts
- **Zero dependencies** — pure Go stdlib, single binary
- **Clickable links** — `[LinkedIn](url)` renders as a PDF hyperlink annotation
- **Bold keywords** — `**text**` highlights skills inline with correct spacing
- **Auto word-wrap** — paragraphs and bullets reflow to fit margins
- **Multi-page** — automatic page breaks when content overflows
- **Right-aligned dates** — computed from font metrics, never overlaps the title

## Requirements

- Go 1.21 or later

## Setup

Clone the repository

```shell
git clone https://github.com/you/resumebuilder.git
cd resumebuilder
```

Build the binary

```shell
go build -o resumebuilder .
```

## Usage

```shell
./resumebuilder resume.md              # outputs resume.pdf
./resumebuilder resume.md custom.pdf   # custom output path
```

On Windows:

```shell
.\resumebuilder.exe resume.md
```

## Project structure

```graphql
.
├── main.go       # Everything: parser, layout engine, PDF writer
├── go.mod        # Module definition (no external deps)
└── resume.md     # Sample resume
```

## Tweaking the layout

All layout constants are at the top of the PDF builder section in `main.go`:

```go
ml  = 54.0   // left margin (points)
mr  = 558.0  // right margin (points)
mt  = 50.0   // top margin
mb  = 50.0   // bottom margin

szName = 20.0  // name font size
szSec  = 9.5   // section heading size
szJob  = 10.0  // job title size
szBody = 9.5   // body / bullet size

lhBody = 13.5  // body line height
lhJob  = 14.5  // job title line height
```

1 point = 1/72 inch. The page is US Letter (612 × 792 pts).

## Notes

- Output uses Helvetica (built-in PDF font) — no font files needed
- Unicode dashes (`–`, `—`) are normalized to `-` for Latin-1 compatibility
- Designed to be simple enough to read and modify in one sitting
