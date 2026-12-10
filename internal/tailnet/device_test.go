package tailnet

import (
	"net/netip"
	"strings"
	"testing"
)

// fakeRun answers whois and status from memory.
func fakeRun(status, whois string) Tailnet {
	return Tailnet{
		Run: func(name string, args ...string) (string, error) {
			switch call := strings.Join(args, " "); {
			case call == "status --json":
				return status, nil
			case strings.HasPrefix(call, "whois --json "):
				return whois, nil
			}
			return "", nil
		},
		LookPath: func(string) (string, error) { return "/usr/bin/tailscale", nil },
		GOOS:     "linux",
	}
}

// Whois gives the device behind a Tailscale address, and only for one.
func TestWhois(t *testing.T) {
	tn := fakeRun("", `{"Node":{"StableID":"nPhone1CNTRL","Name":"phone.example.ts.net.","ComputedName":"phone","Hostinfo":{"OS":"android"}},"UserProfile":{"LoginName":"lucia@example.com"}}`)
	d, err := tn.Whois(netip.MustParseAddr("100.64.0.2"))
	if err != nil || d != (Device{ID: "nPhone1CNTRL", Name: "phone", Owner: "lucia@example.com", OS: "android"}) {
		t.Errorf("%+v %v", d, err)
	}
	if _, err := tn.Whois(netip.MustParseAddr("192.168.1.2")); err == nil {
		t.Error("whois of an address outside Tailscale")
	}
	if _, err := fakeRun("", `{"Node":{}}`).Whois(netip.MustParseAddr("100.64.0.2")); err == nil {
		t.Error("no device, no error")
	}
	for _, a := range []string{"100.64.0.1", "100.127.255.254", "fd7a:115c:a1e0::1", "::ffff:100.64.0.1"} {
		if !IsTailnetAddr(netip.MustParseAddr(a)) {
			t.Errorf("%s is Tailscale's", a)
		}
	}
	for _, a := range []string{"100.128.0.1", "127.0.0.1", "fd7a:115c:a1e1::1"} {
		if IsTailnetAddr(netip.MustParseAddr(a)) {
			t.Errorf("%s is not Tailscale's", a)
		}
	}
}

// Devices gives this machine and the owner's other devices, sorted; a guest's or a
// tagged one is left out.
func TestDevices(t *testing.T) {
	status := `{"BackendState":"Running","Self":{"ID":"nBox","DNSName":"box.example.ts.net.","UserID":42},
"Peer":{"k1":{"ID":"nTab","DNSName":"tablet.example.ts.net.","OS":"iOS","UserID":42},
"k2":{"ID":"nPhone","DNSName":"phone.example.ts.net.","OS":"android","UserID":42},
"k3":{"ID":"nGuest","DNSName":"guest.example.ts.net.","UserID":7},
"k4":{"ID":"nTagged","DNSName":"ci.example.ts.net.","UserID":0}},
"User":{"42":{"LoginName":"lucia@example.com"},"7":{"LoginName":"other@example.com"}}}`
	self, others, err := fakeRun(status, "").Devices("lucia@example.com")
	if err != nil || self.ID != "nBox" || self.Name != "box" {
		t.Fatalf("%+v %v", self, err)
	}
	var names []string
	for _, d := range others {
		names = append(names, d.Name)
	}
	if strings.Join(names, ",") != "phone,tablet" {
		t.Errorf("others: %v", names)
	}
	if _, _, err := fakeRun(`{"BackendState":"Stopped"}`, "").Devices("lucia@example.com"); err == nil {
		t.Error("stopped, no error")
	}
}
