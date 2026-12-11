package harvest

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// extractVersion is part of the cache key; bump it when the output format changes.
const extractVersion = "3"

// Commit is one line of commits.jsonl.
type Commit struct {
	SHA       string   `json:"sha"`
	Date      string   `json:"date"` // author date, RFC 3339 with offset
	Who       string   `json:"who"`  // own | bot | other (names are not stored)
	Subject   string   `json:"subject"`
	Body      string   `json:"body,omitempty"`
	Files     int      `json:"files"`
	Add       int      `json:"add"`
	Del       int      `json:"del"`
	Stats     bool     `json:"stats"` // false: blobless clone, add/del unknown
	Dirs      []string `json:"dirs,omitempty"`
	CoAuthors []string `json:"coauthors,omitempty"`
	Release   bool     `json:"release,omitempty"` // touches release machinery
	paths     []string
}

type DocInfo struct {
	Path      string `json:"path"`
	Stored    string `json:"stored"`
	Bytes     int    `json:"bytes"`
	First     string `json:"first"`
	Last      string `json:"last"`
	Revisions int    `json:"revisions"`
}

type Asset struct {
	Path   string `json:"path"`
	Bytes  int64  `json:"bytes,omitempty"`
	Width  int    `json:"w,omitempty"`
	Height int    `json:"h,omitempty"`
	Kind   string `json:"kind"` // image | video | store | icon
}

type Signal struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	AtHead    bool   `json:"at_head"`
	FirstSeen string `json:"first_seen,omitempty"`
	Approx    bool   `json:"approx,omitempty"` // dep first_seen approximated by the file's creation
	Evidence  string `json:"evidence,omitempty"`
}

type Release struct {
	Tag        string `json:"tag"`
	Name       string `json:"name,omitempty"`
	Date       string `json:"date"`
	Prerelease bool   `json:"prerelease,omitempty"`
}

type DayCount struct {
	Day     string `json:"day"`
	Commits int    `json:"commits"`
}

type Milestones struct {
	FirstCommit  string     `json:"first_commit"`
	FirstSHA     string     `json:"first_sha"`
	LastCommit   string     `json:"last_commit"`
	Commits      int        `json:"commits"`
	CommitsInWin int        `json:"commits_in_window"` // own only
	OtherInWin   int        `json:"other_in_window"`   // other people (upstream, collaborators)
	BotInWin     int        `json:"bot_in_window"`
	FirstOwn     string     `json:"first_own_commit,omitempty"`
	Tags         []Release  `json:"tags,omitempty"`
	Releases     []Release  `json:"releases,omitempty"`
	FirstRelease string     `json:"first_release_commit,omitempty"`
	FirstRelSHA  string     `json:"first_release_sha,omitempty"`
	BusiestDays  []DayCount `json:"busiest_days"`
	Blobless     bool       `json:"blobless"`
	ClaudeCoauth int        `json:"claude_coauthored"`
}

var codeExt = map[string]bool{".go": true, ".dart": true, ".ts": true, ".tsx": true, ".js": true, ".jsx": true,
	".svelte": true, ".astro": true, ".py": true, ".rs": true, ".gd": true, ".cs": true, ".swift": true, ".kt": true,
	".java": true, ".lua": true, ".c": true, ".h": true, ".cpp": true, ".hpp": true, ".sh": true, ".sql": true,
	".html": true, ".css": true, ".scss": true, ".vue": true, ".rb": true, ".php": true, ".m": true, ".zig": true}

var imgExt = map[string]bool{".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true, ".svg": true}
var vidExt = map[string]bool{".mp4": true, ".mov": true, ".webm": true, ".m4v": true}

// Extract runs step 3 for every synced repo; repo@HEAD is the cache key.
func Extract(ctx context.Context, c Config, only string) error {
	repos, err := LoadRepos(c)
	if err != nil {
		return err
	}
	sm, err := LoadSync(c)
	if err != nil {
		return err
	}
	dets, err := LoadDetectors(c.Detectors)
	if err != nil {
		return err
	}
	redact, err := Redactor(c)
	if err != nil {
		return err
	}
	var mu sync.Mutex
	var done, cached, failed int
	forEach(repos, c.Workers, func(r Repo) {
		if only != "" && r.Name != only {
			return
		}
		cl, ok := sm[r.Name]
		if !ok {
			slog.Warn("extract: not synced", "repo", r.Name)
			return
		}
		hit, err := extractOne(ctx, c, r, cl, dets, redact)
		mu.Lock()
		defer mu.Unlock()
		switch {
		case err != nil:
			failed++
			slog.Warn("extract", "repo", r.Name, "err", err)
		case hit:
			cached++
		default:
			done++
			slog.Info("extract", "repo", r.Name)
		}
	})
	slog.Info("extract done", "extracted", done, "cached", cached, "failed", failed)
	if failed > 0 {
		return fmt.Errorf("%d repos failed", failed)
	}
	return nil
}

func extractOne(ctx context.Context, c Config, r Repo, cl Clone, dets []Detector, redact func(string) string) (cacheHit bool, err error) {
	headB, err := git(ctx, cl.Dir, "rev-parse", "--verify", "--quiet", cl.Ref)
	if err != nil {
		return false, fmt.Errorf("empty repo or missing ref %s", cl.Ref)
	}
	head := strings.TrimSpace(string(headB))
	key := extractVersion + " " + head
	out := c.RawDir(r.Name)
	if !c.Force {
		if b, err := os.ReadFile(filepath.Join(out, ".head")); err == nil && strings.TrimSpace(string(b)) == key {
			return true, nil
		}
	}
	if err := os.RemoveAll(out); err != nil {
		return false, err
	}
	if err := os.MkdirAll(filepath.Join(out, "docs"), 0o755); err != nil {
		return false, err
	}

	commits, err := readCommits(ctx, c, cl)
	if err != nil {
		return false, err
	}
	for i := range commits {
		commits[i].Subject = redact(commits[i].Subject)
		commits[i].Body = redact(commits[i].Body)
	}
	if err := writeCommits(filepath.Join(out, "commits.jsonl"), commits); err != nil {
		return false, err
	}
	tree, err := lsTree(ctx, cl)
	if err != nil {
		return false, err
	}
	if err := writeDocs(ctx, cl, tree, out, redact); err != nil {
		return false, err
	}
	if err := writeTree(ctx, cl, tree, out); err != nil {
		return false, err
	}
	added, err := addedFiles(ctx, cl)
	if err != nil {
		return false, err
	}
	if err := writeJSON(filepath.Join(out, "signals.json"), detect(ctx, cl, dets, tree, added)); err != nil {
		return false, err
	}
	if err := writeJSON(filepath.Join(out, "churn.json"), churn(commits, 30)); err != nil {
		return false, err
	}
	ms := milestones(ctx, c, r, cl, commits)
	if err := writeJSON(filepath.Join(out, "milestones.json"), ms); err != nil {
		return false, err
	}
	if err := writeJSON(filepath.Join(out, "meta.json"), r); err != nil {
		return false, err
	}
	return false, os.WriteFile(filepath.Join(out, ".head"), []byte(key+"\n"), 0o644)
}

// readCommits parses git log; numstat for full clones, --raw for blobless ones (no blob fetches).
func readCommits(ctx context.Context, c Config, cl Clone) ([]Commit, error) {
	args := []string{"log", cl.Ref, "--no-renames", "--format=%x1e%H%x1f%aI%x1f%an\x1d%ae%x1f%s%x1f%b%x1f"}
	if cl.Blobless {
		args = append(args, "--raw", "--no-abbrev")
	} else {
		args = append(args, "--numstat")
	}
	outB, err := git(ctx, cl.Dir, args...)
	if err != nil {
		return nil, err
	}
	return parseLog(string(outB), !cl.Blobless, c.AuthorKind), nil
}

func parseLog(s string, stats bool, kind func(name, email string) string) []Commit {
	var out []Commit
	for _, rec := range strings.Split(s, "\x1e") {
		if strings.TrimSpace(rec) == "" {
			continue
		}
		f := strings.SplitN(rec, "\x1f", 6)
		if len(f) < 6 {
			continue
		}
		name, email, _ := strings.Cut(f[2], "\x1d")
		cm := Commit{SHA: f[0], Date: f[1], Who: kind(name, email), Subject: f[3], Stats: stats}
		body := strings.TrimSpace(f[4])
		var kept []string
		for _, line := range strings.Split(body, "\n") {
			l := strings.TrimSpace(line)
			low := strings.ToLower(l)
			if strings.HasPrefix(low, "co-authored-by:") {
				// keep the name only; e-mail addresses never leave the clone
				ca, _, _ := strings.Cut(strings.TrimSpace(l[len("co-authored-by:"):]), "<")
				cm.CoAuthors = append(cm.CoAuthors, strings.TrimSpace(ca))
				continue
			}
			if strings.HasPrefix(low, "claude-session:") || strings.HasPrefix(low, "signed-off-by:") {
				continue
			}
			kept = append(kept, line)
		}
		cm.Body = truncRunes(strings.TrimSpace(strings.Join(kept, "\n")), 300)
		dirs := map[string]bool{}
		for _, line := range strings.Split(f[5], "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			var p string
			if strings.HasPrefix(line, ":") { // raw: ":100644 100644 a b M\tpath"
				if i := strings.IndexByte(line, '\t'); i >= 0 {
					p = line[i+1:]
				}
			} else { // numstat: "add\tdel\tpath"
				parts := strings.SplitN(line, "\t", 3)
				if len(parts) != 3 {
					continue
				}
				a, _ := strconv.Atoi(parts[0])
				d, _ := strconv.Atoi(parts[1])
				cm.Add += a
				cm.Del += d
				p = parts[2]
			}
			if p == "" {
				continue
			}
			cm.Files++
			cm.paths = append(cm.paths, p)
			if i := strings.IndexByte(p, '/'); i > 0 {
				dirs[p[:i]] = true
			} else {
				dirs["."] = true
			}
			if isReleasePath(p) {
				cm.Release = true
			}
		}
		for d := range dirs {
			cm.Dirs = append(cm.Dirs, d)
		}
		sort.Strings(cm.Dirs)
		out = append(out, cm)
	}
	return out
}

func isReleasePath(p string) bool {
	low := strings.ToLower(p)
	return strings.HasPrefix(low, "fastlane/") || strings.Contains(low, "/fastlane/") ||
		(strings.HasPrefix(low, ".github/workflows/") && (strings.Contains(low, "release") || strings.Contains(low, "deploy") || strings.Contains(low, "store"))) ||
		strings.HasSuffix(low, "exportoptions.plist") || low == "codemagic.yaml"
}

func writeCommits(p string, cs []Commit) error {
	f, err := os.Create(p)
	if err != nil {
		return err
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	for _, c := range cs {
		if err := enc.Encode(c); err != nil {
			return err
		}
	}
	return w.Flush()
}

func ReadCommits(p string) ([]Commit, error) {
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []Commit
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		var c Commit
		if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
			return nil, fmt.Errorf("%s: %w", p, err)
		}
		out = append(out, c)
	}
	return out, sc.Err()
}

type treeEntry struct {
	Path string
	SHA  string
	Size int64 // -1 when unknown (blobless)
}

func lsTree(ctx context.Context, cl Clone) ([]treeEntry, error) {
	args := []string{"ls-tree", "-r", cl.Ref}
	if !cl.Blobless {
		args = []string{"ls-tree", "-r", "-l", cl.Ref}
	}
	b, err := git(ctx, cl.Dir, args...)
	if err != nil {
		return nil, err
	}
	var out []treeEntry
	for _, line := range strings.Split(string(b), "\n") {
		i := strings.IndexByte(line, '\t')
		if i < 0 {
			continue
		}
		meta := strings.Fields(line[:i])
		if len(meta) < 3 || meta[1] != "blob" {
			continue
		}
		e := treeEntry{Path: line[i+1:], SHA: meta[2], Size: -1}
		if len(meta) >= 4 {
			e.Size, _ = strconv.ParseInt(meta[3], 10, 64)
		}
		out = append(out, e)
	}
	return out, nil
}

func isDoc(p string) bool {
	if skipPath(p) {
		return false
	}
	base := path.Base(p)
	up := strings.ToUpper(base)
	depth := strings.Count(p, "/")
	switch {
	case depth == 0 && (strings.HasPrefix(up, "README") || strings.HasPrefix(up, "CHANGELOG")):
		return true
	case strings.HasSuffix(up, "_PLAN.MD"):
		return true
	case base == "CLAUDE.md" && depth <= 2:
		return true
	case depth == 1 && strings.HasPrefix(p, "docs/") && strings.HasSuffix(strings.ToLower(p), ".md"):
		return true
	}
	return false
}

const maxDocs, maxDocBytes = 40, 200 << 10

func writeDocs(ctx context.Context, cl Clone, tree []treeEntry, out string, redact func(string) string) error {
	var docs []DocInfo
	for _, e := range tree {
		if !isDoc(e.Path) || len(docs) >= maxDocs {
			continue
		}
		content, err := git(ctx, cl.Dir, "cat-file", "-p", e.SHA)
		if err != nil {
			slog.Warn("doc", "path", e.Path, "err", err)
			continue
		}
		if len(content) > maxDocBytes {
			content = content[:maxDocBytes]
		}
		content = []byte(redact(string(content)))
		stored := strings.ReplaceAll(e.Path, "/", "__")
		if err := os.WriteFile(filepath.Join(out, "docs", stored), content, 0o644); err != nil {
			return err
		}
		d := DocInfo{Path: e.Path, Stored: "docs/" + stored, Bytes: len(content)}
		if hist, err := git(ctx, cl.Dir, "log", "--format=%aI", cl.Ref, "--", e.Path); err == nil {
			dates := strings.Fields(string(hist))
			d.Revisions = len(dates)
			if len(dates) > 0 {
				d.Last, d.First = dates[0], dates[len(dates)-1]
			}
		}
		docs = append(docs, d)
	}
	return writeJSON(filepath.Join(out, "docs.json"), docs)
}

// catBatch reads many blobs through one `git cat-file --batch` process.
func catBatch(ctx context.Context, dir string, shas []string, fn func(sha string, data []byte)) error {
	if len(shas) == 0 {
		return nil
	}
	cmd := exec.CommandContext(ctx, "git", "cat-file", "--batch")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	cmd.Stdin = strings.NewReader(strings.Join(shas, "\n") + "\n")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	rd := bufio.NewReaderSize(stdout, 1<<16)
	for range shas {
		hdr, err := rd.ReadString('\n')
		if err != nil {
			break
		}
		f := strings.Fields(hdr)
		if len(f) < 3 { // "<sha> missing"
			continue
		}
		n, _ := strconv.Atoi(f[2])
		buf := make([]byte, n+1)
		if _, err := io.ReadFull(rd, buf); err != nil {
			break
		}
		fn(f[0], buf[:n])
	}
	return cmd.Wait()
}

func writeTree(ctx context.Context, cl Clone, tree []treeEntry, out string) error {
	// tree.txt: directories down to depth 3 with file counts.
	dirCount := map[string]int{}
	extFiles := map[string]int{}
	extLines := map[string]int{}
	var assets []Asset
	var dimSHAs []string
	assetIdx := map[string][]int{}
	var codeSHAs []string
	codeOf := map[string]string{}
	for _, e := range tree {
		parts := strings.Split(e.Path, "/")
		for d := 1; d <= 3 && d < len(parts); d++ {
			dirCount[strings.Join(parts[:d], "/")+"/"]++
		}
		ext := strings.ToLower(path.Ext(e.Path))
		if ext != "" {
			extFiles[ext]++
		}
		if skipPath(e.Path) {
			continue
		}
		if codeExt[ext] && !cl.Blobless && e.Size > 0 && e.Size < 512<<10 {
			codeSHAs = append(codeSHAs, e.SHA)
			codeOf[e.SHA] = ext
		}
		if imgExt[ext] || vidExt[ext] {
			a := Asset{Path: e.Path, Kind: "image"}
			if e.Size >= 0 {
				a.Bytes = e.Size
			}
			low := strings.ToLower(e.Path)
			switch {
			case vidExt[ext]:
				a.Kind = "video"
			case strings.Contains(low, "fastlane/") || strings.Contains(low, "screenshot") || strings.Contains(low, "store"):
				a.Kind = "store"
			case strings.Contains(low, "icon") || strings.Contains(low, "appicon") || strings.Contains(low, "ic_launcher"):
				a.Kind = "icon"
			}
			assets = append(assets, a)
			if !cl.Blobless && (a.Kind == "store" || a.Kind == "icon") && ext != ".svg" && ext != ".webp" && e.Size < 8<<20 {
				dimSHAs = append(dimSHAs, e.SHA)
				assetIdx[e.SHA] = append(assetIdx[e.SHA], len(assets)-1)
			}
		}
	}
	// Line counts (full clones only).
	seen := map[string]bool{}
	var uniq []string
	for _, s := range codeSHAs {
		if !seen[s] {
			seen[s] = true
			uniq = append(uniq, s)
		}
	}
	lineCount := map[string]int{}
	if err := catBatch(ctx, cl.Dir, uniq, func(sha string, data []byte) { lineCount[sha] = bytes.Count(data, []byte{'\n'}) }); err != nil {
		slog.Warn("loc", "dir", cl.Dir, "err", err)
	}
	for _, s := range codeSHAs {
		extLines[codeOf[s]] += lineCount[s]
	}
	// Image dimensions for store screenshots and icons.
	seen = map[string]bool{}
	uniq = uniq[:0]
	for _, s := range dimSHAs {
		if !seen[s] {
			seen[s] = true
			uniq = append(uniq, s)
		}
	}
	_ = catBatch(ctx, cl.Dir, uniq, func(sha string, data []byte) {
		if cfg, _, err := image.DecodeConfig(bytes.NewReader(data)); err == nil {
			for _, i := range assetIdx[sha] {
				assets[i].Width, assets[i].Height = cfg.Width, cfg.Height
			}
		}
	})
	if err := writeJSON(filepath.Join(out, "assets.json"), assets); err != nil {
		return err
	}

	var b strings.Builder
	fmt.Fprintf(&b, "# files: %d\n", len(tree))
	dirs := make([]string, 0, len(dirCount))
	for d := range dirCount {
		dirs = append(dirs, d)
	}
	sort.Strings(dirs)
	for _, d := range dirs {
		fmt.Fprintf(&b, "%s%s (%d)\n", strings.Repeat("  ", strings.Count(d, "/")-1), d, dirCount[d])
	}
	b.WriteString("\n# extensions: files, lines (lines only in full clones)\n")
	exts := make([]string, 0, len(extFiles))
	for e := range extFiles {
		exts = append(exts, e)
	}
	sort.Slice(exts, func(i, j int) bool { return extFiles[exts[i]] > extFiles[exts[j]] })
	for _, e := range exts {
		fmt.Fprintf(&b, "%s\t%d\t%d\n", e, extFiles[e], extLines[e])
	}
	return os.WriteFile(filepath.Join(out, "tree.txt"), []byte(b.String()), 0o644)
}

type addition struct {
	Date  string
	Paths []string
}

// addedFiles lists files added by each commit, oldest first (trees only, no blobs).
func addedFiles(ctx context.Context, cl Clone) ([]addition, error) {
	b, err := git(ctx, cl.Dir, "log", cl.Ref, "--reverse", "--no-renames", "--diff-filter=A", "--name-only", "--format=%x1e%aI")
	if err != nil {
		return nil, err
	}
	var out []addition
	for _, rec := range strings.Split(string(b), "\x1e") {
		lines := strings.Split(strings.TrimSpace(rec), "\n")
		if len(lines) == 0 || lines[0] == "" {
			continue
		}
		a := addition{Date: lines[0]}
		for _, l := range lines[1:] {
			if l = strings.TrimSpace(l); l != "" && !skipPath(l) {
				a.Paths = append(a.Paths, l)
			}
		}
		out = append(out, a)
	}
	return out, nil
}

func detect(ctx context.Context, cl Clone, dets []Detector, tree []treeEntry, added []addition) []Signal {
	var out []Signal
	for _, d := range dets {
		s := Signal{ID: d.ID, Label: d.Label}
		pattern := d.Path
		if d.Dep != nil {
			pattern = d.Dep.File
		}
		var matches []treeEntry
		for _, e := range tree {
			if !skipPath(e.Path) && MatchPath(pattern, e.Path) {
				matches = append(matches, e)
			}
		}
		firstAdded := func() (string, string) {
			for _, a := range added {
				for _, p := range a.Paths {
					if MatchPath(pattern, p) {
						return a.Date, p
					}
				}
			}
			return "", ""
		}
		if d.Dep == nil {
			s.AtHead = len(matches) > 0
			s.FirstSeen, s.Evidence = firstAdded()
			if !s.AtHead && s.FirstSeen == "" {
				continue
			}
			if s.AtHead {
				s.Evidence = matches[0].Path
			}
			out = append(out, s)
			continue
		}
		var hit []string
		for _, m := range matches {
			if len(hit) >= 1 {
				break
			}
			if b, err := git(ctx, cl.Dir, "cat-file", "-p", m.SHA); err == nil && bytes.Contains(b, []byte(d.Dep.Contains)) {
				hit = append(hit, m.Path)
			}
		}
		if len(hit) == 0 {
			continue
		}
		s.AtHead, s.Evidence = true, hit[0]
		if cl.Blobless {
			s.FirstSeen, _ = firstAdded()
			s.Approx = true
		} else if b, err := git(ctx, cl.Dir, "log", cl.Ref, "--reverse", "--format=%aI", "-S"+d.Dep.Contains, "--", hit[0]); err == nil {
			if f := strings.Fields(string(b)); len(f) > 0 {
				s.FirstSeen = f[0]
			}
		}
		out = append(out, s)
	}
	return out
}

func milestones(ctx context.Context, c Config, r Repo, cl Clone, commits []Commit) Milestones {
	ms := Milestones{Commits: len(commits), Blobless: cl.Blobless}
	days := map[string]int{}
	for i := len(commits) - 1; i >= 0; i-- { // oldest first
		cm := commits[i]
		t, err := time.Parse(time.RFC3339, cm.Date)
		if err == nil && c.InRange(t) {
			switch cm.Who {
			case "other":
				ms.OtherInWin++
			case "bot":
				ms.BotInWin++
			default:
				ms.CommitsInWin++
			}
		}
		if cm.Who == "own" && ms.FirstOwn == "" {
			ms.FirstOwn = cm.Date
		}
		if ms.FirstCommit == "" {
			ms.FirstCommit, ms.FirstSHA = cm.Date, cm.SHA
		}
		if cm.Release && ms.FirstRelease == "" {
			ms.FirstRelease, ms.FirstRelSHA = cm.Date, cm.SHA
		}
		for _, a := range cm.CoAuthors {
			if strings.Contains(strings.ToLower(a), "claude") || strings.Contains(strings.ToLower(a), "anthropic") {
				ms.ClaudeCoauth++
				break
			}
		}
		if len(cm.Date) >= 10 {
			days[cm.Date[:10]]++
		}
	}
	if len(commits) > 0 {
		ms.LastCommit = commits[0].Date
	}
	for d, n := range days {
		ms.BusiestDays = append(ms.BusiestDays, DayCount{d, n})
	}
	sort.Slice(ms.BusiestDays, func(i, j int) bool {
		if ms.BusiestDays[i].Commits != ms.BusiestDays[j].Commits {
			return ms.BusiestDays[i].Commits > ms.BusiestDays[j].Commits
		}
		return ms.BusiestDays[i].Day < ms.BusiestDays[j].Day
	})
	if len(ms.BusiestDays) > 5 {
		ms.BusiestDays = ms.BusiestDays[:5]
	}
	if b, err := git(ctx, cl.Dir, "for-each-ref", "refs/tags", "--sort=creatordate", "--format=%(refname:short)%09%(creatordate:iso-strict)"); err == nil {
		for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
			if f := strings.SplitN(l, "\t", 2); len(f) == 2 {
				ms.Tags = append(ms.Tags, Release{Tag: f[0], Date: f[1]})
			}
		}
	}
	if b, err := run(ctx, ".", "gh", "release", "list", "-R", c.Owner+"/"+r.Name, "--limit", "100",
		"--json", "tagName,name,publishedAt,isPrerelease,isDraft"); err == nil {
		var rels []struct {
			TagName, Name, PublishedAt string
			IsPrerelease, IsDraft      bool
		}
		if json.Unmarshal(b, &rels) == nil {
			for _, x := range rels {
				if !x.IsDraft {
					ms.Releases = append(ms.Releases, Release{Tag: x.TagName, Name: x.Name, Date: x.PublishedAt, Prerelease: x.IsPrerelease})
				}
			}
			sort.Slice(ms.Releases, func(i, j int) bool { return ms.Releases[i].Date < ms.Releases[j].Date })
		}
	} else {
		slog.Warn("releases", "repo", r.Name, "err", err)
	}
	return ms
}

// FileChurn counts how many commits touched a file (works for blobless clones too).
type FileChurn struct {
	Path    string `json:"path"`
	Touches int    `json:"touches"`
}

func churn(commits []Commit, n int) []FileChurn {
	cnt := map[string]int{}
	for _, c := range commits {
		for _, p := range c.paths {
			if !skipPath(p) {
				cnt[p]++
			}
		}
	}
	out := make([]FileChurn, 0, len(cnt))
	for p, k := range cnt {
		out = append(out, FileChurn{p, k})
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Touches > out[j].Touches || (out[i].Touches == out[j].Touches && out[i].Path < out[j].Path)
	})
	if len(out) > n {
		out = out[:n]
	}
	return out
}
