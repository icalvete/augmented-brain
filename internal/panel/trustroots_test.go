package panel

import (
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/icalvete/augmented-brain/internal/config"
)

// A trust root is added only with the box ticked, is sealed as the other lists are,
// and comes out again.
func TestGuardPageTrustRoots(t *testing.T) {
	s, cfg := fixture(t, "es")
	home := filepath.Dir(cfg)
	sealNow(t, cfg)
	if body := s.get(t, "/guard?s=work").Body.String(); !strings.Contains(body, "Raíces de confianza") || !strings.Contains(body, "~/.claude.json") {
		t.Fatalf("the page lacks the trust roots or ~/.claude.json: %.300s", body)
	}
	root := filepath.Join(home, "projects")
	if w := s.post(t, "/guard/list", url.Values{"s": {"work"}, "list": {"trustroots"}, "op": {"add"}, "value": {root}}); w.Code != http.StatusBadRequest {
		t.Errorf("added without the box: %d", w.Code)
	}
	if g, _ := config.LoadGuard(cfg); len(g.TrustRoots) != 0 {
		t.Fatalf("added without the box: %v", g.TrustRoots)
	}
	if w := s.post(t, "/guard/list", url.Values{"s": {"work"}, "list": {"trustroots"}, "op": {"add"}, "value": {root}, "confirm": {"yes"}}); w.Code != http.StatusSeeOther {
		t.Fatalf("add: %d", w.Code)
	}
	g, err := config.LoadGuard(cfg)
	if err != nil || len(g.TrustRoots) != 1 || g.TrustRoots[0] != root {
		t.Fatalf("guard.toml: %v %v", g.TrustRoots, err)
	}
	c, _ := config.Load(cfg)
	if readSeal(t, cfg) != c.GuardFingerprint(g) {
		t.Error("a trust root added in the panel was not sealed")
	}
	if body := s.get(t, "/guard?s=work").Body.String(); !strings.Contains(body, "~/projects") {
		t.Errorf("the root is not shown")
	}
	if w := s.post(t, "/guard/list", url.Values{"s": {"work"}, "list": {"trustroots"}, "op": {"remove"}, "value": {root}}); w.Code != http.StatusSeeOther {
		t.Fatalf("remove: %d", w.Code)
	}
	if g, _ = config.LoadGuard(cfg); len(g.TrustRoots) != 0 {
		t.Errorf("not removed: %v", g.TrustRoots)
	}
}
