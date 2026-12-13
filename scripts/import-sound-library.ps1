[CmdletBinding()]
param(
  [Parameter(Mandatory = $true)]
  [string]$ArchivePath,
  [string]$RepositoryRoot = (Split-Path -Parent $PSScriptRoot),
  [switch]$Force
)

$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.IO.Compression
Add-Type -AssemblyName System.IO.Compression.FileSystem

$archivePathResolved = (Resolve-Path -LiteralPath $ArchivePath).Path
$repositoryRootResolved = [System.IO.Path]::GetFullPath($RepositoryRoot)
$archivePrefix = 'fartclock-audio-asset-handoff/'
$requiredFiles = @(
  'assets/default.wav',
  'internal/builtins/default.wav',
  'assets/sound-library/Fart 1.wav',
  'assets/sound-library/Fart 2.wav',
  'assets/sound-library/Fart 3.wav',
  'assets/sound-library/Fart 4.wav'
)

function Get-SHA256Hex([byte[]]$Bytes) {
  $sha = [System.Security.Cryptography.SHA256]::Create()
  try { return ([BitConverter]::ToString($sha.ComputeHash($Bytes))).Replace('-', '').ToLowerInvariant() }
  finally { $sha.Dispose() }
}

function Read-ZipEntryBytes([System.IO.Compression.ZipArchiveEntry]$Entry) {
  if ($Entry.Length -le 0 -or $Entry.Length -gt (10MB)) {
    throw "Archive entry '$($Entry.FullName)' is empty or exceeds the 10 MB WAV limit."
  }
  $stream = $Entry.Open()
  $memory = New-Object System.IO.MemoryStream
  try {
    $buffer = New-Object byte[] 8192
    while (($read = $stream.Read($buffer, 0, $buffer.Length)) -gt 0) {
      if ($memory.Length + $read -gt (10MB)) { throw "Archive entry '$($Entry.FullName)' expands beyond the 10 MB WAV limit." }
      $memory.Write($buffer, 0, $read)
    }
    $bytes = $memory.ToArray()
    if ($bytes.Length -ne $Entry.Length) { throw "Archive entry '$($Entry.FullName)' has an inconsistent length." }
    return ,$bytes
  }
  finally { $stream.Dispose(); $memory.Dispose() }
}

function Assert-PCM-WAV([byte[]]$Bytes, [string]$Name) {
  if ($Bytes.Length -lt 44 -or
      [Text.Encoding]::ASCII.GetString($Bytes, 0, 4) -ne 'RIFF' -or
      [Text.Encoding]::ASCII.GetString($Bytes, 8, 4) -ne 'WAVE') { throw "'$Name' is not a RIFF/WAVE file." }
  if ([long][BitConverter]::ToUInt32($Bytes, 4) + 8 -ne $Bytes.Length) { throw "'$Name' has an invalid RIFF size." }

  $formatSeen = $false; $dataSeen = $false
  [uint16]$format = 0; [uint16]$channels = 0; [uint16]$bits = 0; [uint16]$blockAlign = 0
  [uint32]$sampleRate = 0; [uint32]$byteRate = 0; [long]$dataBytes = 0; [long]$position = 12

  while ($position + 8 -le $Bytes.Length) {
    $chunkName = [Text.Encoding]::ASCII.GetString($Bytes, [int]$position, 4)
    $chunkSize = [long][BitConverter]::ToUInt32($Bytes, [int]($position + 4))
    $chunkStart = $position + 8
    $chunkEnd = $chunkStart + $chunkSize
    if ($chunkEnd -gt $Bytes.Length) { throw "'$Name' contains a truncated WAV chunk." }

    if ($chunkName -eq 'fmt ') {
      if ($formatSeen -or $chunkSize -lt 16) { throw "'$Name' has a missing, duplicate or undersized WAV format chunk." }
      $format = [BitConverter]::ToUInt16($Bytes, [int]$chunkStart)
      $channels = [BitConverter]::ToUInt16($Bytes, [int]($chunkStart + 2))
      $sampleRate = [BitConverter]::ToUInt32($Bytes, [int]($chunkStart + 4))
      $byteRate = [BitConverter]::ToUInt32($Bytes, [int]($chunkStart + 8))
      $blockAlign = [BitConverter]::ToUInt16($Bytes, [int]($chunkStart + 12))
      $bits = [BitConverter]::ToUInt16($Bytes, [int]($chunkStart + 14))
      $formatSeen = $true
    }
    elseif ($chunkName -eq 'data') {
      if ($dataSeen) { throw "'$Name' contains multiple WAV data chunks." }
      $dataBytes = $chunkSize
      $dataSeen = $chunkSize -gt 0
    }
    $position = $chunkEnd + ($chunkSize % 2)
    if ($position -gt $Bytes.Length) { throw "'$Name' has incomplete WAV chunk padding." }
  }

  if ($position -ne $Bytes.Length -or -not $formatSeen -or -not $dataSeen -or $format -ne 1) {
    throw "'$Name' must contain one valid uncompressed PCM format chunk and non-empty audio data."
  }
  if ($channels -lt 1 -or $channels -gt 2 -or $sampleRate -lt 8000 -or $sampleRate -gt 96000 -or
      @([uint16]8, [uint16]16, [uint16]24, [uint16]32) -notcontains $bits) {
    throw "'$Name' must be mono/stereo PCM at 8–96 kHz and 8/16/24/32-bit."
  }
  $expectedAlign = [int]$channels * ([int]$bits / 8)
  if (($bits % 8) -ne 0 -or $blockAlign -ne $expectedAlign -or
      $byteRate -ne ($sampleRate * $expectedAlign) -or ($dataBytes % $blockAlign) -ne 0) {
    throw "'$Name' has inconsistent PCM sample alignment or byte rate."
  }
}

$zip = [System.IO.Compression.ZipFile]::OpenRead($archivePathResolved)
try {
  $entries = @{}
  foreach ($entry in $zip.Entries) {
    if ([string]::IsNullOrEmpty($entry.Name)) { continue }
    $name = $entry.FullName.Replace([char]92, '/')
    if ($name.StartsWith('/') -or $name -match '(^|/)\.\.(/|$)' -or $name.Contains(':')) {
      throw "Archive contains an unsafe path: '$($entry.FullName)'."
    }
    if (-not $name.StartsWith($archivePrefix, [StringComparison]::Ordinal)) { continue }
    if ($entries.ContainsKey($name)) { throw "Archive contains a duplicate entry: '$name'." }
    $entries[$name] = $entry
  }

  $manifestName = $archivePrefix + 'SHA256SUMS.txt'
  if (-not $entries.ContainsKey($manifestName)) { throw 'Archive does not contain its SHA256SUMS.txt manifest.' }
  $manifestBytes = Read-ZipEntryBytes $entries[$manifestName]
  $manifestText = [Text.Encoding]::UTF8.GetString($manifestBytes)
  $manifest = @{}
  foreach ($line in ($manifestText -split '\r?\n')) {
    if ([string]::IsNullOrWhiteSpace($line)) { continue }
    if ($line -notmatch '^([0-9a-fA-F]{64})\s{2}(.+)$') { throw "Invalid checksum manifest line: '$line'." }
    $relativePath = $Matches[2].Replace([char]92, '/')
    if ($manifest.ContainsKey($relativePath)) { throw "Duplicate checksum entry '$relativePath'." }
    $manifest[$relativePath] = $Matches[1].ToLowerInvariant()
  }

  $payloads = @{}
  foreach ($relativePath in $requiredFiles) {
    $entryName = $archivePrefix + $relativePath
    if (-not $entries.ContainsKey($entryName)) { throw "Archive is missing '$relativePath'." }
    if (-not $manifest.ContainsKey($relativePath)) { throw "Checksum manifest is missing '$relativePath'." }
    $bytes = Read-ZipEntryBytes $entries[$entryName]
    Assert-PCM-WAV $bytes $relativePath
    $hash = Get-SHA256Hex $bytes
    if ($hash -ne $manifest[$relativePath]) { throw "SHA-256 mismatch for '$relativePath'." }
    $payloads[$relativePath] = [pscustomobject]@{ Bytes = $bytes; Hash = $hash }
  }

  if ($payloads['assets/default.wav'].Hash -ne $payloads['internal/builtins/default.wav'].Hash -or
      $payloads['assets/default.wav'].Hash -ne $payloads['assets/sound-library/Fart 1.wav'].Hash) {
    throw 'The two default WAV copies must be identical to the proposed Fart 1 sound.'
  }

  $writes = @(
    @{ Source = 'assets/default.wav'; Target = 'assets/default.wav' },
    @{ Source = 'internal/builtins/default.wav'; Target = 'internal/builtins/default.wav' },
    @{ Source = 'assets/sound-library/Fart 1.wav'; Target = 'assets/sound-library/Fart 1.wav' },
    @{ Source = 'assets/sound-library/Fart 2.wav'; Target = 'assets/sound-library/Fart 2.wav' },
    @{ Source = 'assets/sound-library/Fart 3.wav'; Target = 'assets/sound-library/Fart 3.wav' },
    @{ Source = 'assets/sound-library/Fart 4.wav'; Target = 'assets/sound-library/Fart 4.wav' }
  )

  foreach ($write in $writes) {
    $target = Join-Path $repositoryRootResolved $write.Target
    if (Test-Path -LiteralPath $target -PathType Leaf) {
      $existingHash = (Get-FileHash -LiteralPath $target -Algorithm SHA256).Hash.ToLowerInvariant()
      if ($existingHash -ne $payloads[$write.Source].Hash -and -not $Force) {
        throw "Destination '$($write.Target)' has different content. Review it and rerun with -Force to replace repository assets."
      }
    }
  }

  foreach ($write in $writes) {
    $target = Join-Path $repositoryRootResolved $write.Target
    $directory = Split-Path -Parent $target
    if (-not (Test-Path -LiteralPath $directory -PathType Container)) { New-Item -ItemType Directory -Path $directory -Force | Out-Null }
    if (Test-Path -LiteralPath $target -PathType Leaf) {
      $existingHash = (Get-FileHash -LiteralPath $target -Algorithm SHA256).Hash.ToLowerInvariant()
      if ($existingHash -eq $payloads[$write.Source].Hash) { continue }
    }

    $temporary = Join-Path $directory ('.sound-import-' + [guid]::NewGuid().ToString('N') + '.tmp')
    try {
      $stream = [System.IO.File]::Open($temporary, [System.IO.FileMode]::CreateNew, [System.IO.FileAccess]::Write, [System.IO.FileShare]::None)
      try {
        $bytes = $payloads[$write.Source].Bytes
        $stream.Write($bytes, 0, $bytes.Length)
        $stream.Flush($true)
      }
      finally { $stream.Dispose() }
      if (Test-Path -LiteralPath $target -PathType Leaf) {
        # File.Replace on Windows requires an explicit backup path; keep it in
        # the same directory so replacement stays on the same volume.
        $backup = Join-Path $directory ('.sound-import-backup-' + [guid]::NewGuid().ToString('N') + '.tmp')
        [System.IO.File]::Replace($temporary, $target, $backup)
        if (Test-Path -LiteralPath $backup) { Remove-Item -LiteralPath $backup -Force }
      }
      else {
        [System.IO.File]::Move($temporary, $target)
      }
    }
    finally {
      if (Test-Path -LiteralPath $temporary) { Remove-Item -LiteralPath $temporary -Force }
      if ($backup -and (Test-Path -LiteralPath $backup)) { Remove-Item -LiteralPath $backup -Force }
    }
  }

  Write-Host 'Imported four normalized FartClock sounds and synchronized the proposed Fart 1 default.' -ForegroundColor Green
  Write-Host 'Next: run scripts/check-assets.ps1 and scripts/check-assets.ps1 -RequireSoundLibrary, then run the full Windows package workflow and listen to the installed creator sounds.'
}
finally { $zip.Dispose() }
