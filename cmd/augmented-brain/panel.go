package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/signal"
	"os/user"
	"syscall"

	"github.com/icalvete/augmented-brain/internal/config"
	"github.com/icalvete/augmented-brain/internal/hostmem"
	"github.com/icalvete/augmented-brain/internal/i18n"
	"github.com/icalvete/augmented-brain/internal/panel"
	"github.com/icalvete/augmented-brain/internal/tailnet"
	"github.com/icalvete/augmented-brain/internal/termqr"
)

// panelTailnet is the Tailscale `panel remote` uses; tests replace it with a fake.
var panelTailnet = tailnet.New

// tailscaleAdmin is the page of Tailscale's admin console where HTTPS is turned on.
const tailscaleAdmin = "https://login.tailscale.com/admin/dns"

// panelNoBrowser is panel's one flag, read by hand (panel takes stop and serve too).
const panelNoBrowser = "no-browser"

// underClaude says whether a Claude Code session started this program, however deep:
// a claude process among its parents. Tests set it.
var underClaude = func() bool { return hostmem.UnderClaude(hostmem.Local, os.Getpid()) }

// runByAssistant says whether the assistant runs this command: CLAUDECODE is set, or a
// claude process is among its parents (the variable alone can be removed: env -u).
// Then the panel's address is never printed.
func runByAssistant() bool { return os.Getenv("CLAUDECODE") != "" || underClaude() }

// cmdPanel opens the panel: it starts the server in a detached process (or finds the
// one running), prints its address, opens the browser, and returns at once.
// AB_NO_BROWSER=1 or --no-browser only prints the address. Run by the assistant
// (runByAssistant), it never prints one: without a browser it says to run it in a
// terminal of the user's own.
func cmdPanel(args []string, out, errOut io.Writer) int {
	c, ok := loadConfig(errOut)
	if !ok {
		return 1
	}
	dir, l := c.Dir, c.Language
	sub, remote := "", false
	noBrowser := os.Getenv("AB_NO_BROWSER") == "1"
	for _, a := range args {
		switch a {
		case "--" + panelNoBrowser, "-" + panelNoBrowser: // one dash or two, as Go's other flags
			noBrowser = true
		case "--remote": // panel serve --remote, the detached server of panel remote
			remote = true
		case "stop", "serve", "remote":
			sub = a
		default:
			fmt.Fprintln(errOut, i18n.T(l, "usage.panel"))
			return 2
		}
	}
	switch sub {
	case "serve":
		// The detached server itself; `augmented-brain panel` starts it.
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		tn := panelTailnet()
		// What the panel needs to answer through the network; also asked later, when
		// `panel remote` finds this panel running and has it switch in place.
		publish := func() (*panel.Remote, error) {
			st, err := tn.Status()
			if err != nil {
				return nil, err
			}
			// Taken back when the panel stops: only the port recorded as this
			// configuration's, and only while Tailscale still points at it.
			unpublish := func() error {
				port := tailnet.Published(dir)
				err := tn.Unserve(port)
				if err == nil {
					tailnet.Forget(dir, port)
				}
				return err
			}
			return &panel.Remote{Host: st.Host(), Owner: st.Owner, Unpublish: unpublish}, nil
		}
		var r *panel.Remote
		if remote {
			var err error
			if r, err = publish(); err != nil {
				fmt.Fprintln(errOut, err)
				return 1
			}
		}
		if err := panel.ServeWith(ctx, dir, panel.Idle, r, publish); err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
		return 0
	case "remote":
		return panelRemote(c, out, errOut)
	case "stop":
		stopped, err := panel.Stop(dir)
		if err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
		if stopped {
			fmt.Fprintln(out, i18n.T(l, "panel.cli.stopped"))
		} else {
			fmt.Fprintln(out, i18n.T(l, "panel.cli.none"))
		}
		return 0
	}
	byAssistant := runByAssistant()
	if byAssistant && noBrowser {
		// Run by the assistant with no browser to open: an address it printed would be
		// one the assistant reads. None is made; the user runs it in a terminal of theirs.
		fmt.Fprintln(out, i18n.T(l, "panel.cli.own.terminal"))
		return 0
	}
	self, err := os.Executable()
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	wd, _ := os.Getwd()
	page := panelPage(c, wd)
	info, started, err := panel.Start(dir, self)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	t, err := panel.Ticket(info, page, false)
	if err != nil {
		// A panel of an earlier program, without tickets: start this one instead.
		if _, err = panel.Stop(dir); err == nil {
			if info, started, err = panel.Start(dir, self); err == nil {
				t, err = panel.Ticket(info, page, false)
			}
		}
		if err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
	}
	address := info.TicketURL(t)
	opened := !noBrowser && panel.OpenBrowser(dir, address) == nil
	switch {
	case byAssistant && !opened:
		// The browser could not open (no desktop, a session in the background): the
		// ticket goes unused and expires; the address is never printed for the assistant.
		fmt.Fprintln(out, i18n.T(l, "panel.cli.own.terminal"))
		return 0
	case byAssistant:
		// Run by the assistant (/brain:panel): the browser has the link, and the
		// assistant does not need it. It never sees an address that opens the panel.
		if started {
			fmt.Fprintln(out, i18n.T(l, "panel.cli.opened"))
		} else {
			fmt.Fprintln(out, i18n.T(l, "panel.cli.opened.running"))
		}
	default:
		if started {
			fmt.Fprintln(out, i18n.T(l, "panel.cli.started", address))
		} else {
			fmt.Fprintln(out, i18n.T(l, "panel.cli.running", address))
		}
		if !opened {
			fmt.Fprintln(out, i18n.T(l, "panel.cli.nobrowser"))
			// Over SSH the address only works on the user's own computer through a
			// tunnel: print the command that makes it.
			if tunnel := panelTunnelHere(info.Port); tunnel != "" {
				fmt.Fprintln(out, i18n.T(l, "panel.cli.tunnel", tunnel))
			}
		}
		fmt.Fprintln(out, i18n.T(l, "panel.cli.once"))
	}
	fmt.Fprintln(out, i18n.T(l, "panel.cli.idle"))
	return 0
}

// panelPage is the page to open: Today, on the space of the folder the panel was asked
// for in (so /brain:panel in a work session shows work), or else the panel's first
// page, which shows the default space.
func panelPage(c *config.Config, wd string) string {
	if s := c.SpaceFor(wd); s != nil {
		return "today?s=" + url.QueryEscape(s.Name)
	}
	return ""
}

// panelRemote is `panel remote`: the panel, also published to the user's own Tailscale
// network, with its address and a QR code to open it from the phone. What is missing
// (Tailscale, HTTPS in the network, the operator setting) is explained, never done.
func panelRemote(c *config.Config, out, errOut io.Writer) int {
	l := c.Language
	tn := panelTailnet()
	st, err := tn.Status()
	if err == nil && !st.HTTPS {
		err = tailnet.ErrNoHTTPS
	}
	mine := ownPorts(c.Dir)
	if err == nil {
		var cur string
		if cur, err = tn.Served(); err == nil && cur != "" && !tailnet.Ours(cur, mine...) {
			err = tailnet.ErrPortTaken
		}
	}
	if err != nil {
		fmt.Fprintln(errOut, explainTailnet(l, err))
		return 1
	}
	if runByAssistant() {
		// Run by the assistant: the address and its QR code would be printed where the
		// assistant reads them. Nothing is published; the user runs it in a terminal.
		fmt.Fprintln(out, i18n.T(l, "panel.remote.own.terminal"))
		return 0
	}
	self, err := os.Executable()
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	info, how, err := panel.GoRemote(c.Dir, self)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	wd, _ := os.Getwd()
	page := panelPage(c, wd)
	t, err := panel.Ticket(info, page, true)
	if err != nil {
		// A panel of an earlier program, without tickets: start this one instead.
		if _, err = panel.Stop(c.Dir); err == nil {
			if info, _, err = panel.GoRemote(c.Dir, self); err == nil {
				how = panel.Restarted
				t, err = panel.Ticket(info, page, true)
			}
		}
		if err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
	}
	if info.RemotePort == 0 {
		fmt.Fprintln(errOut, "the panel has no socket for the network")
		return 1
	}
	// Recorded first: whatever happens next, only this port is ever taken back.
	if err := tailnet.Record(c.Dir, info.RemotePort); err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	if err := tn.Serve(info.RemotePort, mine...); err != nil {
		if how == panel.Switched {
			// The panel was open and went remote for this: it goes back to local only,
			// and the pages open in the browser go on as they were.
			_ = panel.GoLocal(c.Dir)
		}
		fmt.Fprintln(errOut, explainTailnet(l, err))
		return 1
	}
	if how == panel.Restarted {
		fmt.Fprintln(out, i18n.T(l, "panel.remote.restarted"))
	}
	_ = tailnet.MarkUsed(c.Dir)
	address := info.RemoteTicketURL(t)
	fmt.Fprintln(out, i18n.T(l, "panel.remote.open", address))
	if code := qrText(address); code != "" {
		fmt.Fprintln(out, "\n"+i18n.T(l, "panel.remote.qr"))
		fmt.Fprint(out, code)
	}
	fmt.Fprintln(out, "\n"+i18n.T(l, "panel.remote.idle", st.Owner))
	return 0
}

// ownPorts are the local ports Tailscale may point at for this configuration's panel:
// the one recorded, and the local port of a remote panel of an earlier program still
// running (it published that one, and recorded none).
func ownPorts(dir string) []int {
	ports := []int{tailnet.Published(dir)}
	if i, ok := panel.ReadInfo(dir); ok && i.Remote != nil && i.RemotePort == 0 && panel.Alive(i) {
		ports = append(ports, i.Port)
	}
	return ports
}

// explainTailnet says in the user's language what is missing for the remote panel.
func explainTailnet(l string, err error) string {
	switch {
	case errors.Is(err, tailnet.ErrMissing):
		return i18n.T(l, "panel.remote.missing")
	case errors.Is(err, tailnet.ErrStopped):
		return i18n.T(l, "panel.remote.stopped")
	case errors.Is(err, tailnet.ErrNoHTTPS):
		return i18n.T(l, "panel.remote.nohttps", tailscaleAdmin)
	case errors.Is(err, tailnet.ErrOperator):
		name := os.Getenv("USER")
		if u, uerr := user.Current(); uerr == nil {
			name = u.Username
		}
		return i18n.T(l, "panel.remote.operator", "sudo tailscale set --operator="+name)
	case errors.Is(err, tailnet.ErrPortTaken):
		return i18n.T(l, "panel.remote.taken", tailnet.Port)
	}
	return err.Error()
}

// qrText draws text as a QR code with characters, for a terminal.
func qrText(text string) string { return termqr.Text(text) }
