package panel

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strings"
	"testing"

	"github.com/icalvete/augmented-brain/internal/config"

	"github.com/icalvete/augmented-brain/internal/tailnet"
)

// noTailnet is a computer without Tailscale.
type noTailnet struct{}

func (noTailnet) Whois(netip.Addr) (tailnet.Device, error) {
	return tailnet.Device{}, tailnet.ErrMissing
}
func (noTailnet) Devices(string) (tailnet.Device, []tailnet.Device, error) {
	return tailnet.Device{}, nil, tailnet.ErrMissing
}
func (noTailnet) Status() (tailnet.Status, error) { return tailnet.Status{}, tailnet.ErrMissing }

// fakeTailnet is a network with this computer (box) and the owner's phone and laptop.
type fakeTailnet struct{ owner string }

var (
	boxDev    = tailnet.Device{ID: "nBox1CNTRL", Name: "box", OS: "linux"}
	phoneDev  = tailnet.Device{ID: "nPhone1CNTRL", Name: "phone", OS: "android"}
	laptopDev = tailnet.Device{ID: "nLaptop1CNTRL", Name: "laptop", OS: "linux"}
	byAddr    = map[string]tailnet.Device{"100.64.0.1": boxDev, "100.64.0.2": phoneDev, "100.64.0.3": laptopDev}
)

func (f fakeTailnet) Whois(a netip.Addr) (tailnet.Device, error) {
	d, ok := byAddr[a.String()]
	if !ok {
		return tailnet.Device{}, errors.New("no such device")
	}
	if a.String() == "100.64.0.3" {
		d.Owner = "someone@example.com" // a guest's laptop, shared into the network
	} else {
		d.Owner = f.owner
	}
	return d, nil
}

func (f fakeTailnet) Devices(owner string) (tailnet.Device, []tailnet.Device, error) {
	p := phoneDev
	p.Owner = f.owner
	return boxDev, []tailnet.Device{p}, nil
}

func (f fakeTailnet) Status() (tailnet.Status, error) {
	return tailnet.Status{Name: "box.example.ts.net", Owner: f.owner}, nil
}

// From the remote panel, the Guard page changes and accepts the lists only from a
// device the user authorized, on a connection tailscaled opened; from anywhere else
// (this computer, a device not listed, a program of the user's, no sender address)
// it only shows, and nothing changes.
func TestGuardRemoteAuthorizedDevice(t *testing.T) {
	s, cfg := fixture(t, "en")
	sealNow(t, cfg)
	const rhost, owner = "box.example.ts.net:8443", "lucia@example.com"
	s.remote.Store(&Remote{Host: rhost, Owner: owner})
	s.devices = fakeTailnet{owner: owner}
	uid := 0 // the connection's owner: tailscaled is root
	oldOwner, oldMe := ownerOf, myUID
	ownerOf = func(netip.AddrPort, netip.AddrPort) (int, error) { return uid, nil }
	myUID = func() int { return 1000 }
	t.Cleanup(func() { ownerOf, myUID = oldOwner, oldMe })

	if err := config.SetTopList(cfg, "untouchable_hosts", []string{"db1"}); err != nil {
		t.Fatal(err)
	}
	accept := func(fwd string) *httptest.ResponseRecorder {
		form := url.Values{"s": {"work"}, "confirm": {"yes"}, "csrf": {s.netCSRF}}
		return s.do(t, req{method: http.MethodPost, path: s.netBase() + "/guard/accept", host: rhost, owner: owner,
			origin: "https://" + rhost, form: form, fwd: fwd})
	}
	page := func(fwd string) string {
		return s.do(t, req{path: s.netBase() + "/guard?s=work", host: rhost, owner: owner, fwd: fwd}).Body.String()
	}
	seal := readSeal(t, cfg)

	// Nobody authorized yet: the phone only sees.
	if body := page("100.64.0.2"); !strings.Contains(body, "This device (phone, id nPhone1CNTRL) is not among") || strings.Contains(body, `/guard/accept"`) {
		t.Errorf("phone, not listed: %.400s", body)
	}
	if w := accept("100.64.0.2"); w.Code != http.StatusBadRequest {
		t.Errorf("phone, not listed, accept: %d", w.Code)
	}
	// Authorized from this computer's own panel: only a device of the owner's.
	if w := s.post(t, "/guard/device", url.Values{"s": {"work"}, "op": {"add"}, "value": {laptopDev.ID}}); w.Code != http.StatusBadRequest {
		t.Errorf("a device that is not the owner's: %d", w.Code)
	}
	if body := s.get(t, "/guard?s=work").Body.String(); !strings.Contains(body, `<option value="nPhone1CNTRL">phone`) {
		t.Errorf("the phone is not offered: %.300s", body)
	}
	if w := s.post(t, "/guard/device", url.Values{"s": {"work"}, "op": {"add"}, "value": {phoneDev.ID}}); w.Code != http.StatusSeeOther {
		t.Fatalf("add the phone: %d %s", w.Code, w.Body.String())
	}
	if g, _ := config.LoadGuard(cfg); len(g.RemoteDevices) != 1 || g.RemoteDevices[0] != phoneDev.ID {
		t.Fatalf("remote_devices: %v", g.RemoteDevices)
	}
	if readSeal(t, cfg) != seal {
		t.Fatal("adding a device sealed lists something else had changed")
	}

	// Refused: this computer itself, a guest's device, a program of the user's (not
	// root's connection), and no sender address.
	for _, c := range []struct {
		name, fwd string
		uid       int
		want      string
	}{
		{"self", "100.64.0.1", 0, "same computer"},
		{"guest", "100.64.0.3", 0, "could not check"},
		{"user's program", "100.64.0.2", 1000, "could not check"},
		{"no address", "", 0, "only from this computer"},
		{"not tailscale", "192.168.1.5", 0, "could not check"},
	} {
		uid = c.uid
		w := accept(c.fwd)
		if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), c.want) {
			t.Errorf("%s: %d %q", c.name, w.Code, c.want)
		}
	}
	uid = 0
	if readSeal(t, cfg) != seal {
		t.Fatal("a refused accept sealed the lists")
	}

	// The phone: the page says it may, shows what changed and the form; accepting needs
	// the box ticked, then seals.
	body := page("100.64.0.2")
	for _, want := range []string{"from phone, a device you authorized", "db1", `/guard/accept"`, `name="confirm"`} {
		if !strings.Contains(body, want) {
			t.Errorf("phone page lacks %q", want)
		}
	}
	form := url.Values{"s": {"work"}, "csrf": {s.netCSRF}}
	if w := s.do(t, req{method: http.MethodPost, path: s.netBase() + "/guard/accept", host: rhost, owner: owner,
		origin: "https://" + rhost, form: form, fwd: "100.64.0.2"}); w.Code != http.StatusBadRequest {
		t.Errorf("accept without the box: %d", w.Code)
	}
	if w := accept("100.64.0.2"); w.Code != http.StatusSeeOther {
		t.Fatalf("phone accept: %d %s", w.Code, w.Body.String())
	}
	if readSeal(t, cfg) == seal {
		t.Error("the phone's accept did not seal")
	}
}
