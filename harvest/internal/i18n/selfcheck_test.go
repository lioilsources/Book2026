package i18n

import (
	"os"
	"path/filepath"
	"testing"
)

// Every real chapter, "translated" as itself, must pass: no false alarms on real markup.
func TestRealChaptersSelfCheck(t *testing.T) {
	files, _ := filepath.Glob("../../../book/chapters/0[1-8]-*.qmd")
	more, _ := filepath.Glob("../../../book/chapters/9[1-9]-*.qmd")
	files = append(files, more...)
	if len(files) == 0 {
		t.Skip("no chapters")
	}
	for _, f := range files {
		src, _ := os.ReadFile(f)
		tr := Header(f, src) + "\n" + string(src)
		if ps := CheckText(f, src, []byte(tr)); len(ps) != 0 {
			t.Errorf("%s: %v", filepath.Base(f), ps)
		}
		if n := len(divs(string(src))); n%2 != 0 {
			t.Errorf("%s: %d div lines, opens and closes should pair", filepath.Base(f), n)
		}
	}
}
