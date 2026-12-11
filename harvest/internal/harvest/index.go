package harvest

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
)

// IndexTokenBudget caps data/index.md, the only input of the expensive model in F3 (§6.4, §6.3).
const IndexTokenBudget = 15000

// Index writes data/index.md: one line per repo + weeks.md + first_seen.md + sweeps + totals.
func Index(c Config, cardsDir string) error {
	all, err := LoadAll(c)
	if err != nil {
		return err
	}
	sweeps, inSweep := DetectSweeps(c, all)
	var b strings.Builder
	b.WriteString("# Index knihy — vstup pro osnovu (F3)\n\n")
	b.WriteString("Generuje `bookharvest index` z karet, týdnů a Tier 0. Plné karty: `data/cards/<repo>.json`.\n\n")

	// Totals (reuse the summary's numbers, compactly).
	var own, sweepC, missing int
	for _, d := range all {
		for _, cm := range d.Commits {
			if !IsOwn(cm) || len(cm.Date) < 10 {
				continue
			}
			if t, err := parseTime(cm.Date); err == nil && c.InRange(t) {
				own++
				if inSweep[d.Repo.Name+"@"+cm.SHA] {
					sweepC++
				}
			}
		}
	}
	fmt.Fprintf(&b, "## Součty\n- okno %s → %s · %d rep · %d vlastních commitů (%d v %d hromadných zásazích)\n\n",
		c.Since.Format("2006-01-02"), c.Until.Format("2006-01-02"), len(all), own, sweepC, len(sweeps))

	b.WriteString("## Repa\n`repo | kategorie | stav | období | one_liner | hratelné`\n\n")
	for _, d := range all {
		var card Card
		if err := readJSON(filepath.Join(cardsDir, d.Repo.Name+".json"), &card); err != nil {
			missing++
			fmt.Fprintf(&b, "- %s | ? | ? | %s–%s | (bez karty) %s | ?\n", d.Repo.Name,
				date10(d.Milestones.FirstOwn), date10(d.Milestones.LastCommit), truncRunes(d.Repo.Description, 90))
			continue
		}
		fmt.Fprintf(&b, "- %s | %s | %s | %s–%s | %s | %s\n", d.Repo.Name, card.Category, card.Status,
			card.Period.First, card.Period.Last, card.OneLiner, card.Playable.Kind)
	}
	if wk, err := os.ReadFile(filepath.Join(c.DataDir, "weeks.md")); err == nil {
		b.WriteString("\n" + strings.Replace(string(wk), "# ", "## ", 1))
	}
	if fs, err := os.ReadFile(filepath.Join(c.DataDir, "first_seen.md")); err == nil {
		b.WriteString("\n" + strings.Replace(string(fs), "# ", "## ", 1))
	}
	b.WriteString("\n## Hromadné zásahy\n")
	for _, s := range sweeps {
		fmt.Fprintf(&b, "- %s: %d rep, „%s“\n", s.Hour[:10], s.Repos, firstOr(s.Subjects))
	}
	md := b.String()
	tok := EstimateTokens(md)
	if err := os.WriteFile(filepath.Join(c.DataDir, "index.md"), []byte(md), 0o644); err != nil {
		return err
	}
	slog.Info("index", "tokens", tok, "budget", IndexTokenBudget, "repos_without_card", missing)
	if tok > IndexTokenBudget {
		return fmt.Errorf("index.md has ~%d tokens, budget %d", tok, IndexTokenBudget)
	}
	return nil
}
