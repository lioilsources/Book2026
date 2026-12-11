package qrgen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadLinksAndSVG(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "links.csv")
	os.WriteFile(p, []byte("id,kind,ref,target,chapter,note\n# comment\n01-play,play,demo,https://example.org/,01,\n"), 0o644)
	ls, err := ReadLinks(p)
	if err != nil || len(ls) != 1 || ls[0].ShortURL() != ShortBase+"01-play" {
		t.Fatalf("links %v %v", ls, err)
	}
	svg, err := SVG(ls[0].ShortURL())
	if err != nil || !strings.HasPrefix(svg, "<svg") {
		t.Fatalf("svg %v", err)
	}
	os.WriteFile(p, []byte("id,kind,ref,target\na,play,x,y\na,play,x,y\n"), 0o644)
	if _, err := ReadLinks(p); err == nil {
		t.Fatal("duplicate id must fail")
	}
}
