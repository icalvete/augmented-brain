package panel

import (
	"errors"
	"net"
	"net/http"
	"net/netip"
	"os"
	"slices"
	"strings"

	"github.com/icalvete/augmented-brain/internal/config"
	"github.com/icalvete/augmented-brain/internal/tailnet"
)

// The guard's lists decide what the assistant may do on this computer. The Guard page
// changes and accepts them from this computer's own panel, and from the remote panel
// only when the program can tell, for that very request, that it comes from a device
// the user authorized (remote_devices of guard.toml):
//
//  1. it came through the network's socket, from the machine's owner (as every remote
//     request: see ServeHTTP);
//  2. the connection to that socket is tailscaled's (connOwner: root's, not the user's,
//     so not a program the assistant started), and so are its headers;
//  3. Tailscale says which device has the sender's address (X-Forwarded-For, which
//     tailscaled writes), and it is the owner's, in the list, and not this computer.
//
// When any of it cannot be told, the page only shows the lists, as it always did. The
// first device is authorized from this computer's own panel.

// deviceSource tells who has a Tailscale address and which devices the user has: the
// real Tailscale (tailnet.Tailnet), or a fake in tests.
type deviceSource interface {
	Whois(addr netip.Addr) (tailnet.Device, error)
	Devices(owner string) (self tailnet.Device, others []tailnet.Device, err error)
	Status() (tailnet.Status, error)
}

// ownerOf and myUID are connOwner and os.Getuid; tests change them.
var (
	ownerOf = connOwner
	myUID   = os.Getuid
)

// realTailnet is the real Tailscale; the tests make it one that is not installed.
var realTailnet = func() deviceSource { return tailnet.New() }

func (s *Server) tailnet() deviceSource {
	if s.devices != nil {
		return s.devices
	}
	return realTailnet()
}

// guardFrom says whether r may change the guard's lists: always from this computer's
// own panel; from the remote panel, only when the request comes from an authorized
// device. dev is the sending device when known; why, the message key of the reason it
// may not ("" when it may).
func (s *Server) guardFrom(v *view, r *http.Request) (dev tailnet.Device, why string) {
	if !s.viaRemote(r) {
		return tailnet.Device{}, ""
	}
	rem := s.remote.Load()
	if rem == nil {
		return tailnet.Device{}, "guard.device.unknown"
	}
	g, err := config.LoadGuard(v.c.Dir)
	if err != nil {
		return tailnet.Device{}, "guard.device.unknown"
	}
	dev, err = s.sender(r)
	switch {
	case errors.Is(err, errConnOwner):
		return tailnet.Device{}, "guard.device.system"
	case err != nil:
		return tailnet.Device{}, "guard.device.unknown"
	case !strings.EqualFold(dev.Owner, rem.Owner):
		return dev, "guard.device.unknown"
	}
	self, _, err := s.tailnet().Devices(rem.Owner)
	if err != nil || self.ID == "" {
		return dev, "guard.device.unknown"
	}
	if self.ID == dev.ID {
		return dev, "guard.device.self"
	}
	if !slices.Contains(g.RemoteDevices, dev.ID) {
		return dev, "guard.device.notlisted"
	}
	return dev, ""
}

// errNotTailscaled: the connection to the network's socket is not tailscaled's.
var errNotTailscaled = errors.New("the connection is not tailscaled's")

// sender is the device a request through the network's socket comes from, as
// Tailscale knows it, once the connection is known to be tailscaled's.
func (s *Server) sender(r *http.Request) (tailnet.Device, error) {
	local, ok := r.Context().Value(http.LocalAddrContextKey).(net.Addr)
	if !ok {
		return tailnet.Device{}, errNotTailscaled
	}
	server, err := parseAddrPort(local.String())
	if err != nil {
		return tailnet.Device{}, err
	}
	client, err := parseAddrPort(r.RemoteAddr)
	if err != nil {
		return tailnet.Device{}, err
	}
	uid, err := ownerOf(client, server)
	if err != nil {
		return tailnet.Device{}, err
	}
	if uid != 0 || myUID() == 0 { // tailscaled is root's; the panel never is
		return tailnet.Device{}, errNotTailscaled
	}
	fwd := r.Header.Values("X-Forwarded-For")
	if len(fwd) != 1 || strings.Contains(fwd[0], ",") {
		return tailnet.Device{}, errNotTailscaled
	}
	addr, err := netip.ParseAddr(strings.TrimSpace(fwd[0]))
	if err != nil || !tailnet.IsTailnetAddr(addr) {
		return tailnet.Device{}, errNotTailscaled
	}
	return s.tailnet().Whois(addr)
}

// guardDevice is one device of the list on the Guard page.
type guardDevice struct {
	ID, Name, OS string
	Listed       bool // in remote_devices
	Missing      bool // listed, but no longer among the user's devices
}

// guardDevices are the user's devices for the Guard page: the listed ones first, then
// the others, which can be added. Nothing when the panel cannot ask Tailscale.
func (s *Server) guardDevices(owner string, listed []string) (self tailnet.Device, out []guardDevice) {
	self, others, err := s.tailnet().Devices(owner)
	if err != nil {
		for _, id := range listed {
			out = append(out, guardDevice{ID: id, Name: id, Listed: true})
		}
		return tailnet.Device{}, out
	}
	for _, id := range listed {
		d := guardDevice{ID: id, Name: id, Listed: true, Missing: true}
		if i := slices.IndexFunc(others, func(o tailnet.Device) bool { return o.ID == id }); i >= 0 {
			d.Name, d.OS, d.Missing = others[i].Name, others[i].OS, false
		}
		out = append(out, d)
	}
	for _, o := range others {
		if !slices.Contains(listed, o.ID) {
			out = append(out, guardDevice{ID: o.ID, Name: o.Name, OS: o.OS})
		}
	}
	return self, out
}

// guardDeviceChange adds a device of the user's to remote_devices, or takes one away.
// Like every change of the page, only from a place that may change the guard
// (guardOnly), and sealed as the lists are.
func (s *Server) guardDeviceChange(v *view, r *http.Request) (string, error) {
	op, id := field(r, "op"), field(r, "value")
	if id == "" || len(id) > 100 {
		return "", errors.New(v.t("err.required", v.t("f.value")))
	}
	if op == "add" {
		owner := ""
		if rem := s.remote.Load(); rem != nil {
			owner = rem.Owner
		}
		if owner == "" {
			if st, err := s.tailnet().Status(); err == nil {
				owner = st.Owner
			}
		}
		_, others, err := s.tailnet().Devices(owner)
		if err != nil || owner == "" {
			return "", errors.New(v.t("guard.device.notailnet"))
		}
		if !slices.ContainsFunc(others, func(o tailnet.Device) bool { return o.ID == id }) {
			return "", errors.New(v.t("guard.err.op"))
		}
	}
	err := v.sealed(func(g *config.Guard) error {
		switch op {
		case "add":
			if slices.Contains(g.RemoteDevices, id) {
				return nil
			}
			g.RemoteDevices = append(g.RemoteDevices, id)
		case "remove":
			i := slices.Index(g.RemoteDevices, id)
			if i < 0 {
				return nil
			}
			g.RemoteDevices = slices.Delete(g.RemoteDevices, i, i+1)
		default:
			return errors.New(v.t("guard.err.op"))
		}
		return config.SaveGuard(v.c.Dir, *g)
	})
	return "/guard", err
}
