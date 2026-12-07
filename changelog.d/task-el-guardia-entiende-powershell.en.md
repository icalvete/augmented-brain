- **On Windows, Claude can read the system with PowerShell, and become the administrator
  safely.** The guard used to stop every PowerShell command. Now it lets through the
  cmdlets that only read (`Get-ChildItem`, `Get-Content`, `Get-CimInstance`…) and stops
  the rest, above all what could hide a command inside a reading one (`$( )`, `{ }`,
  `[IO.File]::`, redirections). With a root exception, `gsudo <command>` asks you, and the
  command it runs is checked too; `runas`, `Start-Process -Verb RunAs`, gsudo's cache and
  an elevated shell are stopped. `augmented-brain doctor` warns when gsudo keeps its
  elevation or when you started from a terminal run as administrator.
