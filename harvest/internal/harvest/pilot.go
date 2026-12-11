package harvest

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// PilotReview writes a side-by-side review of two card sets for Ol1n's 5-minute check (§7 F2 gate).
func PilotReview(dirs []string, names []string, repos []string, out string) error {
	var b strings.Builder
	b.WriteString("# Pilot karet F2: posouzení pravdivosti\n\n")
	b.WriteString("U každého repa porovnej karty a napiš, která sedí víc a co je v ní nepravda.\n")
	b.WriteString("Rozhoduje pravdivost, ne styl.\n\n")

	type agg struct {
		ok, failed, in, out, attempts int
		secs                          float64
	}
	sums := make([]agg, len(dirs))
	cards := make([]map[string]*Card, len(dirs))
	for i, d := range dirs {
		cards[i] = map[string]*Card{}
		for _, r := range repos {
			var c Card
			if readJSON(filepath.Join(d, r+".json"), &c) == nil {
				cards[i][r] = &c
				sums[i].ok++
			} else if readJSON(filepath.Join(d, "_failed", r+".json"), &c) == nil {
				cards[i][r] = &c
				sums[i].failed++
			} else {
				continue
			}
			if m := c.Meta; m != nil {
				sums[i].in += m.InTokens
				sums[i].out += m.OutTokens
				sums[i].attempts += m.Attempts
				sums[i].secs += m.Seconds
			}
		}
	}
	b.WriteString("## Souhrn\n\n| backend | prošlo validátorem | nevalidní | pokusů | vstup tok. | výstup tok. | čas (s, součet) |\n|---|---|---|---|---|---|---|\n")
	for i := range dirs {
		s := sums[i]
		fmt.Fprintf(&b, "| %s | %d | %d | %d | %d | %d | %.0f |\n", names[i], s.ok, s.failed, s.attempts, s.in, s.out, s.secs)
	}
	sort.Strings(repos)
	for _, r := range repos {
		fmt.Fprintf(&b, "\n---\n\n## %s\n", r)
		for i := range dirs {
			c := cards[i][r]
			fmt.Fprintf(&b, "\n### %s\n", names[i])
			if c == nil {
				b.WriteString("_karta chybí_\n")
				continue
			}
			if c.Meta != nil && len(c.Meta.Errors) > 0 {
				fmt.Fprintf(&b, "⚠️ neprošla validátorem: %s\n\n", strings.Join(c.Meta.Errors, "; "))
			}
			fmt.Fprintf(&b, "- **Dospělý:** %s\n- **Dítě:** %s\n- %s · %s · hratelné: %s · jistota %.1f\n", c.OneLiner, c.KidLiner, c.Category, c.Status, c.Playable.Kind, c.Confidence)
			if len(c.Stack) > 0 {
				fmt.Fprintf(&b, "- stack: %s\n", strings.Join(c.Stack, ", "))
			}
			for _, bt := range c.Beats {
				fmt.Fprintf(&b, "- %s: %s\n", bt.Date, bt.What)
			}
			for _, f := range c.Fails {
				fmt.Fprintf(&b, "- ❌ %s: %s\n", f.Date, f.What)
			}
			if len(c.ToolkitBorn) > 0 {
				fmt.Fprintf(&b, "- vznikly nástroje: %s\n", strings.Join(c.ToolkitBorn, ", "))
			}
			if len(c.OpenQuestions) > 0 {
				fmt.Fprintf(&b, "- otázky: %s\n", strings.Join(c.OpenQuestions, " · "))
			}
		}
		b.WriteString("\n**Verdikt:** _____ (sedí víc A / B / obě / ani jedna; co je nepravda)\n")
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	return os.WriteFile(out, []byte(b.String()), 0o644)
}
