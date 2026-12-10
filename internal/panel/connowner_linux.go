package panel

import (
	"net/netip"
	"os"
)

// procNet are the files the kernel lists TCP sockets in; tests change them.
var procNet = []string{"/proc/net/tcp", "/proc/net/tcp6"}

// connOwner is the uid that owns the client end of a TCP connection on this machine.
func connOwner(client, server netip.AddrPort) (int, error) {
	for _, path := range procNet {
		f, err := os.Open(path)
		if err != nil {
			continue
		}
		uid, ok := connOwnerIn(f, client, server)
		_ = f.Close()
		if ok {
			return uid, nil
		}
	}
	return 0, errConnOwner
}
