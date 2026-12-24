# ShamsaInk's installer for Windows (PowerShell 5.1, built into Windows 10 and 11, or PowerShell 7), run with the
# device plugged in over USB: a Kobo ("Connect" tapped on it) or a jailbroken Kindle. It does what install.sh does on
# a Mac or Linux (docs/devices/install.md):
#
#     irm https://raw.githubusercontent.com/farsiepub/shamsaink/main/install.ps1 | iex
#     & ([scriptblock]::Create((irm https://raw.githubusercontent.com/farsiepub/shamsaink/main/install.ps1))) v0.0.1
#     & ([scriptblock]::Create((irm https://raw.githubusercontent.com/farsiepub/shamsaink/main/install.ps1))) uninstall
#
# or from a clone: powershell -ExecutionPolicy Bypass -File install.ps1 [version | uninstall]
#
# The device's drive is found by its volume label (KOBOeReader, Kindle), whatever its letter. $env:KOBO or $env:KINDLE
# set to a drive (E:\) if it is labelled otherwise; $env:PKG to install a package file already here (its .sha256
# beside it); $env:YES = 1 to uninstall without the typed yes. Unpacking uses tar.exe, part of Windows since Windows 10
# 1803. Plain ASCII on purpose: PowerShell 5.1 reads a file without a byte-order mark in the computer's own code page.
param([string]$ShamsaInkArg)

# Everything in a script block of its own, so that run through iex it leaves nothing behind in the PowerShell window
# (no variables, functions or preferences), and a failure ends the script, not the window.
try {
& {
param([string]$Arg)
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue' # PowerShell 5.1's progress bar slows a download many times over
$REPO = 'farsiepub/shamsaink'
$onWindows = ($PSVersionTable.PSEdition -ne 'Core') -or $IsWindows
if ($PSVersionTable.PSEdition -ne 'Core') {
  # PowerShell 5.1 may still offer only TLS 1.0, which GitHub refuses
  [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
}

function Say([string]$text) { Write-Host $text }
function Die([string]$text) { throw "ShamsaInk: $text" }
function P([string]$dir, [string]$rel) { [IO.Path]::Combine($dir, $rel.Replace('/', [IO.Path]::DirectorySeparatorChar)) }

# The device's drive: a Kobo's (labelled KOBOeReader, with .kobo) or a Kindle's (labelled Kindle, with documents and
# system). A drive just plugged in may not be ready yet: looked for again every second for up to 15 s while a drive
# with one of those labels is there.
function LabelledDrives([string]$label) {
  foreach ($d in [IO.DriveInfo]::GetDrives()) {
    $l = $null
    try { if ($d.IsReady) { $l = $d.VolumeLabel } } catch { }
    if ($l -eq $label) { $d.RootDirectory.FullName }
  }
}
function FindDrives {
  $found = @{ kobo = $null; kindle = $null }
  foreach ($d in LabelledDrives 'KOBOeReader') { if (Test-Path -LiteralPath (P $d '.kobo')) { $found.kobo = $d; break } }
  foreach ($d in LabelledDrives 'Kindle') {
    if ((Test-Path -LiteralPath (P $d 'documents')) -and (Test-Path -LiteralPath (P $d 'system'))) { $found.kindle = $d; break }
  }
  $found
}
$KOBO = $env:KOBO; $KINDLE = $env:KINDLE
# E: alone is the current folder on E:, not its root
if ($KOBO -match '^[A-Za-z]:$') { $KOBO += '\' }
if ($KINDLE -match '^[A-Za-z]:$') { $KINDLE += '\' }
if (-not $KOBO -and -not $KINDLE) {
  $i = 0
  while ($true) {
    $found = FindDrives
    $KOBO = $found.kobo; $KINDLE = $found.kindle
    if ($KOBO -or $KINDLE -or $i -ge 15 -or (@(LabelledDrives 'KOBOeReader') + @(LabelledDrives 'Kindle')).Count -eq 0) { break }
    if ($i -eq 0) { Say "The device's drive is not ready yet: waiting for it..." }
    Start-Sleep -Seconds 1
    $i++
  }
}
if ($KOBO -and $KINDLE) { Die 'a Kobo and a Kindle are both plugged in: unplug one, or set $env:KOBO or $env:KINDLE to its drive.' }
$FWMAJOR = 0; $FW = ''
if ($KOBO) {
  $BRAND = 'kobo'; $NAME = 'Kobo'; $DRIVE = $KOBO
  if (-not (Test-Path -LiteralPath (P $KOBO '.kobo'))) { Die "$KOBO is not a Kobo's drive (no .kobo folder)." }
  # its firmware, 4.x or 5.x/6.x: which releases it takes (checked once the package is here)
  try { $FW = ((Get-Content -LiteralPath (P $KOBO '.kobo/version') -TotalCount 1) -split ',')[2] } catch { $FW = '' }
  if ("$FW" -match '^(\d+)') { $FWMAJOR = [int]$Matches[1] }
  foreach ($f in 'KoboRoot.tgz', 'Kobo.tgz') {
    if ($Arg -ne 'uninstall' -and (Test-Path -LiteralPath (P $KOBO ".kobo/$f"))) {
      Die "the Kobo already has an update waiting (.kobo\$f). Eject it to let it install, then run this again."
    }
  }
} elseif ($KINDLE) {
  $BRAND = 'kindle'; $NAME = 'Kindle'; $DRIVE = $KINDLE
  if (-not (Test-Path -LiteralPath (P $KINDLE 'documents'))) { Die "$KINDLE is not a Kindle's drive (no documents folder)." }
  # the jailbreak's tools (the Kindle Modding Community's): their shell integration runs ShamsaInk.sh from the library
  if ($Arg -ne 'uninstall' -and -not (Test-Path -LiteralPath (P $KINDLE 'kmc'))) {
    Die "this Kindle is not jailbroken (no kmc folder), and ShamsaInk is started by the jailbreak's tools. Jailbreak it first: https://kindlemodding.org/"
  }
} else {
  Die 'no Kobo or Kindle found. Plug it in (on a Kobo, tap Connect), wait for its drive to show in File Explorer, and run this again (or set $env:KOBO or $env:KINDLE to its drive, such as E:\). A Kindle that shows in File Explorer without a drive letter is connected as a media device, which this installer cannot write to.'
}

# Ejected through File Explorer's own Eject; true once the drive is gone (within 10 s)
function Eject {
  if (-not $onWindows) { return $false }
  # what Windows still holds for the drive written first (Windows 8 and later; it may need an administrator)
  try { Write-VolumeCache -DriveLetter $DRIVE.Substring(0, 1) -ErrorAction Stop } catch { }
  try {
    $shell = New-Object -ComObject Shell.Application
    $item = $shell.Namespace(17).ParseName($DRIVE.Substring(0, 2)) # 17: This PC; "E:"
    if (-not $item) { return $false }
    $item.InvokeVerb('Eject')
    for ($i = 0; $i -lt 20; $i++) {
      Start-Sleep -Milliseconds 500
      if (-not (Test-Path -LiteralPath $DRIVE)) { return $true }
    }
  } catch { }
  return $false
}

# Uninstall: what the package put there, and what the reader made beside it
if ($Arg -eq 'uninstall') {
  if ($BRAND -eq 'kobo') {
    $paths = @((P $KOBO '.adds/shamsaink'), (P $KOBO '.adds/nm/shamsaink'))
  } else {
    $paths = @((P $KINDLE 'shamsaink'), (P $KINDLE 'documents/ShamsaInk.sh'), (P $KINDLE 'documents/ShamsaInk.sh.sdr'))
  }
  $found = @($paths | Where-Object { Test-Path -LiteralPath $_ })
  if ($found.Count -eq 0) { Die "ShamsaInk is not on the $NAME at ${DRIVE}: nothing to remove." }
  Say "ShamsaInk on the $NAME at ${DRIVE}: removing"
  foreach ($f in $found) { Say "  $f" }
  Say 'with the books, settings and highlights in it.'
  if ($env:YES -ne '1') {
    try { $answer = Read-Host 'Remove? Type yes' } catch { Die 'no terminal to ask: run again with $env:YES = 1 to remove it.' }
    if ($answer -ne 'yes') { Die 'nothing removed.' }
  }
  foreach ($f in $found) { Remove-Item -LiteralPath $f -Recurse -Force }
  if (Eject) { Say "Done: removed, and the $NAME is ejected; unplug it." } else { Say "Done: removed. Eject the $NAME (in File Explorer: right-click its drive, Eject), then unplug it." }
  # firmware 5.x/6.x: the launcher is in Kobo's own software, out of reach over USB; it removes itself at the next start
  # of Kobo's interface, its folder gone (reader/kobo/launcher)
  if ($BRAND -eq 'kobo' -and $FWMAJOR -ge 5) { Say "ShamsaInk's row in More goes the next time the Kobo restarts." }
  return
}

# tar.exe from Windows itself, by its full path: another tar on the PATH (Git's) reads C:\ as a remote host
$tar = 'tar'
if ($onWindows) {
  $tar = P $env:SystemRoot 'System32/tar.exe'
  if (-not (Test-Path -LiteralPath $tar)) { Die 'this Windows has no tar.exe (it came with Windows 10 1803): update Windows, or install by hand (docs/devices/install.md, "By hand").' }
}

# The release
$tmp = P ([IO.Path]::GetTempPath()) ('shamsaink-' + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $tmp | Out-Null
try {
  $got = 'downloaded and checked'
  if ($env:PKG) {
    $PKGPATH = $env:PKG
    if (-not ((Test-Path -LiteralPath $PKGPATH) -and (Test-Path -LiteralPath "$PKGPATH.sha256"))) { Die "$PKGPATH or $PKGPATH.sha256 is not there." }
    $PKG = Split-Path -Leaf $PKGPATH
    if (-not $PKG.EndsWith("-$BRAND.tgz")) { Die "$PKGPATH is not a package for the $NAME." }
    Copy-Item -LiteralPath $PKGPATH, "$PKGPATH.sha256" -Destination $tmp
    $got = 'checked'
    $V = $PKG.Substring('shamsaink-'.Length)
    $V = $V.Substring(0, $V.Length - "-$BRAND.tgz".Length)
  } else {
    $V = $Arg
    if (-not $V) {
      # the newest release, pre-releases included
      try { $V = @(Invoke-RestMethod -UseBasicParsing "https://api.github.com/repos/$REPO/releases?per_page=1")[0].tag_name } catch { $V = $null }
      if (-not $V) { Die 'could not find the newest release on GitHub (no network?).' }
    }
    if (-not $V.StartsWith('v')) { $V = "v$V" }
    $PKG = "shamsaink-$V-$BRAND.tgz"
  }
  Say "ShamsaInk $V for the $NAME at $DRIVE"
  if (-not (Test-Path -LiteralPath (P $tmp $PKG))) {
    foreach ($f in $PKG, "$PKG.sha256") {
      try { Invoke-WebRequest -UseBasicParsing -Uri "https://github.com/$REPO/releases/download/$V/$f" -OutFile (P $tmp $f) }
      catch { Die "$V could not be downloaded (has it a package for the ${NAME}?)." }
    }
  }
  $want = ((Get-Content -LiteralPath (P $tmp "$PKG.sha256") -TotalCount 1) -split '\s+')[0]
  $sum = (Get-FileHash -Algorithm SHA256 -LiteralPath (P $tmp $PKG)).Hash
  if ($sum -ne $want) { Die 'the download does not match its checksum: nothing was copied. Try again.' }
  Say "  $got ($((Get-Item -LiteralPath (P $tmp $PKG)).Length) bytes)"

  $x = P $tmp 'x'
  New-Item -ItemType Directory -Path $x | Out-Null
  & $tar -xzf (P $tmp $PKG) -C $x
  if ($LASTEXITCODE -ne 0) { Die "$PKG could not be unpacked: nothing was copied." }

  # A folder copied into another, file by file: what is there and not in the package (settings, places, highlights,
  # cache, books, sleep screens) is left as it is
  function CopyTree([string]$from, [string]$to) {
    $from = (Get-Item -LiteralPath $from -Force).FullName.TrimEnd('\', '/')
    [IO.Directory]::CreateDirectory($to) | Out-Null
    foreach ($item in Get-ChildItem -LiteralPath $from -Recurse -Force) {
      $dest = P $to $item.FullName.Substring($from.Length).TrimStart('\', '/')
      if ($item.PSIsContainer) { [IO.Directory]::CreateDirectory($dest) | Out-Null }
      else {
        [IO.Directory]::CreateDirectory([IO.Path]::GetDirectoryName($dest)) | Out-Null
        [IO.File]::Copy($item.FullName, $dest, $true)
      }
    }
  }
  # the fonts and licences are the package's: the old ones go first, so one a release drops does not stay behind
  function RemoveOld([string]$dir) {
    foreach ($d in 'fonts', 'licenses') {
      $p = P $dir $d
      if (Test-Path -LiteralPath $p) { Remove-Item -LiteralPath $p -Recurse -Force }
    }
  }

  # Kobo's library kept out of ShamsaInk's folder (firmware 6 dropped this line, and Kobo then listed ShamsaInk's books
  # in its own library too: 2026-11-11): the line the KOReader community gives, skipping every hidden folder but .kobo
  # and .adobe, added under [FeatureSettings] when Kobo's settings have no ExcludeSyncFolders. Kobo applies it when this
  # USB connection ends. An ExcludeSyncFolders of the owner's own is left as it is. The file keeps its line endings and
  # its UTF-8, with no byte-order mark added.
  function ExcludeSync {
    $conf = P $KOBO '.kobo/Kobo/Kobo eReader.conf'
    $line = 'ExcludeSyncFolders=(\\.(?!kobo|adobe).+|([^.][^/]*/)+\\..+)'
    if (-not (Test-Path -LiteralPath $conf)) { return }
    $text = [IO.File]::ReadAllText($conf)
    $nl = "`n"; if ($text.Contains("`r`n")) { $nl = "`r`n" }
    $lines = $text -split "`r?`n"
    if (@($lines | Where-Object { $_.StartsWith('ExcludeSyncFolders=') }).Count -gt 0) {
      if (-not ($lines -ccontains $line)) { Say "  Kobo's settings have an ExcludeSyncFolders of their own: left as it is (ShamsaInk's books may show in Kobo's library too)" }
      return
    }
    $at = -1
    for ($i = 0; $i -lt $lines.Count; $i++) { if ($lines[$i].StartsWith('[FeatureSettings]')) { $at = $i; break } }
    if ($at -ge 0) {
      $out = @($lines[0..$at]) + $line
      if ($at + 1 -lt $lines.Count) { $out += $lines[($at + 1)..($lines.Count - 1)] }
      $text = $out -join $nl
    } else {
      $text = $text + $nl + '[FeatureSettings]' + $nl + $line + $nl
    }
    [IO.File]::WriteAllText($conf, $text, (New-Object Text.UTF8Encoding $false))
    Say "  Kobo's library told to leave ShamsaInk's folder alone (ExcludeSyncFolders, in Kobo's settings)"
  }

  $LAUNCHER = $false
  if ($BRAND -eq 'kobo') {
    $src = P $x 'mnt/onboard/.adds/shamsaink'
    if (Test-Path -LiteralPath (P $src 'launcher/Kobo.tgz')) {
      $LAUNCHER = $true # 0.2.0-beta and later: firmware 5.x/6.x, its own launcher
      if ($FWMAJOR -lt 5) { Die "this Kobo has firmware $(if ($FW) { $FW } else { 'unknown' }), and ShamsaInk $V needs 5 or newer. For firmware 4.x, 0.1.0-beta is the last release (it needs NickelMenu): run this again with v0.1.0-beta" }
      $dest = P $KOBO '.adds/shamsaink'
      RemoveOld $dest
      CopyTree $src $dest
      # the launcher waits as Kobo.tgz until the Kobo restarts; written beside it first, so it is there whole or not at all
      $k = P $KOBO '.kobo/Kobo.tgz'
      [IO.File]::Copy((P $src 'launcher/Kobo.tgz'), "$k.part", $true)
      Move-Item -LiteralPath "$k.part" -Destination $k -Force
      ExcludeSync
    } else {
      # 0.1.0-beta and before: firmware 4.x, started from NickelMenu; the package waits as KoboRoot.tgz until ejected
      if ($FWMAJOR -ge 5) { Die "ShamsaInk $V is for Kobo firmware 4.x, and this Kobo has ${FW}: run this again without a version for the newest release" }
      if (-not (Test-Path -LiteralPath (P $KOBO '.adds/nm/doc'))) { Die "NickelMenu is not on this Kobo, and ShamsaInk $V is started from its menu. Install NickelMenu first: https://pgaskin.net/NickelMenu/" }
      $k = P $KOBO '.kobo/KoboRoot.tgz'
      [IO.File]::Copy((P $tmp $PKG), "$k.part", $true)
      Move-Item -LiteralPath "$k.part" -Destination $k -Force
    }
  } else {
    # Onto the Kindle: the package's shamsaink\ and documents\ShamsaInk.sh at its drive's root
    RemoveOld (P $KINDLE 'shamsaink')
    CopyTree $x $KINDLE
  }
} finally {
  Remove-Item -LiteralPath $tmp -Recurse -Force -ErrorAction SilentlyContinue
}
Say "  copied to the $NAME"
$ejected = Eject
if ($BRAND -eq 'kobo') {
  if ($ejected) {
    Say 'Done: the Kobo is ejected. It installs ShamsaInk and restarts now (about a minute); unplug it.'
  } else {
    Say 'Done. Eject the Kobo (in File Explorer: right-click its drive, Eject): it installs ShamsaInk and restarts (about a minute); then unplug it.'
  }
  if ($LAUNCHER) {
    Say 'Then: More (bottom right of the home screen) > ShamsaInk. Books go in .adds\shamsaink\books\.'
    Say 'After a Kobo firmware update, run this again: the update removes ShamsaInk''s row from More.'
  } else {
    Say 'Then: NickelMenu (bottom right of the home screen) > ShamsaInk. Books go in .adds\shamsaink\books\.'
  }
} else {
  if ($ejected) {
    Say 'Done: the Kindle is ejected; unplug it.'
  } else {
    Say 'Done. Eject the Kindle (in File Explorer: right-click its drive, Eject), then unplug it.'
  }
  Say 'Then: ShamsaInk is in the Kindle''s library, as a book; open it. Books go in shamsaink\books\.'
}
} $ShamsaInkArg
} catch {
  # a failure: its message alone, in red, and the exit code 1 when run as a file (not through iex: that would close
  # the window)
  Write-Host $_.Exception.Message -ForegroundColor Red
  if ($PSCommandPath) { exit 1 }
}
