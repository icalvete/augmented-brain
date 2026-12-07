package guard

import (
	"strings"
	"testing"
	"time"
)

// On Windows, gsudo is the one way to become the administrator: denied without a root
// exception, asked with one, and the command it runs checked as well. What would stay
// elevated, or go past the administrator, is denied even with the exception.
func TestWindowsElevation(t *testing.T) {
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	none := Policy{Cwd: "/tmp", Hostname: "DESKTOP1", Now: now, Lang: "en"}
	with := none
	with.RootAsk = []RootException{{Host: "desktop1", Until: now.Add(time.Hour)}}
	push := "pu" + "sh"
	for _, c := range []struct {
		cmd           string
		without, with Verdict
	}{
		{"gsudo winget install Git.Git", Deny, Ask},
		{"gsudo -n winget install Git.Git", Deny, Ask},
		{"gsudo -u other winget list", Deny, Ask},
		{"gsudo -- sc query", Deny, Ask},
		{"gsudo git " + push, Deny, Deny}, // what runs elevated is checked too
		{"gsudo 'git " + push + "'", Deny, Deny},
		{"gsudo 'ls; git " + push + "'", Deny, Deny},
		{"gsudo rm -rf ~", Deny, Deny},
		{"gsudo", Deny, Deny}, // an elevated shell
		{"gsudo -n", Deny, Deny},
		{"gsudo cache on", Deny, Deny},
		{"gsudo cache on -d 10", Deny, Deny},
		{"gsudo config CacheMode Auto", Deny, Deny},
		{"gsudo -s whoami", Deny, Deny},
		{"gsudo --system whoami", Deny, Deny},
		{"gsudo --ti whoami", Deny, Deny},
		{"gsudo -i System whoami", Deny, Deny},
		{"gsudo --integrity=System whoami", Deny, Deny},
		{"gsudo -d dir", Deny, Deny},
		{"gsudo --keepShell winget list", Deny, Deny},
		{"gsudo !!", Deny, Deny},
		{"gsudo status", Allow, Allow},
		{"gsudo --version", Allow, Allow},
		{"gsudo -k", Allow, Allow},
		{"gsudo cache off", Allow, Allow},
		{"runas /user:Administrator cmd", Deny, Deny},
		{"runas /user:other notepad", Deny, Deny},
		{"sudo winget install Git.Git", Deny, Ask}, // Windows' own sudo, read as sudo
		{"schtasks /Create /TN x /TR x.exe /SC ONLOGON /RL HIGHEST", Deny, Ask},
		{"schtasks /Create /TN x /TR x.exe /SC DAILY /RU SYSTEM", Deny, Ask},
		{"schtasks /Create /TN x /TR x.exe /SC DAILY", Allow, Allow},
		{"schtasks /Query", Allow, Allow},
		{"sc create svc binPath= x.exe", Deny, Ask},
		{"sc config svc start= auto", Deny, Ask},
		{`sc \\db01 delete svc`, Deny, Ask},
		{"sc query svc", Allow, Allow},
		{`reg add HKLM\Software\X /v a /d b`, Deny, Ask},
		{`reg add HKEY_LOCAL_MACHINE\Software\X /v a /d b`, Deny, Ask},
		{`reg delete \\db01\HKLM\Software\X /f`, Deny, Ask},
		{`reg import x.reg`, Deny, Ask},
		{`reg add HKCU\Software\X /v a /d b`, Allow, Allow},
		{`reg query HKLM\Software\X`, Allow, Allow},
	} {
		if got := none.Command(c.cmd); got.Verdict != c.without {
			t.Errorf("%q without an exception: %v (%s), want %v", c.cmd, got.Verdict, got.Reason, c.without)
		}
		if got := with.Command(c.cmd); got.Verdict != c.with {
			t.Errorf("%q with an exception: %v (%s), want %v", c.cmd, got.Verdict, got.Reason, c.with)
		}
	}

	// In PowerShell, gsudo runs its command as PowerShell: only what reads.
	for _, c := range []struct {
		cmd           string
		without, with Verdict
	}{
		{`gsudo Get-Content C:\Windows\System32\config\x.log`, Deny, Ask},
		{"gsudo Get-ChildItem C:\\ProgramData -Force", Deny, Ask},
		{"gsudo Remove-Item x", Deny, Deny},
		{"gsudo Get-Item $(Remove-Item x)", Deny, Deny},
		{"gsudo cache on", Deny, Deny},
		{"gsudo", Deny, Deny},
		{"gsudo status", Allow, Allow},
		{"sudo Get-Process", Deny, Ask},
		{"Start-Process powershell -Verb RunAs", Deny, Deny},
		{"saps notepad -Verb runas", Deny, Deny},
		{"Get-Date; gsudo Get-Process", Deny, Ask},
	} {
		if got := none.PowerShellCommand(c.cmd); got.Verdict != c.without {
			t.Errorf("PowerShell %q without an exception: %v (%s), want %v", c.cmd, got.Verdict, got.Reason, c.without)
		}
		if got := with.PowerShellCommand(c.cmd); got.Verdict != c.with {
			t.Errorf("PowerShell %q with an exception: %v (%s), want %v", c.cmd, got.Verdict, got.Reason, c.with)
		}
	}

	// The reasons send the assistant to the one way that is read.
	for _, r := range []string{
		none.Command("runas /user:x cmd").Reason,
		none.PowerShellCommand("Start-Process x -Verb RunAs").Reason,
		with.Command("gsudo cache on").Reason,
	} {
		if !strings.Contains(r, "gsudo <command>") {
			t.Errorf("reason without gsudo: %q", r)
		}
	}
}
