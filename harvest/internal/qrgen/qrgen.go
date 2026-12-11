// Package qrgen renders QR codes for printed links (KNIHA_PLAN §5.6).
// Every printed QR points to olin.now/k/<id>; the real target lives in play/links.csv.
package qrgen

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"rsc.io/qr"
)

// ShortBase is the redirect prefix printed in the book.
const ShortBase = "https://olin.now/k/"

// Link is one row of play/links.csv.
type Link struct {
	ID      string // short id, carries the chapter number (e.g. 01-play-doodlebugs)
	Kind    string // play | video | store | web
	Ref     string // slug or video id used in the source blocks
	Target  string // where the redirect goes
	Chapter string
	Note    string
}

// ShortURL is what the QR encodes and what print shows as text.
func (l Link) ShortURL() string { return ShortBase + l.ID }

// ReadLinks parses links.csv (header required: id,kind,ref,target,chapter,note).
func ReadLinks(path string) ([]Link, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comment = '#'
	r.FieldsPerRecord = -1
	header, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	col := map[string]int{}
	for i, h := range header {
		col[strings.TrimSpace(h)] = i
	}
	for _, need := range []string{"id", "kind", "ref", "target"} {
		if _, ok := col[need]; !ok {
			return nil, fmt.Errorf("%s: missing column %q", path, need)
		}
	}
	get := func(rec []string, name string) string {
		i, ok := col[name]
		if !ok || i >= len(rec) {
			return ""
		}
		return strings.TrimSpace(rec[i])
	}
	var out []Link
	seen := map[string]bool{}
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		l := Link{ID: get(rec, "id"), Kind: get(rec, "kind"), Ref: get(rec, "ref"),
			Target: get(rec, "target"), Chapter: get(rec, "chapter"), Note: get(rec, "note")}
		if l.ID == "" {
			continue
		}
		if seen[l.ID] {
			return nil, fmt.Errorf("%s: duplicate id %q", path, l.ID)
		}
		seen[l.ID] = true
		out = append(out, l)
	}
	return out, nil
}

// SVG returns a QR code as a standalone SVG with a 4-module quiet zone.
func SVG(text string) (string, error) {
	c, err := qr.Encode(text, qr.M)
	if err != nil {
		return "", err
	}
	const quiet = 4
	n := c.Size + 2*quiet
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" shape-rendering="crispEdges">`, n, n)
	fmt.Fprintf(&b, `<rect width="%d" height="%d" fill="#fff"/><path fill="#000" d="`, n, n)
	for y := 0; y < c.Size; y++ {
		for x := 0; x < c.Size; x++ {
			if c.Black(x, y) {
				fmt.Fprintf(&b, "M%d %dh1v1h-1z", x+quiet, y+quiet)
			}
		}
	}
	b.WriteString(`"/></svg>`)
	return b.String(), nil
}

// WriteAll renders one <id>.svg per link into dir and returns the count.
func WriteAll(links []Link, dir string) (int, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return 0, err
	}
	for _, l := range links {
		svg, err := SVG(l.ShortURL())
		if err != nil {
			return 0, fmt.Errorf("qr %s: %w", l.ID, err)
		}
		if err := os.WriteFile(filepath.Join(dir, l.ID+".svg"), []byte(svg), 0o644); err != nil {
			return 0, err
		}
	}
	return len(links), nil
}
