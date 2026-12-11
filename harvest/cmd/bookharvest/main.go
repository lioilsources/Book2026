// bookharvest is the single CLI of the book pipeline (KNIHA_PLAN §6).
// F0 ships only the build-time generators; Tier 0 subcommands arrive in F1a.
package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/lioilsources/Book2026/harvest/internal/diary"
	"github.com/lioilsources/Book2026/harvest/internal/qrgen"
)

const usage = `bookharvest <command> [flags]

Commands:
  qr     render book/assets/qr/<id>.svg for every row of play/links.csv
  diary  render book/assets/diary/<name>.svg from book/diary/<name>.csv

Planned (F1a+): repos sync extract global scrub bundle summary ingest link cards atlas stats factcheck astro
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
