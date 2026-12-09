package guard

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/icalvete/augmented-brain/internal/paths"
)

// PowerShell's readers pass; anything the guard does not read in it, or that is not a
// reader, is denied, above all a reader with something else hidden inside.
func TestPowerShellCommand(t *testing.T) {
	p := Policy{Cwd: t.TempDir(), Lang: "en"}
	for _, c := range []struct {
		cmd  string
		want Verdict
	}{
		// readers
		{"Get-Date", Allow},
		{"get-date", Allow},
		{"Get-ChildItem C:\\Users -Recurse -Filter *.txt", Allow},
		{"ls", Allow},
		{"dir 'C:\\Program Files'", Allow},
		{`Get-Content "C:\notes\a b.txt" -Tail 20`, Allow},
		{"Get-CimInstance -ClassName Win32_BIOS | Select-Object Manufacturer,SerialNumber", Allow},
		{"Get-CimInstance Win32_OperatingSystem | Format-List *", Allow},
		{"Get-Process | Where-Object CPU -gt 10 | Sort-Object CPU -Descending | Select-Object -First 5", Allow},
		{"Get-Service | ? Status -eq Running | ft Name,Status", Allow},
		{"Get-ItemProperty HKLM:\\SOFTWARE\\Microsoft\\Windows\\CurrentVersion", Allow},
		{"Get-Command git; Get-Command python", Allow},
		{"Get-Date\nGet-Location", Allow},
		{"Get-Process |\n  Select-Object -First 3", Allow},
		{"Get-Date # what day it is", Allow},
		{"Test-Path -Path:'C:\\x'", Allow},
		{"Select-String -Path *.go -Pattern 'func main'", Allow},
		{"Get-Content 'it''s.txt'", Allow},
		{"Write-Output 'a $b'", Allow}, // single quotes do not expand
		{"Get-ChildItem -LiteralPath x -- -y", Allow},
		{"Get-Date;;Get-Date;", Allow},
		{"Get-Date\r\nGet-Location\r\n", Allow},
		{`Get-Item "a""b"`, Allow},

		// not readers
		{"gcim Win32_BIOS", Deny}, // not an alias in Windows PowerShell 5.1: a program
		{"Remove-Item C:\\x", Deny},
		{"rm x", Deny},
		{"Set-Content x y", Deny},
		{"Out-File x", Deny},
		{"Start-Process notepad", Deny},
		{"Start-Process powershell -Verb RunAs", Deny},
		{"Invoke-Expression 'rm x'", Deny},
		{"iex 'rm x'", Deny},
		{"Invoke-WebRequest https://example.com", Deny},
		{"curl https://example.com", Deny},
		{"Get-Secret token", Deny},
		{"Get-Credential", Deny},
		{"Get-Clipboard", Deny},
		{"Get-ChildItem | ForEach-Object Delete", Deny}, // calls a method of each file
		{"Get-ChildItem | % Delete", Deny},
		{"git push", Deny},
		{"Get-Date; Remove-Item x", Deny},
		{"Get-Date\nRemove-Item x", Deny},
		{"Get-ChildItem | Remove-Item", Deny},
		{".\\script.ps1", Deny},
		{". .\\profile.ps1", Deny},
		{"'Get-Date'", Deny},
		{"-Get-Date", Deny},

		// something hidden in a reader
		{"Get-Item $(Remove-Item x)", Deny},
		{"Get-Item $x", Deny},
		{"Get-Item @args", Deny},
		{`Get-Item "$(Remove-Item x)"`, Deny},
		{`Get-Item "a$env:USERNAME"`, Deny},
		{"Get-Item \"`$(x)\"", Deny},
		{"Get-ChildItem | Where-Object { $_.Delete() }", Deny},
		{"Get-ChildItem | Sort-Object { Remove-Item x }", Deny},
		{"[IO.File]::Delete('x')", Deny},
		{"Get-Item ([IO.File]::Delete('x'))", Deny},
		{"& rm x", Deny},
		{"& 'Remove-Item' x", Deny},
		{"Get-Date > x.txt", Deny},
		{"Get-Date >> x.txt", Deny},
		{"Get-Date 2>&1", Deny},
		{"Get-Date && rm x", Deny},
		{"Get-Date || rm x", Deny},
		{"Get-Date `\n; rm x", Deny},
		{"Get-Item --% x", Deny},
		{"Get-Date <# a #> ", Deny},
		{"Get-Item \u2018x\u2019; Remove-Item y", Deny}, // typographic quotes are quotes to PowerShell
		{"Get-Item \u2013Path x", Deny},                 // and an en dash a dash
		{"Get-Item 'x", Deny},
		{`Get-Item "x`, Deny},
		{"Get-Date |", Deny},
		{"Get-Date |; Get-Date", Deny},
		{"Get-Item 'a\u2019; Remove-Item x'", Deny},
		{"| Get-Date", Deny},
		{"Get-Date | | Get-Date", Deny},
		{"Get-Date\u00a0x", Deny},

		// another machine, another user
		{"Get-CimInstance Win32_BIOS -ComputerName db01", Deny},
		{"Get-CimInstance Win32_BIOS -Comp db01", Deny},
		{"Get-CimInstance Win32_BIOS -CN db01", Deny},
		{"Get-CimInstance Win32_BIOS -CimSession $s", Deny},
		{"Get-WinEvent -LogName System -ComputerName:db01", Deny},
		{"Get-Content x -Credential admin", Deny},
		{"Get-Module -PSSession s", Deny},

		// what is not a file
		{"Get-ChildItem Env:", Deny},
		{"dir env:", Deny},
		{"Get-Content env:AWS_SECRET_ACCESS_KEY", Deny},
		{"Get-Item -Path 'Env:\\PATH'", Deny},
		{"Get-Item -Path:'Env:\\PATH'", Deny},
		{"Get-Item -Path:Env:PATH", Deny},
		{"Get-Item Microsoft.PowerShell.Core\\Environment::PATH", Deny},
		{"Get-ChildItem Variable:", Deny},
		{"Get-Content Function:prompt", Deny},
		{"Write-Output env: | Get-ChildItem", Deny},
		{"Get-Content a,env:X", Deny},
	} {
		if got := p.PowerShellCommand(c.cmd); got.Verdict != c.want {
			t.Errorf("%q: %v (%s), want %v", c.cmd, got.Verdict, got.Reason, c.want)
		}
	}
}

// The reasons say what was found, so the assistant knows what to write instead.
func TestPowerShellReasons(t *testing.T) {
	p := Policy{Lang: "en"}
	for cmd, part := range map[string]string{
		"Get-Item $(rm x)":       "`$`",
		"Remove-Item x":          "`Remove-Item`",
		"Get-Process -Comp db01": "`-Comp`",
		"dir env:":               "`env:`",
	} {
		if got := p.PowerShellCommand(cmd).Reason; !strings.Contains(got, part) {
			t.Errorf("%q: %q, want it to name %s", cmd, got, part)
		}
	}
}

// A secret written in the line, or the panel's token, is refused as in Bash.
func TestPowerShellSecretsAndPanel(t *testing.T) {
	cfg := t.TempDir()
	if r, err := paths.Resolve(cfg); err == nil {
		cfg = r // as the hook does: on Windows, the long form of RUNNER~1
	}
	p := Policy{Cwd: cfg, Lang: "en", Hidden: []string{filepath.Join(cfg, panelFile)}}
	for _, cmd := range []string{
		"Get-Content " + filepath.Join(cfg, panelFile),
		"Get-Content panel.json",
		"Write-Output ghp_" + strings.Repeat("a", 36),
	} {
		if got := p.PowerShellCommand(cmd); got.Verdict != Deny {
			t.Errorf("%q: %v, want Deny", cmd, got.Verdict)
		}
	}
	if got := p.PowerShellCommand("Get-ChildItem -Path " + cfg); got.Verdict != Deny {
		t.Errorf("the folder of the token: %v", got.Verdict)
	}
	if got := p.PowerShellCommand("Get-Date " + strings.Repeat("a", maxCommand)); got.Verdict != Ask {
		t.Errorf("too long: %v", got.Verdict)
	}
	if got := p.PowerShellCommand("Get-Content notes.txt"); got.Verdict != Allow {
		t.Errorf("another file: %v (%s)", got.Verdict, got.Reason)
	}
}

// Outside the spaces, with reach = "spaces", the guard leaves PowerShell alone, as it
// leaves root and the other general rules.
func TestPowerShellOutside(t *testing.T) {
	p := Policy{Outside: true}
	if got := p.PowerShellCommand("Remove-Item x"); got.Verdict != Allow {
		t.Errorf("outside: %v", got.Verdict)
	}
}
