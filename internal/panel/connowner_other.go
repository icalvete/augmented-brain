//go:build !linux

package panel

import "net/netip"

// connOwner cannot be told here: the remote panel only shows the guard's lists.
func connOwner(client, server netip.AddrPort) (int, error) { return 0, errConnOwner }
