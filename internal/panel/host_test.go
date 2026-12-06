package panel

import (
	"net/http"
	"strings"
	"testing"
)

// Every page says which computer it is from, at the top and in the tab's title: a
// tunnel or Tailscale can open the panel of another machine, and a newcomer must not
// mistake one for the other.
func TestEveryPageNamesItsMachine(t *testing.T) {
	s, _ := fixture(t, "es")
	s.host = "lucia-laptop"
	for _, path := range []string{"/today", "/tasks", "/sessions", "/inbox", "/areas", "/guard", "/help", "/profile"} {
		w := s.get(t, path+"?s=work")
		body := w.Body.String()
		if w.Code != http.StatusOK {
			t.Fatalf("%s: %d", path, w.Code)
		}
		if !strings.Contains(body, "<title>lucia-laptop · ") {
			t.Errorf("%s: the tab does not name the machine", path)
		}
		if !strings.Contains(body, `class="host"`) || !strings.Contains(body, "Máquina <strong>lucia-laptop</strong>") {
			t.Errorf("%s: the page does not name the machine", path)
		}
	}

	// A system that does not say its name: no empty label, the title as before.
	s.host = ""
	body := s.get(t, "/today?s=work").Body.String()
	if strings.Contains(body, `class="host"`) || strings.Contains(body, "<title> · ") {
		t.Error("an unknown machine left an empty label")
	}
}

func TestHostNameDropsTheDomain(t *testing.T) {
	if h := hostName(); strings.Contains(h, ".") {
		t.Errorf("hostName() = %q, with its domain", h)
	}
}
