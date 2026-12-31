package i18n

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/lioilsources/Book2026/harvest/internal/harvest"
	"github.com/lioilsources/Book2026/harvest/internal/locale"
)

// LangNames are the English names the prompt uses for each code.
var LangNames = map[string]string{
	"en": "English", "de": "German", "pt-BR": "Brazilian Portuguese", "ja": "Japanese", "es": "Spanish",
	"fr": "French", "pl": "Polish", "uk": "Ukrainian", "vi": "Vietnamese",
}

const chapterPrompt = `You translate one chapter of a Czech book into %[1]s.
The book is a diary of a year of building games and apps with an AI coding agent.
It has two audiences at once: children around nine years old (the story, "play" and
"mission" boxes) and adult developers (the ".hood" boxes).

Rules:
- Translate meaning and tone, plain and warm. Short sentences for children: at most
  20 words in story and mission text. Never add explanations, jokes or facts that are
  not in the source, and never leave anything out.
- No hype words (revolutionary, magic, "just").
- Keep the Quarto/Markdown structure exactly: every "::: {…}" line, heading attributes
  like {#sec-x .unnumbered}, lists, tables and blank lines.
- Copy unchanged: code blocks, anything in backticks, URLs and link targets, image paths,
  HTML comments (<!-- fact: … -->), block attributes except skill="…" and tool="…",
  whose values you translate.
- Names of projects, apps, repositories, tools and models stay as they are.
- Commit messages quoted from the source stay in their original wording.
- Use the termbase for the listed terms.
- Output only the translated file, no commentary and no code fence around it.`

// Termbase maps a Czech term to its translation per language code.
type Termbase struct {
	langs []string
	rows  []map[string]string
}

// LoadTermbase reads editorial/i18n/termbase.csv (cs,<code>,<code>…).
func LoadTermbase(path string) (*Termbase, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	tb := &Termbase{langs: rows[0]}
	for _, r := range rows[1:] {
		m := map[string]string{}
		for i, h := range rows[0] {
			if i < len(r) {
				m[h] = strings.TrimSpace(r[i])
			}
		}
		tb.rows = append(tb.rows, m)
	}
	return tb, nil
}

// For lists the terms of the termbase that occur in text, as "cs → target" lines.
func (tb *Termbase) For(code, text string) string {
	if tb == nil {
		return ""
	}
	low := strings.ToLower(text)
	var out []string
	for _, r := range tb.rows {
		if r["cs"] != "" && r[code] != "" && strings.Contains(low, strings.ToLower(r["cs"])) {
			out = append(out, r["cs"]+" → "+r[code])
		}
	}
	return strings.Join(out, "\n")
}

// Chapter translates one Czech chapter into book/<code>/<file>. A translation that
// fails Check after the retries is kept next to it as .rejected.qmd for review.
func Chapter(ctx context.Context, be harvest.Backend, srcPath, outPath, code string, tb *Termbase, retries int) error {
	src, err := os.ReadFile(srcPath)
	if err != nil {
		return err
	}
	name := LangNames[code]
	if name == "" {
		return fmt.Errorf("i18n: no language name for %q", code)
	}
	user := ""
	if terms := tb.For(code, string(src)); terms != "" {
		user += "Termbase:\n" + terms + "\n\n"
	}
	user += "Source chapter:\n\n" + string(src)
	rq := harvest.Request{System: fmt.Sprintf(chapterPrompt, name), User: user, MaxTokens: 9000}
	var out string
	var problems []Problem
	for attempt := 0; attempt <= retries; attempt++ {
		text, in, outTok, err := be.Complete(ctx, rq)
		if err != nil {
			return fmt.Errorf("%s: %w", srcPath, err)
		}
		out = Header(srcPath, src) + "\n" + strings.TrimLeft(unfence(text), "\n")
		problems = CheckText(srcPath, src, []byte(out))
		slog.Info("translate", "file", filepath.Base(srcPath), "lang", code, "attempt", attempt+1, "in", in, "out", outTok, "problems", len(problems))
		if len(problems) == 0 {
			break
		}
		var list []string
		for _, p := range problems {
			list = append(list, "- "+p.String())
		}
		rq.User = user + "\n\nYour previous translation broke these rules; translate again and fix them:\n" + strings.Join(list, "\n")
	}
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}
	if len(problems) > 0 {
		rej := strings.TrimSuffix(outPath, ".qmd") + ".rejected.qmd"
		if err := os.WriteFile(rej, []byte(out), 0o644); err != nil {
			return err
		}
		return fmt.Errorf("%s: %d problems after %d attempts, kept as %s (first: %s)", srcPath, len(problems), retries+1, rej, problems[0])
	}
	return os.WriteFile(outPath, []byte(out), 0o644)
}

// unfence drops a single code fence the model may wrap the whole file in.
func unfence(s string) string {
	t := strings.TrimSpace(s)
	if strings.HasPrefix(t, "```") && strings.HasSuffix(t, "```") {
		if i := strings.Index(t, "\n"); i > 0 {
			return strings.TrimSuffix(t[i+1:], "```")
		}
	}
	return s
}

const jsonPrompt = `You translate short user-interface strings of a Czech book into %[1]s.
The readers are children around nine and adult developers: plain, warm, short.
Keep every {placeholder}, Markdown mark (**, *, backticks) and line break exactly.
Names of projects, apps and tools stay as they are. Return only JSON in the same shape.`

// Catalog translates the Czech catalog of the generated parts into code and returns
// JSON that locale.Parse accepts (month lists, plural forms and placeholders checked).
func Catalog(ctx context.Context, be harvest.Backend, code string, retries int) ([]byte, error) {
	cs, err := os.ReadFile("harvest/internal/locale/catalogs/cs.json")
	if err != nil {
		return nil, err
	}
	hint := `Set "plural" to the rule of the target language: "one_other" (English, German, Spanish),
"one01_other" (French, Brazilian Portuguese), "pl" (Polish, 3 forms one/few/many), "uk"
(Ukrainian, 3 forms), "other" (Japanese, Vietnamese: 1 form). Every list in "forms" must have
exactly as many entries as the rule has forms. "thousands" is the digit group separator.
"date" and "date_no_year" may use {day}, {month}, {month_gen}, {month_num}, {year} in the
target language's order.`
	user := hint + "\n\nCzech catalog:\n" + string(cs)
	rq := harvest.Request{System: fmt.Sprintf(jsonPrompt, LangNames[code]), User: user, MaxTokens: 8000}
	var lastErr error
	var last []byte
	for attempt := 0; attempt <= retries; attempt++ {
		text, _, _, err := be.Complete(ctx, rq)
		if err != nil {
			return nil, err
		}
		j := []byte(jsonBody(text))
		last = j
		if _, lastErr = locale.Parse(code, j); lastErr == nil {
			var v any
			_ = json.Unmarshal(j, &v)
			return json.MarshalIndent(v, "", " ")
		}
		rq.User = user + "\n\nYour previous answer failed: " + lastErr.Error()
	}
	// Keep the last answer outside the embedded catalogs folder for a manual fix.
	rej := filepath.Join("run", "catalog-"+code+".rejected.json")
	if os.MkdirAll("run", 0o755) == nil && os.WriteFile(rej, last, 0o644) == nil {
		return nil, fmt.Errorf("%w (last answer in %s)", lastErr, rej)
	}
	return nil, lastErr
}

// Atlas translates the Atlas sentences and group titles into editorial/i18n/<code>/.
func Atlas(ctx context.Context, be harvest.Backend, code string, lines map[string]string, groups []string, retries int) error {
	type line struct{ Repo, Line string }
	type group struct{ CS, Title string }
	in := struct {
		Lines  []line  `json:"lines"`
		Groups []group `json:"groups"`
	}{}
	repos := make([]string, 0, len(lines))
	for r := range lines {
		repos = append(repos, r)
	}
	sort.Strings(repos)
	for _, r := range repos {
		in.Lines = append(in.Lines, line{r, lines[r]})
	}
	for _, g := range groups {
		in.Groups = append(in.Groups, group{g, ""})
	}
	b, _ := json.MarshalIndent(in, "", " ")
	user := "Translate every \"Line\" and fill every group \"Title\" (translate \"CS\"). Keep \"Repo\" and \"CS\" unchanged.\n\n" + string(b)
	rq := harvest.Request{System: fmt.Sprintf(jsonPrompt, LangNames[code]), User: user, MaxTokens: 9000}
	for attempt := 0; attempt <= retries; attempt++ {
		text, _, _, err := be.Complete(ctx, rq)
		if err != nil {
			return err
		}
		var out struct {
			Lines  []line  `json:"lines"`
			Groups []group `json:"groups"`
		}
		err = json.Unmarshal([]byte(jsonBody(text)), &out)
		got := map[string]string{}
		for _, l := range out.Lines {
			got[l.Repo] = strings.TrimSpace(l.Line)
		}
		gt := map[string]string{}
		for _, g := range out.Groups {
			gt[g.CS] = strings.TrimSpace(g.Title)
		}
		var missing []string
		for _, r := range repos {
			if got[r] == "" {
				missing = append(missing, r)
			}
		}
		for _, g := range groups {
			if gt[g] == "" {
				missing = append(missing, "group "+g)
			}
		}
		if err == nil && len(missing) == 0 {
			dir := filepath.Join("editorial/i18n", code)
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return err
			}
			if err := writeCSV(filepath.Join(dir, "atlas.csv"), []string{"repo", "line"}, repos, got); err != nil {
				return err
			}
			return writeCSV(filepath.Join(dir, "groups.csv"), []string{"cs", "title"}, groups, gt)
		}
		problem := fmt.Sprintf("missing %v", missing)
		if err != nil {
			problem = err.Error()
		}
		rq.User = user + "\n\nYour previous answer failed: " + problem
	}
	return fmt.Errorf("i18n atlas %s: no valid answer after %d attempts", code, retries+1)
}

func writeCSV(path string, head, keys []string, vals map[string]string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	w := csv.NewWriter(f)
	w.Write(head)
	for _, k := range keys {
		w.Write([]string{k, vals[k]})
	}
	w.Flush()
	if err := w.Error(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// jsonBody strips code fences and prose around the first JSON object.
func jsonBody(s string) string {
	i, j := strings.Index(s, "{"), strings.LastIndex(s, "}")
	if i < 0 || j < i {
		return s
	}
	return s[i : j+1]
}
