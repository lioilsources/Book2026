package harvest

import (
	"archive/zip"
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Event is the normalized shape of every account source (KNIHA_PLAN §6.3).
type Event struct {
	ID      string  `json:"id"`
	TS      string  `json:"ts"`
	Source  string  `json:"source"`
	Kind    string  `json:"kind"`
	Title   string  `json:"title"`
	Text    string  `json:"text"` // ≤ 500 runes
	URL     string  `json:"url"`
	Media   *string `json:"media"`
	Project *string `json:"project"`
	Privacy string  `json:"privacy"`
}

// IngestStats says what an adapter left out; dropped text is never stored.
type IngestStats struct {
	Events     int            `json:"events"`
	Linked     int            `json:"linked"`
	OutOfRange int            `json:"out_of_range"`
	Empty      int            `json:"empty"`       // attachment or mention only
	Private    int            `json:"private"`     // mentions a private repo: dropped (D4)
	ThirdParty int            `json:"third_party"` // in range, counted only (D11)
	ByProject  map[string]int `json:"by_project"`
}

// Ingest converts data/inbox/<source>/ to data/events/<source>.jsonl.
func Ingest(c Config, source string) error {
	adapters := map[string]func(Config, *Linker, *IngestStats) ([]Event, error){
		"claude-chat": claudeChatEvents,
		"discord":     discordEvents,
	}
	adapter, ok := adapters[source]
	if !ok {
		return fmt.Errorf("unknown source %q", source)
	}
	repos, err := LoadRepos(c)
	if err != nil {
		return err
	}
	link, err := NewLinker(repos, "harvest/aliases.yaml")
	if err != nil {
		return err
	}
	st := &IngestStats{ByProject: map[string]int{}}
	evs, err := adapter(c, link, st)
	if err != nil {
		return err
	}
	evs, err = cleanEvents(c, evs, st)
	if err != nil {
		return err
	}
	dir := filepath.Join(c.DataDir, "events")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.Create(filepath.Join(dir, source+".jsonl"))
	if err != nil {
		return err
	}
	w := bufio.NewWriter(f)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	for _, e := range evs {
		if err := enc.Encode(e); err != nil {
			f.Close()
			return err
		}
	}
	if err := w.Flush(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	slog.Info("ingest", "source", source, "events", st.Events, "linked", st.Linked, "third_party", st.ThirdParty,
		"private", st.Private, "empty", st.Empty, "out_of_range", st.OutOfRange)
	return writeJSON(filepath.Join(c.RunDir, "ingest-"+source+".json"), st)
}

// cleanEvents drops events naming private repos, redacts the rest, truncates and sorts.
func cleanEvents(c Config, evs []Event, st *IngestStats) ([]Event, error) {
	private, _, err := loadPrivateNames(c)
	if err != nil {
		return nil, err
	}
	redact, err := Redactor(c)
	if err != nil {
		return nil, err
	}
	out := []Event{}
next:
	for _, e := range evs {
		for _, re := range private {
			if re.MatchString(e.Title + "\n" + e.Text) {
				st.Private++
				continue next
			}
		}
		e.Title = redact(e.Title)
		e.Text = truncRunes(redact(e.Text), 500)
		if e.Project != nil {
			st.Linked++
			st.ByProject[*e.Project]++
		}
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].TS != out[j].TS {
			return out[i].TS < out[j].TS
		}
		return out[i].ID < out[j].ID
	})
	st.Events = len(out)
	return out, nil
}

// Linker assigns a project by repo name or by the aliases of the memory export.
type Linker struct {
	terms []linkTerm // longest first
}

type linkTerm struct {
	re   *regexp.Regexp
	n    int
	repo string
}

func normName(s string) string {
	return strings.Map(func(r rune) rune {
		if strings.ContainsRune("-_ .", r) {
			return -1
		}
		return r
	}, strings.ToLower(s))
}

// NewLinker uses an alias entry only when its name or one alias is a known repo.
func NewLinker(repos []Repo, aliasFile string) (*Linker, error) {
	var entries []struct {
		Name    string   `yaml:"name"`
		Aliases []string `yaml:"aliases"`
	}
	b, err := os.ReadFile(aliasFile)
	if err != nil {
		return nil, err
	}
	if err := yaml.Unmarshal(b, &entries); err != nil {
		return nil, fmt.Errorf("%s: %w", aliasFile, err)
	}
	known := map[string]string{}
	owners := map[string]map[string]bool{} // term -> repos claiming it
	add := func(term, repo string) {
		term = strings.ToLower(strings.TrimSpace(term))
		if len([]rune(term)) < 3 {
			return
		}
		if owners[term] == nil {
			owners[term] = map[string]bool{}
		}
		owners[term][repo] = true
	}
	for _, r := range repos {
		known[normName(r.Name)] = r.Name
		add(r.Name, r.Name)
	}
	for _, e := range entries {
		hits := map[string]bool{}
		for _, n := range append([]string{e.Name}, e.Aliases...) {
			if r, ok := known[normName(path.Base(n))]; ok {
				hits[r] = true
			}
		}
		if len(hits) != 1 {
			continue // no repo, or an area that spans several
		}
		for r := range hits {
			for _, a := range append([]string{path.Base(e.Name)}, e.Aliases...) {
				if _, isRepo := known[normName(a)]; !isRepo {
					add(a, r)
				}
			}
		}
	}
	l := &Linker{}
	for term, rs := range owners {
		if len(rs) != 1 {
			continue
		}
		for r := range rs {
			l.terms = append(l.terms, linkTerm{
				re: regexp.MustCompile(`(?i)(^|[^\pL\pN_-])` + regexp.QuoteMeta(term) + `($|[^\pL\pN_-])`),
				n:  len([]rune(term)), repo: r})
		}
	}
	sort.Slice(l.terms, func(i, j int) bool {
		if l.terms[i].n != l.terms[j].n {
			return l.terms[i].n > l.terms[j].n
		}
		return l.terms[i].repo < l.terms[j].repo
	})
	return l, nil
}

// Link returns the repo when exactly one project is named, else nil.
func (l *Linker) Link(text string) *string {
	found := ""
	for _, t := range l.terms {
		if t.repo == found || !t.re.MatchString(text) {
			continue
		}
		if found != "" {
			return nil
		}
		found = t.repo
	}
	if found == "" {
		return nil
	}
	return &found
}

// discordGuild is Ol1n's own server; anything else in the package is only counted.
const discordGuild = "Ol1n.dev"

var (
	discordMention = regexp.MustCompile(`<(?:@[!&]?|#|/[^:>]+:)\d+>`)
	discordEmoji   = regexp.MustCompile(`<a?(:\w+:)\d+>`)
)

// discordEvents reads the official data package (it holds only the owner's own messages).
func discordEvents(c Config, link *Linker, st *IngestStats) ([]Event, error) {
	zr, err := zip.OpenReader(filepath.Join(c.DataDir, "inbox", "discord", "package.zip"))
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	files := map[string]*zip.File{}
	for _, f := range zr.File {
		files[f.Name] = f
	}
	var evs []Event
	for name, f := range files {
		dir, base := path.Split(name)
		if base != "channel.json" {
			continue
		}
		mf := files[dir+"messages.json"]
		if mf == nil {
			continue
		}
		var ch struct {
			ID, Name string
			Guild    struct{ ID, Name string }
		}
		if err := readZipJSON(f, &ch); err != nil {
			return nil, err
		}
		var msgs []struct {
			ID          json.Number
			Timestamp   string
			Contents    string
			Attachments string
		}
		if err := readZipJSON(mf, &msgs); err != nil {
			return nil, err
		}
		for _, m := range msgs {
			ts, err := time.Parse("2006-01-02 15:04:05", m.Timestamp) // UTC
			if err != nil {
				return nil, fmt.Errorf("%s: %w", mf.Name, err)
			}
			if !c.InRange(ts) {
				st.OutOfRange++
				continue
			}
			if ch.Guild.Name != discordGuild {
				st.ThirdParty++
				continue
			}
			text := discordEmoji.ReplaceAllString(m.Contents, "$1")
			text = strings.TrimSpace(discordMention.ReplaceAllString(text, ""))
			if text == "" {
				st.Empty++
				continue
			}
			kind := "note"
			if ch.Name == "announcements" {
				kind = "post"
			}
			evs = append(evs, Event{
				ID: "discord:" + m.ID.String(), TS: ts.Format(time.RFC3339), Source: "discord", Kind: kind,
				Title: "#" + ch.Name, Text: text, Project: link.Link(text), Privacy: "own",
				URL: fmt.Sprintf("https://discord.com/channels/%s/%s/%s", ch.Guild.ID, ch.ID, m.ID),
			})
		}
	}
	return evs, nil
}

// claudeChatEvents takes the date, name and first own prompt of each conversation.
// Model answers, summaries and attachments are never read into an event.
func claudeChatEvents(c Config, link *Linker, st *IngestStats) ([]Event, error) {
	name := filepath.Join(c.DataDir, "inbox", "claude-chat", "conversations.json")
	b, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}
	var convs []struct {
		UUID      string `json:"uuid"`
		Name      string `json:"name"`
		CreatedAt string `json:"created_at"`
		Messages  []struct {
			Sender string `json:"sender"`
			Text   string `json:"text"`
		} `json:"chat_messages"`
	}
	if err := json.Unmarshal(b, &convs); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	var evs []Event
	for _, v := range convs {
		ts, err := parseTime(v.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("%s: %s: %w", name, v.UUID, err)
		}
		if !c.InRange(ts) {
			st.OutOfRange++
			continue
		}
		prompt := ""
		for _, m := range v.Messages {
			if m.Sender == "human" {
				prompt = strings.TrimSpace(m.Text)
				break
			}
		}
		title := strings.TrimSpace(v.Name)
		if title == "" && prompt == "" {
			st.Empty++
			continue
		}
		evs = append(evs, Event{
			ID: "claude-chat:" + v.UUID, TS: ts.UTC().Format(time.RFC3339), Source: "claude-chat", Kind: "note",
			Title: title, Text: prompt, Project: link.Link(title + "\n" + prompt), Privacy: "own",
			URL: "https://claude.ai/chat/" + v.UUID,
		})
	}
	return evs, nil
}

func readZipJSON(f *zip.File, v any) error {
	r, err := f.Open()
	if err != nil {
		return err
	}
	defer r.Close()
	b, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, v); err != nil {
		return fmt.Errorf("%s: %w", f.Name, err)
	}
	return nil
}
