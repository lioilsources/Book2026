// Package i18n checks and produces the translated editions (Prompts/10-LOKALIZACE_PLAN.md).
// A translation lives in book/<lang>/<same file name>.qmd and starts with a header that
// names its Czech source and that source's hash, so a changed source marks it stale.
// Check compares everything a translator must not touch: block structure and
// attributes, heading ids, fact markers, code, inline code, links and images.
package i18n

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
)

// Header is the first line of every translated chapter.
const headerFmt = "<!-- i18n: source=%s sha=%s -->"

var headerRe = regexp.MustCompile(`^<!-- i18n: source=(\S+) sha=([0-9a-f]+) -->`)

// SourceSHA is the short hash a translation records for its source.
func SourceSHA(src []byte) string {
	h := sha256.Sum256(src)
	return hex.EncodeToString(h[:])[:12]
}

// Header renders the header line for a source file.
func Header(path string, src []byte) string { return fmt.Sprintf(headerFmt, path, SourceSHA(src)) }

// Translatable block attributes: shown to the reader, so they are translated.
// Every other attribute (slug, id, data, dates, stars, ref, …) must stay identical.
var textAttrs = map[string]bool{"skill": true, "tool": true}

var (
	divRe     = regexp.MustCompile(`(?m)^(:::+)\s*(\{[^}]*\})?\s*$`)
	attrRe    = regexp.MustCompile(`([\w-]+)="([^"]*)"|(\.[\w-]+)|(#[\w-]+)`)
	headingRe = regexp.MustCompile(`(?m)^#{1,6} .*?(\{[^}]*\})?\s*$`)
	factRe    = regexp.MustCompile(`<!-- fact: [^>]*-->`)
	fenceRe   = regexp.MustCompile("(?ms)^```.*?^```")
	codeRe    = regexp.MustCompile("`[^`\n]+`")
	linkRe    = regexp.MustCompile(`\]\(([^)\s]+)`)
	urlRe     = regexp.MustCompile(`https?://[^\s)>\]"]+`)
)

// Problem is one difference between a source and its translation.
type Problem struct{ What, Detail string }

func (p Problem) String() string { return p.What + ": " + p.Detail }

// CheckText compares a translation with its source text. srcPath is the path the
// header must name.
func CheckText(srcPath string, src, tr []byte) []Problem {
	var ps []Problem
	add := func(what, f string, a ...any) { ps = append(ps, Problem{what, fmt.Sprintf(f, a...)}) }
	s, t := string(src), string(tr)

	m := headerRe.FindStringSubmatch(t)
	switch {
	case m == nil:
		add("header", "first line must be %s", Header(srcPath, src))
	case m[1] != srcPath:
		add("header", "source %s, want %s", m[1], srcPath)
	case m[2] != SourceSHA(src):
		add("stale", "source changed since translation (sha %s, now %s)", m[2], SourceSHA(src))
	}

	sd, td := divs(s), divs(t)
	if len(sd) != len(td) {
		add("blocks", "%d fenced divs, source has %d", len(td), len(sd))
	} else {
		for i := range sd {
			if sd[i] != td[i] {
				add("blocks", "div %d is %s, source %s", i+1, td[i], sd[i])
			}
		}
	}
	if a, b := headingAttrs(s), headingAttrs(t); a != b {
		add("headings", "heading ids/classes %q, source %q", b, a)
	}
	same := func(what string, re *regexp.Regexp, group int) {
		a, b := all(re, s, group), all(re, t, group)
		if a != b {
			add(what, "differs from source: %s", diff(a, b))
		}
	}
	same("facts", factRe, 0)
	sf, tf := fenceRe.FindAllString(s, -1), fenceRe.FindAllString(t, -1)
	if strings.Join(sf, "\n") != strings.Join(tf, "\n") {
		add("code", "code blocks must be copied unchanged (%d in source, %d here)", len(sf), len(tf))
	}
	same("inline code", codeRe, 0)
	same("links", linkRe, 1)
	same("urls", urlRe, 0)
	return ps
}

// divs lists each fenced div as its classes plus non-text attributes.
func divs(s string) []string {
	s = fenceRe.ReplaceAllString(s, "")
	var out []string
	for _, m := range divRe.FindAllStringSubmatch(s, -1) {
		if m[2] == "" {
			out = append(out, "close")
			continue
		}
		var keep []string
		for _, a := range attrRe.FindAllStringSubmatch(m[2], -1) {
			switch {
			case a[1] != "" && textAttrs[a[1]]:
				keep = append(keep, a[1]+"=…")
			case a[1] != "":
				keep = append(keep, a[1]+"="+a[2])
			default:
				keep = append(keep, a[3]+a[4])
			}
		}
		out = append(out, strings.Join(keep, " "))
	}
	return out
}

func headingAttrs(s string) string {
	s = fenceRe.ReplaceAllString(s, "")
	var out []string
	for _, m := range headingRe.FindAllStringSubmatch(s, -1) {
		out = append(out, m[1])
	}
	return strings.Join(out, "|")
}

// all returns the sorted matches of re (or of one group) as one string.
func all(re *regexp.Regexp, s string, group int) string {
	s2 := s
	if re != fenceRe {
		s2 = fenceRe.ReplaceAllString(s, "")
	}
	var out []string
	for _, m := range re.FindAllStringSubmatch(s2, -1) {
		out = append(out, m[group])
	}
	sort.Strings(out)
	return strings.Join(out, "\x00")
}

func diff(a, b string) string {
	as, bs := strings.Split(a, "\x00"), strings.Split(b, "\x00")
	count := map[string]int{}
	for _, x := range as {
		if x != "" {
			count[x]++
		}
	}
	for _, x := range bs {
		if x != "" {
			count[x]--
		}
	}
	var miss, extra []string
	for k, n := range count {
		for ; n > 0; n-- {
			miss = append(miss, k)
		}
		for ; n < 0; n++ {
			extra = append(extra, k)
		}
	}
	sort.Strings(miss)
	sort.Strings(extra)
	return fmt.Sprintf("missing %q, extra %q", miss, extra)
}

// CheckFile reads both files and compares them.
func CheckFile(srcPath, trPath string) ([]Problem, error) {
	src, err := os.ReadFile(srcPath)
	if err != nil {
		return nil, err
	}
	tr, err := os.ReadFile(trPath)
	if err != nil {
		return nil, err
	}
	return CheckText(srcPath, src, tr), nil
}
