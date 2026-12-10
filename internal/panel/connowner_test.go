package panel

import (
	"net/netip"
	"strings"
	"testing"
)

// The owner of a socket is read from the kernel's table, v4 and v6 (v4-mapped).
func TestConnOwnerIn(t *testing.T) {
	const table = `  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode
   0: 0100007F:9C40 0100007F:270F 01 00000000:00000000 00:00000000 00000000     0        0 1 1 0
   1: 0100007F:9C41 0100007F:270F 01 00000000:00000000 00:00000000 00000000  1000        0 2 1 0
   2: 0000000000000000FFFF00000100007F:9C42 0000000000000000FFFF00000100007F:270F 01 00000000:00000000 00:00000000 00000000  0 0 3 1 0
`
	server := netip.MustParseAddrPort("127.0.0.1:9999")
	for _, c := range []struct {
		client string
		uid    int
		found  bool
	}{
		{"127.0.0.1:40000", 0, true},
		{"127.0.0.1:40001", 1000, true},
		{"127.0.0.1:40002", 0, true}, // tcp6, v4-mapped
		{"127.0.0.1:40003", 0, false},
	} {
		uid, ok := connOwnerIn(strings.NewReader(table), netip.MustParseAddrPort(c.client), server)
		if ok != c.found || uid != c.uid {
			t.Errorf("%s: %d %v", c.client, uid, ok)
		}
	}
}
