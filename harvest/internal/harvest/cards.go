package harvest

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Tier 1 (KNIHA_PLAN §6.4): one repo card per call, from bundle.md only.

// CardPrompt is the system prompt from the plan, verbatim, plus the output language.
const CardPrompt = `Jsi archivář. Z podkladů o jednom git repozitáři vyplň kartu přesně podle schématu.
Používej jen to, co je v podkladech. Každá událost musí mít sha a datum z commitů.
Citáty jsou doslovné commit zprávy. Motivace nevymýšlej: co z podkladů neplyne,
dej null a přidej otázku do open_questions. Výstup: pouze JSON.
Texty piš česky. sha opiš z podkladů (10 znaků stačí), datum ve tvaru RRRR-MM-DD.`

type Beat struct {
	Date           string `json:"date"`
	SHA            string `json:"sha"`
	What           string `json:"what"`
	WhyInteresting string `json:"why_interesting"`
}

type Fail struct {
	Date string `json:"date"`
	SHA  string `json:"sha"`
	What string `json:"what"`
}

type Card struct {
	Repo     string `json:"repo"`
	OneLiner string `json:"one_liner"`
	KidLiner string `json:"kid_liner"`
	Category string `json:"category"`
	Status   string `json:"status"`
	Period   struct {
		First       string `json:"first"`
		Last        string `json:"last"`
		ActiveWeeks int    `json:"active_weeks"`
	} `json:"period"`
	Stack       []string `json:"stack"`
	Beats       []Beat   `json:"beats"`
	Skills      []string `json:"skills"`
	ToolkitUsed []string `json:"toolkit_used"`
	ToolkitBorn []string `json:"toolkit_born"`
	Fails       []Fail   `json:"fails"`
	Playable    struct {
		Kind string  `json:"kind"`
		Hint *string `json:"hint"`
	} `json:"playable"`
	SnippetCandidates []struct {
		Path string `json:"path"`
		Why  string `json:"why"`
	} `json:"snippet_candidates"`
	Quotes        []string  `json:"quotes"`
	Related       []string  `json:"related"`
	OpenQuestions []string  `json:"open_questions"`
	Confidence    float64   `json:"confidence"`
	Meta          *CardMeta `json:"_meta,omitempty"`
}

type CardMeta struct {
	Backend      string   `json:"backend"`
	Model        string   `json:"model"`
	BundleSHA256 string   `json:"bundle_sha256"`
	Created      string   `json:"created"`
	Attempts     int      `json:"attempts"`
	InTokens     int      `json:"in_tokens"`
	OutTokens    int      `json:"out_tokens"`
	Seconds      float64  `json:"seconds"`
	Errors       []string `json:"errors,omitempty"` // last validation errors (failed cards only)
	EscalatedTo  string   `json:"escalated_to,omitempty"`
}

var statSuffix = regexp.MustCompile(`\s*\((?:\+\d+ [−-]\d+|\d+ soubor\S*)\)$`)

var (
	categories = []string{"hra", "appka", "nástroj", "infra", "web", "experiment", "obsah"}
	statuses   = []string{"nápad", "prototyp", "hratelné", "v obchodě", "v provozu", "uspané"}
	playKinds  = []string{"web", "store", "video", "none"}
)

// CardSchema is the JSON schema sent to backends that enforce it (vLLM xgrammar).
func CardSchema() map[string]any {
	str := map[string]any{"type": "string"}
	strArr := map[string]any{"type": "array", "items": str}
	enum := func(v []string) map[string]any { return map[string]any{"type": "string", "enum": v} }
	obj := func(props map[string]any, req ...string) map[string]any {
		return map[string]any{"type": "object", "properties": props, "required": req, "additionalProperties": false}
	}
	beat := obj(map[string]any{"date": str, "sha": str, "what": str, "why_interesting": str}, "date", "sha", "what", "why_interesting")
	fail := obj(map[string]any{"date": str, "sha": str, "what": str}, "date", "sha", "what")
	snip := obj(map[string]any{"path": str, "why": str}, "path", "why")
	return obj(map[string]any{
		"repo": str, "one_liner": str, "kid_liner": str,
		"category": enum(categories), "status": enum(statuses),
		"period": obj(map[string]any{"first": str, "last": str, "active_weeks": map[string]any{"type": "integer"}}, "first", "last", "active_weeks"),
		"stack":  strArr,
		"beats":  map[string]any{"type": "array", "items": beat, "minItems": 3, "maxItems": 6},
		"skills": strArr, "toolkit_used": strArr, "toolkit_born": strArr,
		"fails":              map[string]any{"type": "array", "items": fail, "maxItems": 3},
		"playable":           obj(map[string]any{"kind": enum(playKinds), "hint": map[string]any{"type": []string{"string", "null"}}}, "kind", "hint"),
		"snippet_candidates": map[string]any{"type": "array", "items": snip, "maxItems": 3},
		"quotes":             map[string]any{"type": "array", "items": str, "maxItems": 3},
		"related":            strArr, "open_questions": strArr,
		"confidence": map[string]any{"type": "number", "minimum": 0, "maximum": 1},
	}, "repo", "one_liner", "kid_liner", "category", "status", "period", "stack", "beats", "skills",
		"toolkit_used", "toolkit_born", "fails", "playable", "snippet_candidates", "quotes", "related",
		"open_questions", "confidence")
}

// schemaHint is the human-readable schema for backends without enforcement (claude-cli).
const schemaHint = `Schéma (JSON):
{"repo":"","one_liner":"≤ 20 slov pro dospělého","kid_liner":"≤ 20 slov pro 9leté dítě",
 "category":"hra|appka|nástroj|infra|web|experiment|obsah",
 "status":"nápad|prototyp|hratelné|v obchodě|v provozu|uspané",
 "period":{"first":"RRRR-MM-DD","last":"RRRR-MM-DD","active_weeks":0},
 "stack":[],
 "beats":[{"date":"","sha":"","what":"","why_interesting":""}],
 "skills":[],"toolkit_used":[],"toolkit_born":[],
 "fails":[{"date":"","sha":"","what":""}],
 "playable":{"kind":"web|store|video|none","hint":null},
 "snippet_candidates":[{"path":"","why":""}],
 "quotes":[],"related":[],"open_questions":[],"confidence":0.0}
Limity: beats 3–6, fails ≤ 3, snippet_candidates ≤ 3, quotes ≤ 3.`

// Request is one structured-output call.
type Request struct {
	System     string
	User       string
	SchemaName string
	Schema     map[string]any // enforced by litellm (xgrammar)
	SchemaHint string         // appended to the prompt for claude-cli
	MaxTokens  int
}

// Backend turns a request into JSON text.
type Backend interface {
	Name() string
	Model() string
	Complete(ctx context.Context, req Request) (text string, in, out int, err error)
}

func cardRequest(user string) Request {
	return Request{System: CardPrompt, User: user, SchemaName: "card", Schema: CardSchema(), SchemaHint: schemaHint, MaxTokens: 3000}
}

// LiteLLM talks to the OpenAI-compatible gateway on SPARK.
type LiteLLM struct {
	BaseURL, APIKey, ModelName string
	HTTP                       *http.Client
}

func (l *LiteLLM) Name() string  { return "litellm" }
func (l *LiteLLM) Model() string { return l.ModelName }

func (l *LiteLLM) Complete(ctx context.Context, rq Request) (string, int, int, error) {
	body := map[string]any{
		"model":       l.ModelName,
		"temperature": 0,
		"max_tokens":  rq.MaxTokens,
		"messages": []map[string]string{
			{"role": "system", "content": rq.System},
			{"role": "user", "content": rq.User},
		},
		// Qwen3: thinking would go to reasoning_content; keep content pure JSON (Webtoon PLAN-local-llm).
		"chat_template_kwargs": map[string]any{"enable_thinking": false},
	}
	if rq.Schema != nil { // plain-text requests (translations) send no schema
		body["response_format"] = map[string]any{"type": "json_schema", "json_schema": map[string]any{"name": rq.SchemaName, "schema": rq.Schema, "strict": true}}
	}
	b, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, "POST", strings.TrimRight(l.BaseURL, "/")+"/chat/completions", bytes.NewReader(b))
	if err != nil {
		return "", 0, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	if l.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+l.APIKey)
	}
	resp, err := l.HTTP.Do(req)
	if err != nil {
		return "", 0, 0, err
	}
	defer resp.Body.Close()
	rb, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return "", 0, 0, fmt.Errorf("litellm %d: %s", resp.StatusCode, truncRunes(string(rb), 300))
	}
	var r struct {
		Choices []struct {
			Message struct{ Content string } `json:"message"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(rb, &r); err != nil || len(r.Choices) == 0 {
		return "", 0, 0, fmt.Errorf("litellm: bad response: %w", err)
	}
	return r.Choices[0].Message.Content, r.Usage.PromptTokens, r.Usage.CompletionTokens, nil
}

// ClaudeCLI calls `claude -p` on the subscription: ANTHROPIC_API_KEY is removed from the child env.
type ClaudeCLI struct {
	ModelName string // haiku | sonnet
	WorkDir   string // neutral dir so no project CLAUDE.md is loaded
}

func (c *ClaudeCLI) Name() string  { return "claude-cli" }
func (c *ClaudeCLI) Model() string { return c.ModelName }

func (c *ClaudeCLI) Complete(ctx context.Context, rq Request) (string, int, int, error) {
	cmd := exec.CommandContext(ctx, "claude", "-p", "--model", c.ModelName, "--output-format", "json",
		"--tools", "", "--strict-mcp-config", "--setting-sources", "", "--no-session-persistence",
		"--system-prompt", rq.System)
	cmd.Dir = c.WorkDir
	var env []string
	for _, e := range os.Environ() {
		if !strings.HasPrefix(e, "ANTHROPIC_API_KEY=") {
			env = append(env, e)
		}
	}
	cmd.Env = env
	cmd.Stdin = strings.NewReader(rq.User + "\n\n" + rq.SchemaHint)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", 0, 0, fmt.Errorf("claude -p: %w: %s", err, truncRunes(stderr.String(), 300))
	}
	var r struct {
		Result  string `json:"result"`
		IsError bool   `json:"is_error"`
		Usage   struct {
			InputTokens              int `json:"input_tokens"`
			OutputTokens             int `json:"output_tokens"`
			CacheReadInputTokens     int `json:"cache_read_input_tokens"`
			CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(out, &r); err != nil {
		return "", 0, 0, fmt.Errorf("claude -p output: %w", err)
	}
	if r.IsError {
		return "", 0, 0, fmt.Errorf("claude -p error: %s", truncRunes(r.Result, 300))
	}
	in := r.Usage.InputTokens + r.Usage.CacheReadInputTokens + r.Usage.CacheCreationInputTokens
	return r.Result, in, r.Usage.OutputTokens, nil
}

// extractJSON strips code fences and prose around the first JSON object.
func extractJSON(s string) string {
	i := strings.Index(s, "{")
	j := strings.LastIndex(s, "}")
	if i < 0 || j < i {
		return s
	}
	return s[i : j+1]
}

func words(s string) int { return len(strings.Fields(s)) }

func inList(v string, list []string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// ValidateCard is the deterministic validator from §6.4.
func ValidateCard(c *Card, repo string, commits []Commit) []string {
	var errs []string
	bad := func(f string, a ...any) { errs = append(errs, fmt.Sprintf(f, a...)) }
	if c.Repo != repo {
		bad("repo musí být %q", repo)
	}
	if c.OneLiner == "" || words(c.OneLiner) > 20 {
		bad("one_liner: 1–20 slov (má %d)", words(c.OneLiner))
	}
	if c.KidLiner == "" || words(c.KidLiner) > 20 {
		bad("kid_liner: 1–20 slov (má %d)", words(c.KidLiner))
	}
	if !inList(c.Category, categories) {
		bad("category %q není povolená", c.Category)
	}
	if !inList(c.Status, statuses) {
		bad("status %q není povolený", c.Status)
	}
	if !inList(c.Playable.Kind, playKinds) {
		bad("playable.kind %q není povolený", c.Playable.Kind)
	}
	// Tiny repos cannot have three beats; the minimum follows the commit count.
	minBeats := min(3, len(commits))
	if n := len(c.Beats); n < minBeats || n > 6 {
		bad("beats: %d–6 položek (má %d)", minBeats, n)
	}
	if len(c.Fails) > 3 {
		bad("fails: nejvýš 3")
	}
	if len(c.SnippetCandidates) > 3 {
		bad("snippet_candidates: nejvýš 3")
	}
	if len(c.Quotes) > 3 {
		bad("quotes: nejvýš 3")
	}
	if c.Confidence < 0 || c.Confidence > 1 {
		bad("confidence mimo 0–1")
	}
	find := func(sha string) *Commit {
		sha = strings.ToLower(strings.TrimSpace(sha))
		if len(sha) < 7 {
			return nil
		}
		for i := range commits {
			if strings.HasPrefix(commits[i].SHA, sha) {
				return &commits[i]
			}
		}
		return nil
	}
	checkEvent := func(kind string, i int, date, sha string) {
		cm := find(sha)
		if cm == nil {
			bad("%s[%d]: sha %q není v commits", kind, i, sha)
			return
		}
		if len(cm.Date) >= 10 && cm.Date[:10] != date {
			bad("%s[%d]: datum %s nesedí s commitem %s (%s)", kind, i, date, sha, cm.Date[:10])
		}
	}
	for i, b := range c.Beats {
		checkEvent("beats", i, b.Date, b.SHA)
	}
	for i, f := range c.Fails {
		checkEvent("fails", i, f.Date, f.SHA)
	}
	for i, q := range c.Quotes {
		q = strings.TrimSpace(strings.Trim(q, `"„“`))
		// Models like to copy the bundle's stat suffix; it is not part of the message.
		q = strings.TrimSpace(statSuffix.ReplaceAllString(q, ""))
		c.Quotes[i] = q
		ok := false
		for _, cm := range commits {
			if strings.Contains(cm.Subject, q) || strings.Contains(cm.Body, q) {
				ok = true
				break
			}
		}
		if !ok || q == "" {
			bad("quotes[%d]: není doslovná commit zpráva", i)
		}
	}
	return errs
}

// CardsOptions controls one cards run.
type CardsOptions struct {
	Backend  Backend
	OutDir   string   // data/cards or a pilot dir
	Only     []string // repo names; empty = all
	Retries  int      // extra attempts after a failed validation (plan: 1)
	Escalate Backend  // optional stronger model for cards that still fail (plan §6.4)
}

func fileSHA(p string) (string, []byte, error) {
	b, err := os.ReadFile(p)
	if err != nil {
		return "", nil, err
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:]), b, nil
}

// Cards runs Tier 1 over the selected repos. Valid cards go to OutDir/<repo>.json,
// failed ones to OutDir/_failed/<repo>.json with the validator's errors.
func Cards(ctx context.Context, c Config, o CardsOptions) error {
	repos, err := LoadRepos(c)
	if err != nil {
		return err
	}
	if len(o.Only) > 0 {
		var sel []Repo
		for _, r := range repos {
			if inList(r.Name, o.Only) {
				sel = append(sel, r)
			}
		}
		repos = sel
	}
	var mu sync.Mutex
	var ok, failed, cached, inTok, outTok int
	forEach(repos, c.Workers, func(r Repo) {
		res, meta, err := cardOne(ctx, c, o, r)
		mu.Lock()
		defer mu.Unlock()
		switch {
		case err != nil:
			failed++
			slog.Warn("card", "repo", r.Name, "err", err)
		case res == "cached":
			cached++
		case res == "ok":
			ok++
			inTok += meta.InTokens
			outTok += meta.OutTokens
			slog.Info("card", "repo", r.Name, "attempts", meta.Attempts, "s", int(meta.Seconds))
		default:
			failed++
			inTok += meta.InTokens
			outTok += meta.OutTokens
			slog.Warn("card invalid", "repo", r.Name, "errors", len(meta.Errors))
		}
	})
	slog.Info("cards done", "backend", o.Backend.Name(), "model", o.Backend.Model(), "ok", ok, "failed", failed,
		"cached", cached, "in_tokens", inTok, "out_tokens", outTok)
	return nil
}

func cardOne(ctx context.Context, c Config, o CardsOptions, r Repo) (string, *CardMeta, error) {
	bundleSHA, bundle, err := fileSHA(filepath.Join(c.RawDir(r.Name), "bundle.md"))
	if err != nil {
		return "", nil, fmt.Errorf("no bundle (run `bookharvest bundle`): %w", err)
	}
	outPath := filepath.Join(o.OutDir, r.Name+".json")
	var prev Card
	if readJSON(outPath, &prev) == nil && prev.Meta != nil && prev.Meta.BundleSHA256 == bundleSHA && prev.Meta.Model == o.Backend.Model() {
		return "cached", nil, nil
	}
	commits, err := ReadCommits(filepath.Join(c.RawDir(r.Name), "commits.jsonl"))
	if err != nil {
		return "", nil, err
	}
	meta := &CardMeta{Backend: o.Backend.Name(), Model: o.Backend.Model(), BundleSHA256: bundleSHA}
	start := time.Now()
	user := "Repozitář: " + r.Name + "\n\nPodklady:\n\n" + string(bundle)
	var card Card
	var errs []string
	for attempt := 0; attempt <= o.Retries; attempt++ {
		meta.Attempts++
		prompt := user
		if len(errs) > 0 {
			prompt += "\n\nPředchozí pokus neprošel validací. Oprav tyto chyby a vrať celou kartu znovu:\n- " + strings.Join(errs, "\n- ")
		}
		text, in, out, err := o.Backend.Complete(ctx, cardRequest(prompt))
		meta.InTokens += in
		meta.OutTokens += out
		if err != nil {
			return "", meta, err
		}
		card = Card{}
		if err := json.Unmarshal([]byte(extractJSON(text)), &card); err != nil {
			errs = []string{"výstup není platný JSON podle schématu: " + err.Error()}
			continue
		}
		if errs = ValidateCard(&card, r.Name, commits); len(errs) == 0 {
			break
		}
	}
	if len(errs) > 0 && o.Escalate != nil {
		meta.Attempts++
		meta.EscalatedTo = o.Escalate.Model()
		prompt := user + "\n\nPředchozí pokus neprošel validací. Oprav tyto chyby a vrať celou kartu znovu:\n- " + strings.Join(errs, "\n- ")
		text, in, out, err := o.Escalate.Complete(ctx, cardRequest(prompt))
		meta.InTokens += in
		meta.OutTokens += out
		if err != nil {
			return "", meta, err
		}
		card = Card{}
		if err := json.Unmarshal([]byte(extractJSON(text)), &card); err != nil {
			errs = []string{"výstup není platný JSON podle schématu: " + err.Error()}
		} else {
			errs = ValidateCard(&card, r.Name, commits)
		}
	}
	meta.Seconds = time.Since(start).Seconds()
	meta.Created = time.Now().UTC().Format(time.RFC3339)
	card.Meta = meta
	if len(errs) > 0 {
		meta.Errors = errs
		_ = os.Remove(outPath)
		return "invalid", meta, writeJSON(filepath.Join(o.OutDir, "_failed", r.Name+".json"), card)
	}
	_ = os.Remove(filepath.Join(o.OutDir, "_failed", r.Name+".json"))
	return "ok", meta, writeJSON(outPath, card)
}
