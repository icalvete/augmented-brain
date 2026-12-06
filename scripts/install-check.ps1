# install-check.ps1 - the Windows installer from nothing, hands-off, and a check of what
# it left. The Windows twin of install-check.sh.
#
#   powershell -ExecutionPolicy Bypass -File scripts\install-check.ps1
#
# Builds the Windows archive from this checkout, runs install.ps1 against it answering
# yes to everything (AB_YES=1), in Spanish, with the plugin from this checkout. Then it
# checks what a newcomer would get: Git, Claude Code, the program, the PATH, the two
# spaces, the default space, the plugin and its MCP server, the first-session interview,
# doctor, that a second run only updates, and that uninstall removes the program and the
# plugin, keeps the notes, and a new install brings them back. Last, the update people
# make: from the release published last on GitHub to this checkout's, keeping every note
# (AB_CHECK_NO_NETWORK=1 skips it).
#
# It installs Git, Claude Code and the program for the user who runs it, so run it on a
# throwaway machine: GitHub Actions does (.github/workflows/windows.yml), and so does the
# Windows VM in test/vm/windows-11 from its "clean" snapshot. The desktop app is skipped
# unless AB_CHECK_DESKTOP=1.
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
$Root = Split-Path -Parent $PSScriptRoot
$Tmp = Join-Path ([IO.Path]::GetTempPath()) ("ab-check-" + [Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $Tmp | Out-Null
$script:fails = 0
function Ok([string]$what) { Write-Host "  OK    $what" }
function Bad([string]$what) { Write-Host "  FAIL  $what"; $script:fails++ }
function Check([string]$what, [scriptblock]$test) {
  $r = $false
  try { $r = [bool](& $test) } catch {}
  if ($r) { Ok $what } else { Bad $what }
}

# Trust a folder in Claude Code's configuration, as its trust dialog does, with the path
# as written and with forward slashes.
function Trust([string]$folder) {
  $dir = if ($env:CLAUDE_CONFIG_DIR) { $env:CLAUDE_CONFIG_DIR } else { $env:USERPROFILE }
  $file = Join-Path $dir '.claude.json'
  $cfg = if (Test-Path $file) { Get-Content -Raw $file | ConvertFrom-Json } else { [pscustomobject]@{} }
  if (-not $cfg.PSObject.Properties['projects']) { $cfg | Add-Member -NotePropertyName projects -NotePropertyValue ([pscustomobject]@{}) }
  foreach ($p in @($folder, ($folder -replace '\\', '/'))) {
    $cfg.projects | Add-Member -Force -NotePropertyName $p -NotePropertyValue ([pscustomobject]@{ hasTrustDialogAccepted = $true })
  }
  [IO.File]::WriteAllText($file, ($cfg | ConvertTo-Json -Depth 50))
}

try {
  Write-Host "1. build the Windows archive from this checkout"
  $version = '0.0.0-check'
  $arch = if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64') { 'arm64' } else { 'amd64' }
  $name = "augmented-brain_${version}_windows_$arch"
  $rel = Join-Path $Tmp 'release'
  New-Item -ItemType Directory -Path (Join-Path $rel $name) -Force | Out-Null
  Push-Location $Root
  try {
    $env:CGO_ENABLED = '0'
    go build -trimpath -ldflags "-s -w -X github.com/icalvete/augmented-brain/internal/version.Version=$version" -o (Join-Path $rel "$name\augmented-brain.exe") ./cmd/augmented-brain
    if ($LASTEXITCODE -ne 0) { throw "go build failed" }
  } finally { Pop-Location }
  Copy-Item (Join-Path $Root 'LICENSE'), (Join-Path $Root 'README.md') (Join-Path $rel $name)
  Compress-Archive -Path (Join-Path $rel $name) -DestinationPath (Join-Path $rel "$name.zip")
  $hash = (Get-FileHash -Algorithm SHA256 (Join-Path $rel "$name.zip")).Hash.ToLower()
  Set-Content -Path (Join-Path $rel 'checksums.txt') -Value "$hash  $name.zip" -Encoding Ascii

  # A newcomer's PATH does not have ~\.local\bin yet.
  $dir = Join-Path $env:USERPROFILE '.local\bin'
  $env:Path = ($env:Path -split ';' | Where-Object { $_ -and $_.TrimEnd('\') -ine $dir }) -join ';'

  Write-Host "2. run the installer, hands-off"
  $env:AB_YES = '1'; $env:AB_LANGUAGE = 'es'
  $env:AB_NO_DESKTOP = if ($env:AB_CHECK_DESKTOP -eq '1') { '' } else { '1' }
  # GitHub's runners have gh, a newcomer does not: the offer must run.
  $env:AB_GH_ABSENT = '1'
  $env:AB_RELEASE_URL = ([Uri]$rel).AbsoluteUri
  # No AB_MARKETPLACE: the plugin must come from the program itself.
  $env:AB_MARKETPLACE = $null
  # Other programs write to stderr even when all goes well; only what they say counts.
  $ErrorActionPreference = 'Continue'
  $log = & powershell -NoProfile -ExecutionPolicy Bypass -File (Join-Path $Root 'install.ps1') 2>&1 | Out-String
  $log -split "`n" | ForEach-Object { "    | $_" }
  if ($log -match 'augmented brain: ') { Bad "install.ps1 stopped with an error" }

  Write-Host "3. what a newcomer gets"
  $env:Path = [Environment]::GetEnvironmentVariable('Path', 'User') + ';' + [Environment]::GetEnvironmentVariable('Path', 'Machine')
  $ab = Join-Path $dir 'augmented-brain.exe'
  Check "program in ~\.local\bin" { Test-Path $ab }
  Check "~\.local\bin in the user's PATH" { [Environment]::GetEnvironmentVariable('Path', 'User') -split ';' | Where-Object { $_.TrimEnd('\') -ieq $dir } }
  Check "Git installed" { Get-Command git -ErrorAction SilentlyContinue }
  Check "Claude Code installed" { Test-Path (Join-Path $dir 'claude.exe') }
  Check "gh installed next to the program, and it runs" { $null = & (Join-Path $dir 'gh.exe') --version; $LASTEXITCODE -eq 0 }
  Check "the installer said what gh is for" { $log -match 'repositorio privado de tu cuenta de GitHub' }
  $cfg = Join-Path $env:APPDATA 'augmented-brain\config.toml'
  Check "configuration in Spanish" { Select-String -Path $cfg -Pattern '^language = "es"' -Quiet }
  Check "default space is personal" { Select-String -Path $cfg -Pattern '^default_space = "personal"' -Quiet }
  Check "space trabajo, notes inside" { Test-Path "$env:USERPROFILE\augmented-brain\trabajo\notas\MEMORY.md" }
  Check "space personal, notes inside" { Test-Path "$env:USERPROFILE\augmented-brain\personal\notas\MEMORY.md" }
  Check "plugin installed" { (claude plugin list 2>&1 | Out-String) -match 'brain@augmented-brain' }
  # The plugin travels with the program: Claude Code reads it from the configuration
  # folder, and it is this checkout's, never what is on GitHub's main.
  $market = Join-Path $env:APPDATA 'augmented-brain\marketplace'
  function LocalPlugin {
    $m = (claude plugin marketplace list --json 2>$null | Out-String | ConvertFrom-Json) | Where-Object { $_.name -eq 'augmented-brain' }
    $theirs = (Get-Content -Raw (Join-Path $market 'plugin\hooks\hooks.json')) -replace "`r", ''
    $ours = (Get-Content -Raw (Join-Path $Root 'plugin\hooks\hooks.json')) -replace "`r", ''
    $m -and $m.path.TrimEnd('\') -ieq $market -and $theirs -eq $ours
  }
  Check "the plugin comes from the program's folder" { LocalPlugin }
  # Claude Code checks a project's MCP servers only in a folder the user trusts
  # ("Not checked (folder not trusted)"): trust it as the dialog would.
  Trust "$env:USERPROFILE\augmented-brain\trabajo"
  Push-Location "$env:USERPROFILE\augmented-brain\trabajo"
  try {
    $mcp = claude mcp list 2>&1 | Out-String
    Check "its MCP server connects" { $mcp -match 'plugin:brain:augmented-brain: .*Connected' }
    # On a failure, show what Claude said: the line alone says nothing about why.
    if ($mcp -notmatch 'plugin:brain:augmented-brain: .*Connected') { Write-Host ($mcp -replace '(?m)^', '    | ') }
  } finally { Pop-Location }
  $scratch = Join-Path $Tmp 'scratch'
  New-Item -ItemType Directory -Path $scratch | Out-Null
  Push-Location $scratch
  try { $start = (@{ cwd = $scratch } | ConvertTo-Json -Compress) | & $ab hook session-start | Out-String } finally { Pop-Location }
  Check "outside the folders, the personal space loads" { $start -match 'the default space, personal, is loaded' }
  Check "and the first-session interview starts" { $start -match 'First session: get to know the user' }
  Push-Location "$env:USERPROFILE\augmented-brain\trabajo"
  try { & $ab doctor | Out-Null; $code = $LASTEXITCODE } finally { Pop-Location }
  Check "doctor finds nothing missing" { $code -eq 0 }
  $again = & powershell -NoProfile -ExecutionPolicy Bypass -File (Join-Path $Root 'install.ps1') 2>&1 | Out-String
  Check "a second run only updates" { $again -match 'Ya estaba configurado' }

  # An old Claude Code is offered an update; a current one is left alone. A fake claude,
  # first in the PATH, says its version and records when it is asked to update.
  $fake = Join-Path $env:TEMP 'ab-fake-claude'
  New-Item -ItemType Directory -Force $fake | Out-Null
  $marker = Join-Path $fake 'updated'
  Set-Content -Encoding ascii (Join-Path $fake 'claude.cmd') "@echo off`r`nif ""%1""==""--version"" echo 2.1.100 (Claude Code)`r`nif ""%1""==""update"" type nul > ""$marker""`r`nexit /b 0"
  $stable = Join-Path $fake 'stable'
  $env:AB_CLAUDE_STABLE_URL = ([Uri]$stable).AbsoluteUri
  $savedPath = $env:Path
  $env:Path = "$fake;$env:Path"
  try {
    Set-Content -Encoding ascii $stable '2.1.292'
    $old = & powershell -NoProfile -ExecutionPolicy Bypass -File (Join-Path $Root 'install.ps1') 2>&1 | Out-String
    Check "an old Claude Code is offered an update" { $old -match 'versi.n 2\.1\.100 y la actual es la 2\.1\.292' }
    Check "and updated with its own updater" { Test-Path $marker }
    Remove-Item -Force $marker -ErrorAction SilentlyContinue
    Set-Content -Encoding ascii $stable '2.1.50'
    $cur = & powershell -NoProfile -ExecutionPolicy Bypass -File (Join-Path $Root 'install.ps1') 2>&1 | Out-String
    Check "a current Claude Code is left alone" { -not (Test-Path $marker) -and -not ($cur -match 'la actual es') }
    # Where augmented brain acts: AB_YES=1 above left the whole computer; AB_REACH keeps
    # it to the spaces, in a configuration folder of its own (with nobody to ask, CI
    # cannot answer the question itself).
    $guard = Join-Path $env:APPDATA 'augmented-brain\guard.toml'
    Check "AB_YES=1 leaves it on the whole computer" { -not ((Test-Path $guard) -and (Select-String -Path $guard -Pattern '^reach' -Quiet)) }
    $env:AB_CONFIG_DIR = Join-Path $Tmp 'reach-cfg'
    $env:AB_REACH = 'spaces'
    $reach = & powershell -NoProfile -ExecutionPolicy Bypass -File (Join-Path $Root 'install.ps1') 2>&1 | Out-String
    $guard = Join-Path $env:AB_CONFIG_DIR 'guard.toml'
    Check "AB_REACH=spaces keeps it to the spaces" { (Test-Path $guard) -and (Select-String -Path $guard -Pattern '^reach = "spaces"' -Quiet) }
    if (-not ($reach -match 'augmented brain est. listo')) { $reach -split "`n" | ForEach-Object { "    | $_" } }
  } finally {
    $env:Path = $savedPath
    Remove-Item Env:\AB_CLAUDE_STABLE_URL, Env:\AB_CONFIG_DIR, Env:\AB_REACH -ErrorAction SilentlyContinue
  }

  Write-Host "4. uninstall, and install again"
  & $ab uninstall --yes 2>&1 | ForEach-Object { "    | $_" }
  Start-Sleep -Seconds 5   # the .exe is deleted by a helper once the program has ended
  Check "the program is gone" { -not (Test-Path $ab) }
  Check "the plugin is gone" { -not ((claude plugin list 2>&1 | Out-String) -match 'brain@augmented-brain') }
  Check "the notes stay" { Test-Path "$env:USERPROFILE\augmented-brain\trabajo\notas\MEMORY.md" }
  Check "the configuration stays" { Test-Path $cfg }
  $back = & powershell -NoProfile -ExecutionPolicy Bypass -File (Join-Path $Root 'install.ps1') 2>&1 | Out-String
  $back -split "`n" | ForEach-Object { "    | $_" }
  Check "installing again brings the program back" { Test-Path $ab }
  Check "and the plugin" { (claude plugin list 2>&1 | Out-String) -match 'brain@augmented-brain' }

  if ($env:AB_CHECK_DESKTOP -eq '1') {
    Check "desktop app installed" { Get-StartApps | Where-Object { $_.Name -eq 'Claude' } }
  }

  # The update people make: from the release published last, downloaded from GitHub, to
  # this checkout's. AB_CHECK_NO_NETWORK=1 skips it.
  if ($env:AB_CHECK_NO_NETWORK -ne '1') {
    Write-Host "5. update from the release published last"
    $notes = { (Get-ChildItem -Recurse -Filter *.md "$env:USERPROFILE\augmented-brain" -ErrorAction SilentlyContinue | Measure-Object).Count }
    $last = ''
    try {
      $r = Invoke-WebRequest -Uri 'https://github.com/icalvete/augmented-brain/releases/latest' -MaximumRedirection 0 -UseBasicParsing -ErrorAction SilentlyContinue
      $last = ([string]$r.Headers.Location) -replace '.*/tag/v', ''
    } catch {
      $loc = $_.Exception.Response.Headers.Location
      if ($loc) { $last = ([string]$loc) -replace '.*/tag/v', '' }
    }
    if (-not $last) {
      Bad "cannot tell the release published last"
    } else {
      & $ab uninstall --yes 2>&1 | Out-Null
      Start-Sleep -Seconds 5
      $savedUrl = $env:AB_RELEASE_URL
      Remove-Item Env:\AB_RELEASE_URL
      $env:AB_VERSION = $last
      try {
        $oldlog = & powershell -NoProfile -ExecutionPolicy Bypass -File (Join-Path $Root 'install.ps1') 2>&1 | Out-String
      } finally {
        $env:AB_RELEASE_URL = $savedUrl
        Remove-Item Env:\AB_VERSION -ErrorAction SilentlyContinue
      }
      if ($oldlog -match 'augmented brain: ') { $oldlog -split "`n" | ForEach-Object { "    | $_" } }
      Check "release $last installed" { ((& $ab version) | Out-String).Trim() -eq $last }
      $before = & $notes
      $upd = & powershell -NoProfile -ExecutionPolicy Bypass -File (Join-Path $Root 'install.ps1') 2>&1 | Out-String
      if ($upd -match 'augmented brain: ') { $upd -split "`n" | ForEach-Object { "    | $_" } }
      Check "updated to this checkout" { ((& $ab version) | Out-String).Trim() -eq $version }
      Check "the plugin moved to the program's folder" { LocalPlugin }
      Check "every note stays" { (& $notes) -eq $before }
      Push-Location "$env:USERPROFILE\augmented-brain\trabajo"
      try {
        & $ab check | Out-Null; $checkCode = $LASTEXITCODE
        & $ab doctor | Out-Null; $doctorCode = $LASTEXITCODE
      } finally { Pop-Location }
      Check "the notes still check" { $checkCode -eq 0 }
      Check "doctor is happy after the update" { $doctorCode -eq 0 }
    }
  }
} finally {
  Remove-Item -Recurse -Force $Tmp -ErrorAction SilentlyContinue
}

Write-Host ''
if ($script:fails -gt 0) { Write-Host "$($script:fails) FAIL"; exit 1 }
Write-Host 'all OK'
