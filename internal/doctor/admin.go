package doctor

import (
	"runtime"
	"strings"
	"time"

	"github.com/icalvete/augmented-brain/internal/i18n"
	"github.com/icalvete/augmented-brain/internal/runlimit"
)

// elevated and gsudoMode ask Windows and gsudo; the tests replace them, since a CI
// machine may run them elevated, with a gsudo of its own.
var (
	elevated  = processElevated
	gsudoMode = gsudoCacheMode
)

// adminChecks warns about two ways to be the administrator on Windows that the guard
// cannot see, since it checks one command at a time: this program, and so Claude Code
// started from the same place, running elevated; and gsudo caching its elevation, so
// that a process the guard let through (a script) can elevate itself with no prompt.
func adminChecks(e Env) []Check {
	var out []Check
	isElevated := e.Elevated
	if isElevated == nil {
		isElevated = elevated
	}
	if isElevated() {
		out = append(out, Check{Warning, i18n.T(e.Lang, "doctor.elevated"), i18n.T(e.Lang, "doctor.elevated.fix")})
	}
	cacheMode := e.GsudoCacheMode
	if cacheMode == nil {
		if runtime.GOOS != "windows" {
			return out
		}
		cacheMode = gsudoMode
	}
	if _, err := e.LookPath("gsudo"); err != nil {
		return out
	}
	if mode, err := cacheMode(); err == nil && strings.EqualFold(mode, "auto") {
		out = append(out, Check{Warning, i18n.T(e.Lang, "doctor.gsudocache"), i18n.T(e.Lang, "doctor.gsudocache.fix")})
	}
	return out
}

// gsudoCacheMode asks gsudo for its CacheMode setting: Explicit (the default),
// Auto or Disabled. It prints a line such as `CacheMode = "Auto"`.
func gsudoCacheMode() (string, error) {
	b, err := runlimit.Output(5*time.Second, "gsudo", "config", "CacheMode")
	if err != nil {
		return "", err
	}
	_, value, _ := strings.Cut(string(b), "=")
	return strings.Trim(strings.TrimSpace(value), `"'`), nil
}
