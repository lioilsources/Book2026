package locale

import "testing"

func TestCatalogsLoad(t *testing.T) {
	for _, c := range Codes() {
		if _, err := Load(c); err != nil {
			t.Error(err)
		}
	}
}

func TestPlurals(t *testing.T) {
	cases := []struct {
		rule string
		n    int
		want int
	}{
		{"cs", 1, 0}, {"cs", 3, 1}, {"cs", 5, 2}, {"cs", 22, 2},
		{"pl", 1, 0}, {"pl", 22, 1}, {"pl", 12, 2}, {"pl", 25, 2},
		{"uk", 21, 0}, {"uk", 11, 2}, {"uk", 23, 1}, {"uk", 13, 2},
		{"one_other", 1, 0}, {"one_other", 0, 1},
		{"one01_other", 0, 0}, {"one01_other", 2, 1},
		{"other", 1, 0},
	}
	for _, c := range cases {
		if got := category(c.rule, c.n); got != c.want {
			t.Errorf("%s(%d) = %d, want %d", c.rule, c.n, got, c.want)
		}
	}
}

func TestFormats(t *testing.T) {
	cs, _ := Load("cs")
	en, _ := Load("en")
	checks := []struct{ got, want string }{
		{cs.Num(7186), "7 186"},
		{en.Num(1234567), "1,234,567"},
		{cs.N("commits", 12345), "12 345 commitů"},
		{en.N("commits", 1), "1 commit"},
		{cs.Range("2026-03-01", "2026-03-20"), "od 1. března do 20. března 2026"},
		{en.Range("2025-12-24", "2026-01-02"), "from December 24, 2025 to January 2, 2026"},
		{cs.Date("2025-12-24"), "24. prosince 2025"},
		{cs.Period("2026-10-01", "2026-11-30"), "říjen–listopad 2026"},
		{en.Period("2025-12-26", "2026-03-01"), "December 2025 – March 2026"},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("got %q, want %q", c.got, c.want)
		}
	}
}
