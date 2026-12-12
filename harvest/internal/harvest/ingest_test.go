package harvest

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testLinker(t *testing.T) *Linker {
	t.Helper()
	p := filepath.Join(t.TempDir(), "aliases.yaml")
	os.WriteFile(p, []byte(`
- name: areas/kiran
  aliases: ["Kirian", "lioilsources/Kiran"]
- name: spans-two
  aliases: ["Kiran", "AiStack", "shared word"]
`), 0o644)
	l, err := NewLinker([]Repo{{Name: "Kiran"}, {Name: "AiStack"}}, p)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestLinker(t *testing.T) {
	l := testLinker(t)
	for text, want := range map[string]string{
		"Nová verze Kirian je venku": "Kiran", "aistack běží": "AiStack",
		"Kirian na AiStack": "", "shared word": "", "Kirianova cesta": "", "nic": "",
	} {
		got := ""
		if p := l.Link(text); p != nil {
			got = *p
		}
		if got != want {
			t.Errorf("Link(%q) = %q, want %q", text, got, want)
		}
	}
}

func TestDiscordEvents(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "inbox", "discord"), 0o755)
	os.WriteFile(filepath.Join(dir, "private_names.txt"), []byte("tajnyrepo\n"), 0o644)
	f, _ := os.Create(filepath.Join(dir, "inbox", "discord", "package.zip"))
	zw := zip.NewWriter(f)
	for n, s := range map[string]string{
		"Messages/c1/channel.json": `{"id":"1","type":"GUILD_TEXT","name":"announcements","guild":{"id":"9","name":"Ol1n.dev"}}`,
		"Messages/c1/messages.json": `[
			{"ID":1512345678901234567,"Timestamp":"2026-05-01 10:00:00","Contents":"<@123> Kirian venku, pis na a@b.cz","Attachments":""},
			{"ID":2,"Timestamp":"2026-05-02 10:00:00","Contents":"o TajnyRepo","Attachments":""},
			{"ID":3,"Timestamp":"2026-05-02 10:00:00","Contents":"","Attachments":"x"},
			{"ID":4,"Timestamp":"2024-05-02 10:00:00","Contents":"old","Attachments":""}]`,
		"Messages/c2/channel.json":  `{"id":"2","type":"DM","recipients":["5"]}`,
		"Messages/c2/messages.json": `[{"ID":5,"Timestamp":"2026-05-01 10:00:00","Contents":"osobni","Attachments":""}]`,
	} {
		w, _ := zw.Create(n)
		w.Write([]byte(s))
	}
	zw.Close()
	f.Close()
	c := Config{DataDir: dir, Since: time.Date(2025, 12, 24, 0, 0, 0, 0, time.UTC), Until: time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)}
	st := &IngestStats{ByProject: map[string]int{}}
	evs, err := discordEvents(c, testLinker(t), st)
	if err != nil {
		t.Fatal(err)
	}
	if evs, err = cleanEvents(c, evs, st); err != nil {
		t.Fatal(err)
	}
	if len(evs) != 1 || st.Private != 1 || st.Empty != 1 || st.OutOfRange != 1 || st.ThirdParty != 1 {
		t.Fatalf("events %d, stats %+v", len(evs), st)
	}
	e := evs[0]
	if e.ID != "discord:1512345678901234567" || e.Kind != "post" || e.Text != "Kirian venku, pis na ‹e-mail›" || e.Project == nil || *e.Project != "Kiran" {
		t.Errorf("event %+v", e)
	}
}

func TestClaudeChatEvents(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "inbox", "claude-chat"), 0o755)
	os.WriteFile(filepath.Join(dir, "private_names.txt"), []byte("tajnyrepo\n"), 0o644)
	long := strings.Repeat("ž", 600)
	os.WriteFile(filepath.Join(dir, "inbox", "claude-chat", "conversations.json"), []byte(`[
		{"uuid":"a","name":"Kirian plan","summary":"SUMMARY","created_at":"2026-05-01T10:00:00.123456Z","chat_messages":[
			{"sender":"human","text":"`+long+`"},{"sender":"assistant","text":"ANSWER"},{"sender":"human","text":"SECOND"}]},
		{"uuid":"b","name":"Jine","created_at":"2026-05-02T10:00:00Z","chat_messages":[{"sender":"human","text":"`+long+` TajnyRepo"}]},
		{"uuid":"c","name":"","created_at":"2026-05-02T10:00:00Z","chat_messages":[]},
		{"uuid":"d","name":"old","created_at":"2024-05-02T10:00:00Z","chat_messages":[]}]`), 0o644)
	c := Config{DataDir: dir, Since: time.Date(2025, 12, 24, 0, 0, 0, 0, time.UTC), Until: time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)}
	st := &IngestStats{ByProject: map[string]int{}}
	evs, err := claudeChatEvents(c, testLinker(t), st)
	if err != nil {
		t.Fatal(err)
	}
	if evs, err = cleanEvents(c, evs, st); err != nil {
		t.Fatal(err)
	}
	if len(evs) != 1 || st.Private != 1 || st.Empty != 1 || st.OutOfRange != 1 {
		t.Fatalf("events %d, stats %+v", len(evs), st)
	}
	e := evs[0]
	if e.TS != "2026-05-01T10:00:00Z" || e.Text != strings.Repeat("ž", 500)+"…" || e.Project == nil || *e.Project != "Kiran" {
		t.Errorf("event %+v", e)
	}
}
