package tailnet

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strconv"
	"strings"
)

// Device is one machine of the network, as the remote panel needs it to tell who sends
// a request: its stable id (which a rename does not change), its short name and the
// login of the account it belongs to.
type Device struct {
	ID    string // Tailscale's StableNodeID
	Name  string // the short name, as `tailscale status` shows it
	Owner string // the login of its account; "" for a tagged machine
	OS    string
}

// IsTailnetAddr reports whether a is an address Tailscale gives machines: 100.64.0.0/10
// or fd7a:115c:a1e0::/48.
func IsTailnetAddr(a netip.Addr) bool {
	a = a.Unmap()
	return netip.MustParsePrefix("100.64.0.0/10").Contains(a) || netip.MustParsePrefix("fd7a:115c:a1e0::/48").Contains(a)
}

type whoisJSON struct {
	Node struct {
		StableID     string
		Name         string
		ComputedName string
		Hostinfo     struct{ OS string }
	}
	UserProfile struct{ LoginName string }
}

// Whois asks this machine's tailscaled which device has the address addr. It is what
// Tailscale itself knows of its peers: not something a request can say about itself.
func (t Tailnet) Whois(addr netip.Addr) (Device, error) {
	if !IsTailnetAddr(addr) {
		return Device{}, fmt.Errorf("%s is not a Tailscale address", addr)
	}
	prog, err := t.program()
	if err != nil {
		return Device{}, err
	}
	out, err := t.Run(prog, "whois", "--json", addr.String())
	if err != nil {
		return Device{}, fmt.Errorf("tailscale whois: %v", err)
	}
	var w whoisJSON
	if err := json.Unmarshal([]byte(out), &w); err != nil {
		return Device{}, fmt.Errorf("tailscale whois: %v", err)
	}
	if w.Node.StableID == "" {
		return Device{}, errors.New("tailscale whois: no device")
	}
	name := w.Node.ComputedName
	if name == "" {
		name, _, _ = strings.Cut(w.Node.Name, ".")
	}
	return Device{ID: w.Node.StableID, Name: name, Owner: w.UserProfile.LoginName, OS: w.Node.Hostinfo.OS}, nil
}

// LockEnabled says whether Tailnet Lock is on in this network: with it, a device needs
// a signature from one of the user's own devices to join, and Tailscale's servers
// cannot add one.
func (t Tailnet) LockEnabled() (bool, error) {
	prog, err := t.program()
	if err != nil {
		return false, err
	}
	out, err := t.Run(prog, "lock", "status")
	if err != nil {
		return false, fmt.Errorf("tailscale lock status: %v", err)
	}
	first, _, _ := strings.Cut(strings.TrimSpace(out), "\n")
	switch low := strings.ToLower(first); {
	case strings.Contains(low, "not enabled"):
		return false, nil
	case strings.Contains(low, "enabled"):
		return true, nil
	}
	return false, fmt.Errorf("tailscale lock status: %q", first)
}

type devicesJSON struct {
	BackendState string
	Self         peerJSON
	Peer         map[string]peerJSON
	User         map[string]struct{ LoginName string }
}

type peerJSON struct {
	ID       string
	HostName string
	DNSName  string
	OS       string
	UserID   int64
}

func (p peerJSON) device(users map[string]struct{ LoginName string }) Device {
	name, _, _ := strings.Cut(p.DNSName, ".")
	if name == "" {
		name = p.HostName
	}
	return Device{ID: p.ID, Name: name, Owner: users[strconv.FormatInt(p.UserID, 10)].LoginName, OS: p.OS}
}

// Devices lists this machine (self) and the other devices of the network that belong to
// owner, sorted by name: the ones the user may let change the guard from the remote
// panel.
func (t Tailnet) Devices(owner string) (self Device, others []Device, err error) {
	prog, err := t.program()
	if err != nil {
		return Device{}, nil, err
	}
	out, err := t.Run(prog, "status", "--json")
	var s devicesJSON
	if jerr := json.Unmarshal([]byte(out), &s); jerr != nil {
		if err != nil {
			return Device{}, nil, fmt.Errorf("%w: %v", ErrStopped, err)
		}
		return Device{}, nil, fmt.Errorf("tailscale status: %v", jerr)
	}
	if s.BackendState != "Running" {
		return Device{}, nil, ErrStopped
	}
	self = s.Self.device(s.User)
	for _, p := range s.Peer {
		d := p.device(s.User)
		if d.ID != "" && d.ID != self.ID && strings.EqualFold(d.Owner, owner) {
			others = append(others, d)
		}
	}
	slices.SortFunc(others, func(a, b Device) int { return strings.Compare(a.Name, b.Name) })
	return self, others, nil
}
