package harvest

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// Finding is one scrub hit. Reports go to run/ (ignored) because they quote private names.
type Finding struct {
	Kind string `json:"kind"` // secret | private-name | ip | uuid
	File string `json:"file"`
	Line int    `json:"line"`
	What string `json:"what"`
}

var (
	ipv4Re  = regexp.MustCompile(`\b(?:(?:25[0-5]|2[0-4]\d|1?\d?\d)\.){3}(?:25[0-5]|2[0-4]\d|1?\d?\d)\b`)
	emailRe = regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9-]+(?:\.[A-Za-z0-9-]+)*\.[A-Za-z]{2,}`)
	uuidRe  = regexp.MustCompile(`(?i)\b[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\b`)
)

// ipAllowed skips addresses that are not infrastructure (loopback, unspecified, docs ranges).
func ipAllowed(ip string) bool {
	return ip == "0.0.0.0" || strings.HasPrefix(ip, "127.") || strings.HasPrefix(ip, "192.0.2.") ||
		strings.HasPrefix(ip, "198.51.100.") || strings.HasPrefix(ip, "203.0.113.") || ip == "255.255.255.255"
}

func loadPrivateNames(c Config) ([]*regexp.Regexp, []string, error) {
	b, err := os.ReadFile(filepath.Join(c.DataDir, "private_names.txt"))
	if err != nil {
		return nil, nil, fmt.Errorf("private_names.txt missing (run `bookharvest repos`): %w", err)
	}
	var res []*regexp.Regexp
	var names []string
	all := strings.Fields(string(b))
	// D4-excluded public repos are treated like private ones from here on.
	if d4, err := LoadD4(c); err == nil {
		all = append(all, d4.Excluded...)
	}
	for _, n := range all {
		// Whole word, case-insensitive; '-' and '_' count as word characters in repo names.
		res = append(res, regexp.MustCompile(`(?i)(^|[^A-Za-z0-9_-])`+regexp.QuoteMeta(n)+`($|[^A-Za-z0-9_-])`))
		names = append(names, n)
	}
	return res, names, nil
}

// Scrub runs step 5. It returns an error (stop) on any finding.
func Scrub(ctx context.Context, c Config) error {
	var findings []Finding
	// 1. Secrets in data/ via gitleaks (redacted report).
	report := filepath.Join(c.RunDir, "scrub-gitleaks.json")
	if _, err := exec.LookPath("gitleaks"); err != nil {
		return fmt.Errorf("gitleaks not installed (brew install gitleaks)")
	}
	_ = os.MkdirAll(c.RunDir, 0o755)
	for _, dir := range []string{c.DataDir, c.BookDir} {
		cmd := exec.CommandContext(ctx, "gitleaks", "dir", dir, "--no-banner", "--redact", "--config", "harvest/gitleaks.toml", "--log-level", "error",
			"--report-format", "json", "--report-path", report, "--exit-code", "0")
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("gitleaks: %w: %s", err, out)
		}
		var leaks []struct {
			File, RuleID string
			StartLine    int
		}
		if b, err := os.ReadFile(report); err == nil {
			_ = json.Unmarshal(b, &leaks)
		}
		for _, l := range leaks {
			if strings.HasSuffix(l.File, "private_names.txt") {
				continue
			}
			findings = append(findings, Finding{Kind: "secret", File: l.File, Line: l.StartLine, What: l.RuleID})
		}
	}
	// 2. Private repo names in data/ and book/; 3. IPs and UUIDs (tunnel/account ids) in book/.
	res, names, err := loadPrivateNames(c)
	if err != nil {
		return err
	}
	scanFile := func(p string, inBook bool) error {
		f, err := os.Open(p)
		if err != nil {
			return err
		}
		defer f.Close()
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 1<<20), 4<<20)
		ln := 0
		for sc.Scan() {
			ln++
			line := sc.Text()
			for i, re := range res {
				if re.MatchString(line) {
					findings = append(findings, Finding{Kind: "private-name", File: p, Line: ln, What: names[i]})
				}
			}
			if inBook {
				for _, ip := range ipv4Re.FindAllString(line, -1) {
					if !ipAllowed(ip) {
						findings = append(findings, Finding{Kind: "ip", File: p, Line: ln, What: ip})
					}
				}
				for _, id := range uuidRe.FindAllString(line, -1) {
					findings = append(findings, Finding{Kind: "uuid", File: p, Line: ln, What: id})
				}
			}
		}
		return nil
	}
	walk := func(root string, inBook bool) error {
		return filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				switch d.Name() {
				case "_book", ".quarto", "site_libs", "media", "inbox":
					return filepath.SkipDir
				}
				return nil
			}
			if d.Name() == "private_names.txt" || !isTextName(d.Name()) {
				return nil
			}
			return scanFile(p, inBook)
		})
	}
	if err := walk(c.DataDir, false); err != nil {
		return err
	}
	if err := walk(c.BookDir, true); err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(c.RunDir, "scrub.json"), findings); err != nil {
		return err
	}
	byKind := map[string]int{}
	for _, f := range findings {
		byKind[f.Kind]++
	}
	if len(findings) > 0 {
		slog.Error("scrub: findings (details in run/scrub.json)", "secret", byKind["secret"],
			"private_name", byKind["private-name"], "ip", byKind["ip"], "uuid", byKind["uuid"])
		return fmt.Errorf("scrub found %d problems", len(findings))
	}
	slog.Info("scrub clean")
	return nil
}

func isTextName(n string) bool {
	switch strings.ToLower(filepath.Ext(n)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".pdf", ".epub", ".mp4", ".mov", ".woff", ".woff2", ".ttf", ".zip":
		return false
	}
	return true
}

// Redacted replaces private repo names in collected text (D4: they must not exist for the book).
const Redacted = "‹soukromé›"

// Redactor returns a function that blanks private repo names. Public repos that mention
// a private one keep their text, minus the name; scrub then verifies nothing slipped through.
func Redactor(c Config) (func(string) string, error) {
	res, _, err := loadPrivateNames(c)
	if err != nil {
		return nil, err
	}
	return func(s string) string {
		// Public repo rules: no e-mail addresses and no non-trivial IPs in committed data.
		s = emailRe.ReplaceAllString(s, "‹e-mail›")
		s = ipv4Re.ReplaceAllStringFunc(s, func(ip string) string {
			if ipAllowed(ip) {
				return ip
			}
			return "‹ip›"
		})
		for _, re := range res {
			if re.MatchString(s) {
				s = re.ReplaceAllString(s, "${1}"+Redacted+"${2}")
			}
		}
		return s
	}, nil
}
