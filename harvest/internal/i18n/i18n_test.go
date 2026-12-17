package i18n

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const src = "# Kapitola {#sec-a}\n\nText `GTT` a [odkaz](https://olin.now/x).<!-- fact: GTT@abc 2026-01-01 -->\n\n" +
	"::: {.unlock skill=\"Plán\" tool=\"Claude Code\"}\nOdemčeno.\n:::\n\n::: {.play slug=\"gtt\"}\nHraj.\n:::\n\n" +
	"```go\nfmt.Println(\"ahoj\")\n```\n"

func good() string {
	return Header("chapters/a.qmd", []byte(src)) + "\n# Chapter {#sec-a}\n\nText `GTT` and [link](https://olin.now/x).<!-- fact: GTT@abc 2026-01-01 -->\n\n" +
		"::: {.unlock skill=\"Plan\" tool=\"Claude Code\"}\nUnlocked.\n:::\n\n::: {.play slug=\"gtt\"}\nPlay.\n:::\n\n" +
		"```go\nfmt.Println(\"ahoj\")\n```\n"
}

func TestCheckClean(t *testing.T) {
	if ps := CheckText("chapters/a.qmd", []byte(src), []byte(good())); len(ps) != 0 {
		t.Fatalf("clean translation flagged: %v", ps)
	}
}

func TestCheckCatches(t *testing.T) {
	cases := map[string]func(string) string{
		"header":      func(s string) string { return s[strings.Index(s, "\n")+1:] },
		"stale":       func(s string) string { return strings.Replace(s, "sha=", "sha=0", 1) },
		"blocks":      func(s string) string { return strings.Replace(s, `slug="gtt"`, `slug="GTT"`, 1) },
		"headings":    func(s string) string { return strings.Replace(s, "{#sec-a}", "", 1) },
		"facts":       func(s string) string { return strings.Replace(s, "<!-- fact: GTT@abc 2026-01-01 -->", "", 1) },
		"code":        func(s string) string { return strings.Replace(s, `"ahoj"`, `"hello"`, 1) },
		"inline code": func(s string) string { return strings.Replace(s, "`GTT`", "`Gtt`", 1) },
		"links":       func(s string) string { return strings.Replace(s, "(https://olin.now/x)", "(https://olin.now/y)", 1) },
	}
	for want, mut := range cases {
		ps := CheckText("chapters/a.qmd", []byte(src), []byte(mut(good())))
		found := false
		for _, p := range ps {
			if p.What == want {
				found = true
			}
		}
		if !found {
			t.Errorf("%s not caught: %v", want, ps)
		}
	}
}

func TestProfile(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "_quarto-cs.yml"), []byte("book:\n  chapters:\n    - index.qmd\n    - chapters/01-a.qmd\n    - chapters/02-b.qmd\n    - chapters/00-spike.qmd\n"), 0o644)
	os.MkdirAll(filepath.Join(dir, "chapters-en"), 0o755)
	os.WriteFile(filepath.Join(dir, "chapters-en", "02-b.qmd"), []byte("x"), 0o644)
	yml, missing, err := Profile(dir, Lang{Code: "en", Lang: "en", Title: "T", Subtitle: "S"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(yml, "    - chapters-en/02-b.qmd\n") || strings.Contains(yml, "01-a") || strings.Contains(yml, "spike") {
		t.Fatalf("profile:\n%s", yml)
	}
	if len(missing) != 1 || missing[0] != "chapters/01-a.qmd" {
		t.Fatalf("missing: %v", missing)
	}
}

func TestTermbase(t *testing.T) {
	p := filepath.Join(t.TempDir(), "tb.csv")
	os.WriteFile(p, []byte("cs,en,de\ncommit,commit,Commit\nkontext,context,\n"), 0o644)
	tb, err := LoadTermbase(p)
	if err != nil {
		t.Fatal(err)
	}
	if got := tb.For("de", "Každý commit a kontext"); got != "commit → Commit" {
		t.Fatalf("For: %q", got)
	}
}
