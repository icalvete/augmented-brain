package config

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestDispatchDefaultsAndRoundTrip(t *testing.T) {
	dir := t.TempDir()
	d, err := LoadDispatch(dir)
	if err != nil {
		t.Fatal(err)
	}
	if d.Every != 15 || d.From != 8 || d.To != 20 || d.Model != "haiku" || !slices.Equal(d.Channels, []string{"gmail", "jira"}) {
		t.Fatalf("defaults = %+v", d)
	}
	d.Every, d.Channels = 30, []string{"jira"}
	if err := SaveDispatch(dir, d); err != nil {
		t.Fatal(err)
	}
	got, err := LoadDispatch(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got.Every != 30 || !slices.Equal(got.Channels, []string{"jira"}) || got.Model != "haiku" {
		t.Fatalf("read back %+v", got)
	}
	if us := UnknownSettings(dir); len(us) != 0 {
		t.Fatalf("the file it writes has unknown settings: %+v", us)
	}
}

func TestDispatchPartFileKeepsDefaultsAndBadValuesAreRefused(t *testing.T) {
	dir := t.TempDir()
	write := func(text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, DispatchFile), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("every = 60\nchannels = [\"Gmail\", \"gmail\"]\n")
	d, err := LoadDispatch(dir)
	if err != nil || d.Every != 60 || d.From != 8 || d.Model != "haiku" || !slices.Equal(d.Channels, []string{"gmail"}) {
		t.Fatalf("%+v, %v", d, err)
	}
	for _, bad := range []string{"every = 1\n", "every = 100000\n", "from = 25\n", "to = -1\n", "channels = [\"fax\"]\n", "model = \"haiku --dangerously\"\n", "every = \n"} {
		write(bad)
		if _, err := LoadDispatch(dir); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
	write("evry = 10\n")
	if us := UnknownSettings(dir); len(us) != 1 || us[0].Key != "evry" || us[0].Near != "every" {
		t.Errorf("unknown = %+v", us)
	}
}

func TestDispatchOpenHours(t *testing.T) {
	for _, c := range []struct {
		from, to, hour int
		want           bool
	}{
		{8, 20, 7, false}, {8, 20, 8, true}, {8, 20, 19, true}, {8, 20, 20, false},
		{22, 6, 23, true}, {22, 6, 5, true}, {22, 6, 6, false}, {22, 6, 12, false},
		{0, 24, 0, true}, {0, 24, 23, true}, {9, 9, 3, true},
	} {
		if got := (Dispatch{From: c.from, To: c.to}).Open(c.hour); got != c.want {
			t.Errorf("from %d to %d at %d: %v", c.from, c.to, c.hour, got)
		}
	}
}
