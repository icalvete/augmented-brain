package main

import (
	"fmt"
	"net"
	"os"
	"os/user"
	"strings"
)

// panelTunnelAddrs lists this machine's interface addresses; tests replace it.
var panelTunnelAddrs = func() []net.IP {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return nil
	}
	var ips []net.IP
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok {
			ips = append(ips, n.IP)
		}
	}
	return ips
}

// tailscaleNet is the CGNAT range Tailscale gives its devices: reachable only inside
// the user's network, so it is not taken as this machine's public address.
var tailscaleNet = &net.IPNet{IP: net.IPv4(100, 64, 0, 0), Mask: net.CIDRMask(10, 32)}

// publicIP says whether ip can be reached from the internet.
func publicIP(ip net.IP) bool {
	return ip != nil && ip.IsGlobalUnicast() && !ip.IsPrivate() && !tailscaleNet.Contains(ip)
}

// panelTunnel is the ssh command that brings the panel on port to the computer the
// user is connected from, or "" when this is not an SSH session. sshConn is
// SSH_CONNECTION ("client_ip client_port server_ip server_port"). The host is the
// address the user connected to when it is public; if not (a Tailscale or private
// address), this machine's first public address; failing that, the one connected to.
func panelTunnel(sshConn, login string, port int, addrs []net.IP) string {
	f := strings.Fields(sshConn)
	if len(f) != 4 || port <= 0 {
		return ""
	}
	host := net.ParseIP(f[2])
	if host == nil {
		return ""
	}
	if !publicIP(host) {
		for _, ip := range addrs {
			if publicIP(ip) && ip.To4() != nil {
				host = ip
				break
			}
		}
	}
	cmd := fmt.Sprintf("ssh -N -L %d:127.0.0.1:%d", port, port)
	// The ssh port only goes when it is not the default: it is the one the user used,
	// valid for the public address too only if both listen on it (the usual case).
	if f[3] != "22" {
		cmd += " -p " + f[3]
	}
	target := host.String()
	if login != "" {
		target = login + "@" + target
	}
	return cmd + " " + target
}

// panelTunnelHere is panelTunnel for this process: its SSH session and its user.
func panelTunnelHere(port int) string {
	login := os.Getenv("USER")
	if login == "" {
		if u, err := user.Current(); err == nil {
			login = u.Username
		}
	}
	return panelTunnel(os.Getenv("SSH_CONNECTION"), login, port, panelTunnelAddrs())
}
