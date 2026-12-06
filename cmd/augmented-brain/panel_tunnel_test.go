package main

import (
	"net"
	"testing"
)

// Over SSH, the panel prints a tunnel to the machine's public address: the one the
// user connected to when it is public, or else one of the machine's own.
func TestPanelTunnel(t *testing.T) {
	addrs := []net.IP{
		net.ParseIP("127.0.0.1"),
		net.ParseIP("10.0.0.5"),
		net.ParseIP("100.101.102.103"),
		net.ParseIP("2001:db8::1"),
		net.ParseIP("203.0.113.7"),
	}
	cases := []struct {
		name, conn, login string
		addrs             []net.IP
		want              string
	}{
		{"not ssh", "", "lucia", addrs, ""},
		{"malformed", "1.2.3.4 5", "lucia", addrs, ""},
		{"public, as connected", "198.51.100.9 50000 198.51.100.20 22", "lucia", addrs,
			"ssh -N -L 39457:127.0.0.1:39457 lucia@198.51.100.20"},
		{"tailscale, public of the machine", "100.64.0.9 50000 100.101.102.103 22", "lucia", addrs,
			"ssh -N -L 39457:127.0.0.1:39457 lucia@203.0.113.7"},
		{"private, no public: as connected", "10.0.0.9 50000 10.0.0.5 2222", "lucia", addrs[:3],
			"ssh -N -L 39457:127.0.0.1:39457 -p 2222 lucia@10.0.0.5"},
		{"no login", "198.51.100.9 50000 198.51.100.20 22", "", addrs,
			"ssh -N -L 39457:127.0.0.1:39457 198.51.100.20"},
	}
	for _, c := range cases {
		if got := panelTunnel(c.conn, c.login, 39457, c.addrs); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}
