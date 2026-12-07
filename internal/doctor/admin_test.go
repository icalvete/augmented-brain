package doctor

import (
	"errors"
	"testing"
)

// On Windows, the doctor warns when it runs elevated and when gsudo keeps its elevation.
func TestAdminChecks(t *testing.T) {
	yes, no := func() bool { return true }, func() bool { return false }
	mode := func(m string) func() (string, error) { return func() (string, error) { return m, nil } }
	for _, c := range []struct {
		name     string
		elevated func() bool
		cache    func() (string, error)
		look     func(string) (string, error)
		want     int
	}{
		{"nothing", no, mode("Explicit"), allTools, 0},
		{"elevated", yes, mode("Explicit"), allTools, 1},
		{"cache", no, mode("Auto"), allTools, 1},
		{"both", yes, mode("auto"), allTools, 2},
		{"no gsudo", no, mode("Auto"), noTools, 0},
		{"gsudo fails", no, func() (string, error) { return "", errors.New("x") }, allTools, 0},
	} {
		got := adminChecks(Env{Lang: "en", Elevated: c.elevated, GsudoCacheMode: c.cache, LookPath: c.look})
		if len(got) != c.want {
			t.Errorf("%s: %d checks, want %d: %v", c.name, len(got), c.want, got)
		}
		for _, k := range got {
			if k.Status != Warning || k.Fix == "" {
				t.Errorf("%s: %+v", c.name, k)
			}
		}
	}
}
