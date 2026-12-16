package banking

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"image/png"
	"io"
	"math"
	"os/exec"
	"sort"
	"strconv"
	"strings"
)

// All PDF helpers are bounded. Only cropped question material is returned;
// the original PDF and full-page images are never exposed to examinees.
func boundedCommand(ctx context.Context, limit int64, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	r, e := cmd.StdoutPipe()
	if e != nil {
		return nil, e
	}
	if e = cmd.Start(); e != nil {
		return nil, e
	}
	b, e := io.ReadAll(io.LimitReader(r, limit+1))
	if int64(len(b)) > limit || e != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return nil, fmt.Errorf("%s output exceeded limit or failed", name)
	}
	if e = cmd.Wait(); e != nil {
		return nil, e
	}
	return b, nil
}

type pdfWord struct {
	Text string  `xml:",chardata"`
	XMin float64 `xml:"xMin,attr"`
	XMax float64 `xml:"xMax,attr"`
	YMin float64 `xml:"yMin,attr"`
	YMax float64 `xml:"yMax,attr"`
}
type pdfLine struct {
	Words []pdfWord `xml:"word"`
	XMin  float64   `xml:"xMin,attr"`
	XMax  float64   `xml:"xMax,attr"`
	YMin  float64   `xml:"yMin,attr"`
	YMax  float64   `xml:"yMax,attr"`
}
type pdfPage struct {
	Width  float64   `xml:"width,attr"`
	Height float64   `xml:"height,attr"`
	Lines  []pdfLine `xml:"-"`
}

func lineString(l pdfLine) string {
	ss := []string{}
	for _, w := range l.Words {
		ss = append(ss, w.Text)
	}
	return strings.Join(ss, " ")
}
func readPDFLayout(raw []byte) ([]pdfPage, error) {
	d := xml.NewDecoder(bytes.NewReader(raw))
	pages := []pdfPage{}
	var page *pdfPage
	for {
		tok, e := d.Token()
		if e == io.EOF {
			break
		}
		if e != nil {
			return nil, e
		}
		if x, ok := tok.(xml.StartElement); ok {
			switch x.Name.Local {
			case "page":
				p := pdfPage{}
				for _, a := range x.Attr {
					if a.Name.Local == "width" {
						p.Width, _ = strconv.ParseFloat(a.Value, 64)
					}
					if a.Name.Local == "height" {
						p.Height, _ = strconv.ParseFloat(a.Value, 64)
					}
				}
				pages = append(pages, p)
				page = &pages[len(pages)-1]
			case "line":
				if page != nil {
					var l pdfLine
					if e := d.DecodeElement(&l, &x); e != nil {
						return nil, e
					}
					page.Lines = append(page.Lines, l)
				}
			}
		}
	}
	for i := range pages {
		sort.SliceStable(pages[i].Lines, func(a, b int) bool {
			l, r := pages[i].Lines[a], pages[i].Lines[b]
			if math.Abs(l.YMin-r.YMin) < 1 {
				return l.XMin < r.XMin
			}
			return l.YMin < r.YMin
		})
	}
	return pages, nil
}
func superscript(s string) string {
	m := map[rune]rune{'0': '⁰', '1': '¹', '2': '²', '3': '³', '4': '⁴', '5': '⁵', '6': '⁶', '7': '⁷', '8': '⁸', '9': '⁹', '-': '⁻', '+': '⁺'}
	var out strings.Builder
	for _, r := range s {
		v, ok := m[r]
		if !ok {
			return s
		}
		out.WriteRune(v)
	}
	return out.String()
}
func subscript(s string) string {
	m := map[rune]rune{'0': '₀', '1': '₁', '2': '₂', '3': '₃', '4': '₄', '5': '₅', '6': '₆', '7': '₇', '8': '₈', '9': '₉'}
	var out strings.Builder
	for _, r := range s {
		v, ok := m[r]
		if !ok {
			return s
		}
		out.WriteRune(v)
	}
	return out.String()
}

// Preserve superscripts/subscripts when the glyph boxes clearly establish them.
func mathLine(l pdfLine) (string, bool) {
	if len(l.Words) < 2 {
		return lineString(l), false
	}
	maxH := 0.
	baseBottom := 0.
	for _, w := range l.Words {
		h := w.YMax - w.YMin
		if h > maxH {
			maxH = h
			baseBottom = w.YMax
		}
	}
	var out strings.Builder
	changed := false
	var prev pdfWord
	for i, w := range l.Words {
		v := w.Text
		if w.YMax-w.YMin < maxH*.85 {
			if w.YMax < baseBottom-maxH*.16 {
				v = superscript(v)
			} else if w.YMin > baseBottom-maxH*.55 {
				v = subscript(v)
			}
		}
		if v != w.Text {
			changed = true
		}
		if i > 0 && w.XMin-prev.XMax > maxH*.12 {
			out.WriteByte(' ')
		}
		out.WriteString(v)
		prev = w
	}
	return out.String(), changed
}
func questionNumber(s string) int {
	m := numberLine.FindStringSubmatch(s)
	if m == nil {
		return 0
	}
	n, _ := strconv.Atoi(m[1])
	return n
}
func safeCrop(ctx context.Context, path string, page int, p pdfPage, top, bottom float64) (string, error) {
	if p.Width < 100 || p.Width > 1600 || p.Height < 100 || p.Height > 2400 || top < 0 || bottom > p.Height || bottom-top < 8 || bottom-top > 600 {
		return "", fmt.Errorf("unsupported crop bounds")
	}
	// Do not include any recognized answer, solution or question marker in a passage crop.
	// Callers establish exact boundaries before invoking this helper.
	scale := 120.0 / 72.
	x := int(math.Max(0, 16*scale))
	y := int(math.Floor(top * scale))
	w := int(math.Floor((p.Width - 32) * scale))
	h := int(math.Floor(bottom*scale)) - y
	if w < 1 || h < 1 {
		return "", fmt.Errorf("invalid crop")
	}
	n := strconv.Itoa(page)
	b, e := boundedCommand(ctx, 350<<10, "pdftoppm", "-f", n, "-l", n, "-r", "120", "-x", strconv.Itoa(x), "-y", strconv.Itoa(y), "-W", strconv.Itoa(w), "-H", strconv.Itoa(h), "-png", "-singlefile", path)
	if e != nil {
		return "", e
	}
	cfg, e := png.DecodeConfig(bytes.NewReader(b))
	if e != nil || cfg.Width > 2600 || cfg.Height > 1800 {
		return "", fmt.Errorf("invalid rendered crop")
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(b), nil
}

// PDFVisuals retains source diagrams and superscript rendering using bounded local Poppler.
// Only well-defined direction blocks ending before the first question are cropped.
// Unrecognized or ambiguous diagrams are reported instead of silently declaring readiness.
func PDFVisuals(ctx context.Context, path string, qs []Question) (map[string][]string, []string, error) {
	raw, e := boundedCommand(ctx, 12<<20, "pdftotext", "-f", "1", "-l", "100", "-bbox-layout", path, "-")
	if e != nil {
		return nil, nil, e
	}
	pages, e := readPDFLayout(raw)
	if e != nil {
		return nil, nil, e
	}
	if len(pages) == 0 {
		return nil, nil, fmt.Errorf("no PDF pages")
	}
	images := map[string][]string{}
	warnings := []string{}
	budget := 0
	// Only use positional mappings when the numbered PDF questions are a unique 1..N sequence.
	seq := []int{}
	for _, p := range pages {
		for _, l := range p.Lines {
			if n := questionNumber(lineString(l)); n != 0 {
				seq = append(seq, n)
			}
		}
	}
	safeSequence := len(seq) == len(qs)
	if safeSequence {
		for i, n := range seq {
			if n != i+1 {
				safeSequence = false
				break
			}
		}
	}
	if !safeSequence {
		return images, []string{"PDF numbering is ambiguous; check question-to-visual mapping manually."}, nil
	}
	visualNeeded := map[int]bool{}
	for i, q := range qs {
		if strings.Contains(strings.ToLower(q.Text), "bar graph") || strings.Contains(strings.ToLower(q.Text), "following graph") || strings.Contains(strings.ToLower(q.Text), "following diagram") || strings.Contains(strings.ToLower(q.Text), "pie chart") {
			visualNeeded[i+1] = true
		}
	}
	for pi, p := range pages {
		for i, l := range p.Lines {
			s := lineString(l)
			if m := directionLine.FindStringSubmatch(s); m != nil {
				start, _ := strconv.Atoi(m[1])
				end, _ := strconv.Atoi(m[2])
				if start < 1 || end > len(qs) || end < start || end-start > 30 {
					continue
				}
				j := i + 1
				var contextText strings.Builder
				contextText.WriteString(s)
				safe := true
				for ; j < len(p.Lines); j++ {
					t := lineString(p.Lines[j])
					if n := questionNumber(t); n != 0 {
						if n != start {
							safe = false
						}
						break
					}
					if answerLine.MatchString(t) || strings.HasPrefix(strings.ToLower(t), "solution") || directionLine.MatchString(t) {
						safe = false
						break
					}
					contextText.WriteString(" " + t)
				}
				if !safe || j == len(p.Lines) {
					continue
				}
				lower := strings.ToLower(contextText.String())
				if !strings.Contains(lower, "graph") && !strings.Contains(lower, "chart") && !strings.Contains(lower, "table") && !strings.Contains(lower, "diagram") && !strings.Contains(lower, "figure") {
					continue
				}
				if p.Lines[j].YMin-l.YMin < 30 {
					continue
				}
				img, err := safeCrop(ctx, path, pi+1, p, math.Max(0, l.YMin-4), p.Lines[j].YMin-5)
				if err != nil {
					warnings = append(warnings, fmt.Sprintf("Q%d–Q%d: visual could not be preserved", start, end))
					continue
				}
				if budget+len(img)*(end-start+1) > 3<<20 {
					warnings = append(warnings, "Visual size limit reached; split the paper")
					continue
				}
				for n := start; n <= end; n++ {
					images[qs[n-1].ID] = append(images[qs[n-1].ID], img)
					delete(visualNeeded, n)
					budget += len(img)
				}
				continue
			}
			n := questionNumber(s)
			if n < 1 || n > len(qs) {
				continue
			}
			formatted, changed := mathLine(l)
			if !changed {
				continue
			}
			m := numberLine.FindStringSubmatch(formatted)
			if m == nil {
				continue
			}
			orig := numberLine.FindStringSubmatch(s)
			if orig == nil {
				continue
			}
			q := &qs[n-1] // A raised digit in a question line has a smaller bounding box than its neighbors.
			// Only replace a simple single-line stem. Preserve the shared directions prefix.
			old := q.Text
			parts := strings.Split(old, "\n\n")
			stem := parts[len(parts)-1]
			if strings.Contains(stem, "\n") {
				warnings = append(warnings, fmt.Sprintf("Q%d: inspect mathematical formatting", n))
				continue
			}
			parts[len(parts)-1] = m[2]
			q.Text = strings.Join(parts, "\n\n")
		}
	}
	for n := range visualNeeded {
		warnings = append(warnings, fmt.Sprintf("Q%d: referenced graphic not safely extracted", n))
	}
	sort.Strings(warnings)
	return images, warnings, nil
}

// ValidateImagePayload accepts bounded local PNG crops only (never remote URLs or SVG).
func ValidateImagePayload(p Paper) error {
	ids := map[string]bool{}
	for _, q := range p.Questions {
		ids[q.ID] = true
	}
	total := 0
	for id, imgs := range p.Images {
		if !ids[id] || len(imgs) > 3 {
			return fmt.Errorf("invalid question visual reference")
		}
		for _, s := range imgs {
			total += len(s)
			if total > 3<<20 || len(s) > 500<<10 || !strings.HasPrefix(s, "data:image/png;base64,") {
				return fmt.Errorf("invalid visual or total image size exceeds limit")
			}
			raw, e := base64.StdEncoding.DecodeString(strings.TrimPrefix(s, "data:image/png;base64,"))
			if e != nil {
				return e
			}
			cfg, e := png.DecodeConfig(bytes.NewReader(raw))
			if e != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 2600 || cfg.Height > 1800 {
				return fmt.Errorf("invalid PNG dimensions")
			}
		}
	}
	return nil
}

// Reject over-length documents rather than silently truncating the exam.
func PDFPageCount(ctx context.Context, path string) (int, error) {
	raw, e := boundedCommand(ctx, 64<<10, "pdfinfo", path)
	if e != nil {
		return 0, e
	}
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.HasPrefix(line, "Pages:") {
			n, e := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, "Pages:")))
			if e != nil || n <= 0 {
				return 0, fmt.Errorf("invalid page count")
			}
			return n, nil
		}
	}
	return 0, fmt.Errorf("PDF page count unavailable")
}
