- **On Windows, the guard no longer takes `gcim` for `Get-CimInstance`.** Windows
  PowerShell has no such alias: there the word runs whatever program on the PATH is
  called so, and the guard let it through as a read. Now it stops it.
