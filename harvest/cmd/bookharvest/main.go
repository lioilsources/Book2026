// bookharvest is the single CLI of the book pipeline (KNIHA_PLAN §6).
// F0 ships only the build-time generators; Tier 0 subcommands arrive in F1a.
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	"github.com/lioilsources/Book2026/harvest/internal/atlas"
	"github.com/lioilsources/Book2026/harvest/internal/diary"
	"github.com/lioilsources/Book2026/harvest/internal/harvest"
	"github.com/lioilsources/Book2026/harvest/internal/i18n"
	"github.com/lioilsources/Book2026/harvest/internal/locale"
	"github.com/lioilsources/Book2026/harvest/internal/qrgen"
	"github.com/lioilsources/Book2026/harvest/internal/stats"
)

const usage = `bookharvest <command> [flags]

Tier 0 (GitHub, run from the repo root; reads .env):
  repos    gh repo list → data/repos.json (+ data/private_names.txt, ignored)
  sync     fetch local clones under REPOS_ROOT, blobless-clone the rest into CLONE_CACHE
  extract  per repo → data/raw/<repo>/ (cache key repo@HEAD; -only <repo>, -force)
  global   timeline.csv, weeks/, first_seen.md, sweeps.json, d4_review.md
  scrub    secrets (gitleaks) + private names in data/ and book/; IPs/UUIDs in book/
  bundle   data/raw/<repo>/bundle.md (≤ 8000 tokens)
  summary  data/raw/_summary.md (≤ 150 lines)
  tier0    all of the above in order

Tier 1:
  weeks    two sentences per week → data/weeks.md (-backend, -model)
  index    data/index.md (≤ 15 000 tokens) from cards (-out cards dir), weeks.md, first_seen, sweeps
  pilot-review  side-by-side review of card sets (-dirs a,b -names A,B -only repos -out file)
  cards    repo cards from bundle.md (-backend litellm|claude-cli, -model, -out, -only a,b, -retries)

Build-time:
  qr     render book/assets/qr/<id>.svg for every row of play/links.csv
  diary  render book/assets/diary/<name>.svg from book/diary/<name>.csv
  atlas  render book/chapters/90-atlas.qmd from editorial/atlas.csv (+ timeline, groups, links)
  i18n   translated editions: i18n profile|check|status|translate -lang <code> (Prompts/10-LOKALIZACE_PLAN.md)
  stats  render book/chapters/89-rok-v-cislech.qmd from data/stats.json (-collect: rebuild it from data/raw)

Planned: link factcheck astro
`

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, nil)))
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "qr":
		err = runQR(os.Args[2:])
	case "diary":
		err = runDiary(os.Args[2:])
	case "atlas":
		err = runAtlas(os.Args[2:])
	case "stats":
		err = runStats(os.Args[2:])
	case "i18n":
		err = runI18n(os.Args[2:])
	case "repos", "sync", "extract", "global", "scrub", "bundle", "summary", "tier0", "cards", "weeks", "index", "ingest":
		err = runTier0(os.Args[1], os.Args[2:])
	case "pilot-review":
		err = runPilotReview(os.Args[2:])
	case "-h", "--help", "help":
		fmt.Print(usage)
		return
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n%s", os.Args[1], usage)
		os.Exit(2)
	}
	if err != nil {
		slog.Error(os.Args[1], "err", err)
		os.Exit(1)
	}
}

func runQR(args []string) error {
	fs := flag.NewFlagSet("qr", flag.ExitOnError)
	links := fs.String("links", "play/links.csv", "links table")
	out := fs.String("out", "book/assets/qr", "output dir")
	fs.Parse(args)
	ls, err := qrgen.ReadLinks(*links)
	if err != nil {
		return fmt.Errorf("read links: %w", err)
	}
	n, err := qrgen.WriteAll(ls, *out)
	if err != nil {
		return fmt.Errorf("write qr: %w", err)
	}
	slog.Info("qr", "written", n, "dir", *out)
	return nil
}

func runDiary(args []string) error {
	fs := flag.NewFlagSet("diary", flag.ExitOnError)
	in := fs.String("in", "book/diary", "dir with <name>.csv (date,count)")
	out := fs.String("out", "book/assets/diary", "output dir")
	fs.Parse(args)
	files, err := filepath.Glob(filepath.Join(*in, "*.csv"))
	if err != nil {
		return err
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return err
	}
	for _, f := range files {
		days, err := diary.ReadCSV(f)
		if err != nil {
			return fmt.Errorf("diary: %w", err)
		}
		name := strings.TrimSuffix(filepath.Base(f), ".csv")
		if err := os.WriteFile(filepath.Join(*out, name+".svg"), []byte(diary.SVG(days)), 0o644); err != nil {
			return err
		}
		slog.Info("diary", "name", name, "days", len(days), "total", diary.Total(days))
	}
	return nil
}

func runAtlas(args []string) error {
	fs := flag.NewFlagSet("atlas", flag.ExitOnError)
	lang := fs.String("lang", "cs", "edition: cs or a catalog in internal/locale (translations in editorial/i18n/<lang>)")
	out := fs.String("out", "", "output chapter (default book/chapters/90-atlas.qmd, other editions book/chapters-<lang>/90-atlas.qmd)")
	fs.Parse(args)
	l, err := locale.Load(*lang)
	if err != nil {
		return err
	}
	a, err := atlas.Load(atlas.DefaultPaths())
	if err != nil {
		return err
	}
	if *lang != "cs" {
		if err := atlas.Localize(a, filepath.Join("editorial/i18n", *lang)); err != nil {
			return err
		}
	}
	md, err := atlas.Render(a, l)
	if err != nil {
		return err
	}
	path := editionPath(*out, *lang, "90-atlas.qmd")
	if err := os.WriteFile(path, []byte(md), 0o644); err != nil {
		return err
	}
	slog.Info("atlas", "lang", *lang, "projects", len(a.Projects), "out", path)
	return nil
}

// editionPath is where a generated chapter of an edition goes.
func editionPath(out, lang, name string) string {
	if out != "" {
		return out
	}
	if lang == "cs" {
		return filepath.Join("book/chapters", name)
	}
	return filepath.Join("book", i18n.Dir(lang), name)
}

// runStats renders "Rok v číslech" from data/stats.json; -collect first rebuilds
// that file (and book/diary/rok.csv) from the local raw commit logs.
func runStats(args []string) error {
	fs := flag.NewFlagSet("stats", flag.ExitOnError)
	collect := fs.Bool("collect", false, "rebuild data/stats.json from data/raw (needs tier0 data)")
	since := fs.String("since", "2025-12-24", "first day (D2)")
	until := fs.String("until", "2026-12-24", "last day (D2)")
	in := fs.String("in", "data/stats.json", "aggregates")
	lang := fs.String("lang", "cs", "edition: cs or a catalog in internal/locale")
	out := fs.String("out", "", "output chapter (default book/chapters/89-rok-v-cislech.qmd, other editions book/chapters-<lang>/…)")
	charts := fs.String("charts", "book/assets/stats", "output dir for bar charts")
	fs.Parse(args)
	if *collect {
		s, err := time.Parse("2006-01-02", *since)
		if err != nil {
			return fmt.Errorf("-since: %w", err)
		}
		u, err := time.Parse("2006-01-02", *until)
		if err != nil {
			return fmt.Errorf("-until: %w", err)
		}
		st, err := stats.Collect(stats.DefaultPaths(), s, u)
		if err != nil {
			return err
		}
		if err := st.Write(*in, "book/diary/rok.csv"); err != nil {
			return err
		}
		slog.Info("stats collect", "commits", st.Commits, "repos", st.Repos, "data_until", st.DataUntil, "out", *in)
	}
	st, err := stats.Load(*in)
	if err != nil {
		return fmt.Errorf("stats: %w (run bookharvest stats -collect)", err)
	}
	l, err := locale.Load(*lang)
	if err != nil {
		return err
	}
	md, cs := stats.Render(st, l)
	if err := os.MkdirAll(*charts, 0o755); err != nil {
		return err
	}
	for _, c := range cs {
		if err := os.WriteFile(filepath.Join(*charts, c.Name), []byte(c.SVG), 0o644); err != nil {
			return err
		}
	}
	path := editionPath(*out, *lang, "89-rok-v-cislech.qmd")
	if err := os.WriteFile(path, []byte(md), 0o644); err != nil {
		return err
	}
	slog.Info("stats", "lang", *lang, "out", path, "charts", len(cs))
	return nil
}

// runI18n manages the translated editions.
//
//	i18n profile   -lang en   write book/_quarto-en.yml from the chapters translated so far
//	i18n check     -lang en   compare every translation with its Czech source (structure, facts, code, links, staleness)
//	i18n status               one line per language: translated, stale, missing
//	i18n translate -lang en -what chapters|catalog|atlas [-only 01-ctyri-na-klavesnici.qmd] [-backend litellm -model qwen36] [-out dir]
func runI18n(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("i18n: want profile, check, status or translate")
	}
	sub := args[0]
	fs := flag.NewFlagSet("i18n "+sub, flag.ExitOnError)
	lang := fs.String("lang", "", "edition code from editorial/i18n/langs.csv")
	what := fs.String("what", "chapters", "translate: chapters | catalog | atlas")
	only := fs.String("only", "", "translate: just this chapter file name")
	backend := fs.String("backend", "litellm", "translate: litellm (L40S Qwen, Ol1n 2026-12-17) | claude-cli")
	model := fs.String("model", "qwen36", "translate: model")
	retries := fs.Int("retries", 1, "translate: extra attempts after a failed check")
	force := fs.Bool("force", false, "translate: redo chapters that are already current")
	outDir := fs.String("out", "", "translate chapters: output folder (default book/chapters-<lang>), e.g. for comparing models")
	fs.Parse(args[1:])
	langs, err := i18n.Langs("editorial/i18n/langs.csv")
	if err != nil {
		return err
	}
	pick := func() ([]i18n.Lang, error) {
		if *lang == "" {
			return langs, nil
		}
		l, err := i18n.Find(langs, *lang)
		return []i18n.Lang{l}, err
	}
	src, err := i18n.SourceChapters("book")
	if err != nil {
		return err
	}
	switch sub {
	case "profile":
		ls, err := pick()
		if err != nil {
			return err
		}
		for _, l := range ls {
			yml, missing, err := i18n.Profile("book", l)
			if err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join("book", "_quarto-"+l.Code+".yml"), []byte(yml), 0o644); err != nil {
				return err
			}
			slog.Info("i18n profile", "lang", l.Code, "chapters", len(src)-len(missing), "missing", len(missing))
		}
		return nil
	case "check", "status":
		ls, err := pick()
		if err != nil {
			return err
		}
		bad := 0
		for _, l := range ls {
			ok, stale, missing, broken := 0, 0, 0, 0
			for _, c := range src {
				if generated(filepath.Base(c)) {
					continue
				}
				tr := filepath.Join("book", i18n.Dir(l.Code), filepath.Base(c))
				if _, err := os.Stat(tr); err != nil {
					missing++
					continue
				}
				ps, err := i18n.CheckFile(filepath.Join("book", c), tr)
				if err != nil {
					return err
				}
				switch {
				case len(ps) == 0:
					ok++
				case len(ps) == 1 && ps[0].What == "stale":
					stale++
				default:
					broken++
				}
				if sub == "check" {
					for _, p := range ps {
						fmt.Printf("%s: %s\n", tr, p)
					}
				}
				bad += len(ps)
			}
			fmt.Printf("%-6s ok %2d  stale %2d  broken %2d  missing %2d\n", l.Code, ok, stale, broken, missing)
		}
		if sub == "check" && bad > 0 {
			return fmt.Errorf("i18n check: %d problems", bad)
		}
		return nil
	case "translate":
		if *lang == "" {
			return fmt.Errorf("i18n translate: -lang is required")
		}
		l, err := i18n.Find(langs, *lang)
		if err != nil {
			return err
		}
		be, err := newBackend(*backend, *model)
		if err != nil {
			return err
		}
		ctx := context.Background()
		switch *what {
		case "catalog":
			j, err := i18n.Catalog(ctx, be, l.Code, *retries)
			if err != nil {
				return err
			}
			path := filepath.Join("harvest/internal/locale/catalogs", l.Code+".json")
			slog.Info("i18n catalog", "lang", l.Code, "out", path)
			return os.WriteFile(path, append(j, '\n'), 0o644)
		case "atlas":
			a, err := atlas.Load(atlas.DefaultPaths())
			if err != nil {
				return err
			}
			lines := map[string]string{}
			var groups []string
			for _, g := range a.Groups {
				if g.Packs {
					continue
				}
				groups = append(groups, g.Title)
				for _, r := range g.Repos {
					lines[r] = a.Projects[r].Line
				}
			}
			return i18n.Atlas(ctx, be, l.Code, lines, groups, *retries)
		case "chapters":
			tb, err := i18n.LoadTermbase("editorial/i18n/termbase.csv")
			if err != nil {
				return err
			}
			var failed []string
			for _, c := range src {
				base := filepath.Base(c)
				if *only != "" && base != *only {
					continue
				}
				if generated(base) {
					continue
				}
				dir := filepath.Join("book", i18n.Dir(l.Code))
				if *outDir != "" {
					dir = *outDir
				}
				out := filepath.Join(dir, base)
				if !*force {
					if ps, err := i18n.CheckFile(filepath.Join("book", c), out); err == nil && len(ps) == 0 {
						continue
					}
				}
				if err := i18n.Chapter(ctx, be, filepath.Join("book", c), out, l.Code, tb, *retries); err != nil {
					slog.Error("i18n translate", "err", err)
					failed = append(failed, base)
				}
			}
			if len(failed) > 0 {
				return fmt.Errorf("i18n translate %s: %d chapters failed: %s", l.Code, len(failed), strings.Join(failed, ", "))
			}
			return nil
		}
		return fmt.Errorf("i18n translate: unknown -what %q", *what)
	}
	return fmt.Errorf("i18n: unknown subcommand %q", sub)
}

// generated chapters are rendered per language by stats/atlas -lang, never translated.
func generated(base string) bool { return base == "89-rok-v-cislech.qmd" || base == "90-atlas.qmd" }

// loadDotEnv sets variables from .env that are not already in the environment.
func loadDotEnv(p string) {
	f, err := os.Open(p)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(strings.TrimPrefix(k, "export "))
		if _, set := os.LookupEnv(k); !set {
			os.Setenv(k, strings.Trim(strings.TrimSpace(v), `"'`))
		}
	}
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func runTier0(cmd string, args []string) error {
	loadDotEnv(".env")
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	since := fs.String("since", "2025-12-24", "window start (D2)")
	until := fs.String("until", "2026-12-24", "window end, inclusive (D2)")
	workers := fs.Int("workers", 6, "parallel repos")
	force := fs.Bool("force", false, "ignore the repo@HEAD cache")
	source := fs.String("source", "", "ingest: account source (discord)")
	only := fs.String("only", "", "extract: just this repo; cards: comma-separated repos")
	backend := fs.String("backend", "litellm", "cards: litellm | claude-cli")
	model := fs.String("model", "", "cards: model (default openclaw-default for litellm, haiku for claude-cli)")
	outDir := fs.String("out", "data/cards", "cards: output dir")
	retries := fs.Int("retries", 1, "cards: extra attempts after failed validation")
	escalate := fs.String("escalate", "", "cards: claude-cli model for cards that still fail (e.g. sonnet)")
	fs.Parse(args)
	s, err := time.Parse("2006-01-02", *since)
	if err != nil {
		return fmt.Errorf("-since: %w", err)
	}
	u, err := time.Parse("2006-01-02", *until)
	if err != nil {
		return fmt.Errorf("-until: %w", err)
	}
	c := harvest.Config{
		Owner: envOr("GH_OWNER", "lioilsources"), ReposRoot: os.Getenv("REPOS_ROOT"),
		CloneCache: envOr("CLONE_CACHE", "run/clones"), DataDir: "data", RunDir: "run", BookDir: "book",
		Detectors: "harvest/detectors.yaml", D4File: "harvest/d4.yaml", Since: s, Until: u, Workers: *workers, Force: *force,
	}
	for _, a := range strings.Split(os.Getenv("OWN_AUTHORS"), ",") {
		if a = strings.ToLower(strings.TrimSpace(a)); a != "" {
			c.OwnAuthors = append(c.OwnAuthors, a)
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	steps := map[string]func() error{
		"repos": func() error { return harvest.Repos(ctx, c) },
		"sync": func() error {
			if c.ReposRoot == "" {
				return fmt.Errorf("REPOS_ROOT is not set (.env)")
			}
			return harvest.Sync(ctx, c)
		},
		"extract": func() error { return harvest.Extract(ctx, c, *only) },
		"global":  func() error { return harvest.Global(c) },
		"scrub":   func() error { return harvest.Scrub(ctx, c) },
		"bundle":  func() error { return harvest.Bundle(c) },
		"summary": func() error { return harvest.Summary(c) },
		"weeks": func() error {
			be, err := newBackend(*backend, *model)
			if err != nil {
				return err
			}
			return harvest.Weeks(ctx, c, be)
		},
		"index":  func() error { return harvest.Index(c, *outDir) },
		"ingest": func() error { return harvest.Ingest(c, *source) },
		"cards": func() error {
			be, err := newBackend(*backend, *model)
			if err != nil {
				return err
			}
			var sel []string
			if *only != "" {
				sel = strings.Split(*only, ",")
			}
			opts := harvest.CardsOptions{Backend: be, OutDir: *outDir, Only: sel, Retries: *retries}
			if *escalate != "" {
				opts.Escalate = &harvest.ClaudeCLI{ModelName: *escalate, WorkDir: os.TempDir()}
			}
			return harvest.Cards(ctx, c, opts)
		},
	}
	if cmd != "tier0" {
		return steps[cmd]()
	}
	for _, st := range []string{"repos", "sync", "extract", "global", "bundle", "summary", "scrub"} {
		slog.Info("tier0 step", "step", st)
		if err := steps[st](); err != nil {
			return fmt.Errorf("%s: %w", st, err)
		}
	}
	return nil
}

func runPilotReview(args []string) error {
	fs := flag.NewFlagSet("pilot-review", flag.ExitOnError)
	dirs := fs.String("dirs", "data/pilot/haiku,data/pilot/qwen36", "card dirs")
	names := fs.String("names", "A: Haiku,B: qwen36 (SPARK)", "labels")
	only := fs.String("only", "", "repos (default run/pilot.txt)")
	out := fs.String("out", "editorial/pilot/F2_PILOT_REVIEW.md", "output")
	fs.Parse(args)
	sel := *only
	if sel == "" {
		b, err := os.ReadFile("run/pilot.txt")
		if err != nil {
			return err
		}
		sel = strings.TrimSpace(string(b))
	}
	return harvest.PilotReview(strings.Split(*dirs, ","), strings.Split(*names, ","), strings.Split(sel, ","), *out)
}

func newBackend(name, model string) (harvest.Backend, error) {
	switch name {
	case "litellm":
		if model == "" {
			model = envOr("LITELLM_MODEL", "openclaw-default")
		}
		base := os.Getenv("LITELLM_BASE_URL")
		if base == "" {
			return nil, fmt.Errorf("LITELLM_BASE_URL is not set (.env)")
		}
		return &harvest.LiteLLM{BaseURL: base, APIKey: os.Getenv("LITELLM_API_KEY"), ModelName: model,
			HTTP: &http.Client{Timeout: 10 * time.Minute}}, nil
	case "claude-cli":
		if model == "" {
			model = "haiku"
		}
		return &harvest.ClaudeCLI{ModelName: model, WorkDir: os.TempDir()}, nil
	}
	return nil, fmt.Errorf("unknown backend %q", name)
}
