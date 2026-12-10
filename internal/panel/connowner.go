package panel

import (
	"bufio"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"strconv"
	"strings"
)

// The remote panel's socket listens on 127.0.0.1, where `tailscale serve` sends what
// comes from the network. Tailscale strips the identity headers a request brings and
// writes its own, and X-Forwarded-For with the sender's address: trustworthy, but only
// on a connection tailscaled opened. Any program of the user (the assistant among them)
// can open one too and write any header. On Linux the kernel says who owns each socket
// (/proc/net/tcp): tailscaled runs as root, the user's programs do not. Elsewhere that
// cannot be told, and the remote panel never changes the guard's lists there.

// errConnOwner: the owner of the connection cannot be read on this system.
var errConnOwner = errors.New("the owner of a local connection cannot be read on this system")

// connOwnerIn finds, in the text of /proc/net/tcp or tcp6, the socket whose own end is
// client and whose other end is server, and returns its owner's uid.
func connOwnerIn(r io.Reader, client, server netip.AddrPort) (int, bool) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 4096), 1<<20)
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 8 || !strings.HasSuffix(f[0], ":") {
			continue // the header
		}
		local, ok1 := procAddr(f[1])
		remote, ok2 := procAddr(f[2])
		if !ok1 || !ok2 || local != client || remote != server {
			continue
		}
		uid, err := strconv.Atoi(f[7])
		if err != nil {
			return 0, false
		}
		return uid, true
	}
	return 0, false
}

// procAddr reads an address of /proc/net/tcp ("0100007F:1F90") or tcp6: the address in
// 32-bit words of the machine's order (little-endian on every Linux augmented brain
// runs on), the port in hex. A v4-mapped address is read as v4.
func procAddr(s string) (netip.AddrPort, bool) {
	a, p, ok := strings.Cut(s, ":")
	if !ok {
		return netip.AddrPort{}, false
	}
	port, err := strconv.ParseUint(p, 16, 16)
	if err != nil {
		return netip.AddrPort{}, false
	}
	b, err := hex.DecodeString(a)
	if err != nil || (len(b) != 4 && len(b) != 16) {
		return netip.AddrPort{}, false
	}
	for i := 0; i < len(b); i += 4 { // each word little-endian
		b[i], b[i+1], b[i+2], b[i+3] = b[i+3], b[i+2], b[i+1], b[i]
	}
	addr, _ := netip.AddrFromSlice(b)
	return netip.AddrPortFrom(addr.Unmap(), uint16(port)), true
}

// parseAddrPort reads an address as net/http gives it (RemoteAddr, the local address),
// v4-mapped read as v4.
func parseAddrPort(s string) (netip.AddrPort, error) {
	ap, err := netip.ParseAddrPort(s)
	if err != nil {
		return netip.AddrPort{}, fmt.Errorf("address %q: %v", s, err)
	}
	return netip.AddrPortFrom(ap.Addr().Unmap(), ap.Port()), nil
}
