$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.IO.Compression
Add-Type -AssemblyName System.IO.Compression.FileSystem

function New-TestWav([int]$SampleValue) {
  $bytes = New-Object byte[] 48
  [Array]::Copy([Text.Encoding]::ASCII.GetBytes('RIFF'), 0, $bytes, 0, 4)
  [BitConverter]::GetBytes([uint32]40).CopyTo($bytes, 4)
  [Array]::Copy([Text.Encoding]::ASCII.GetBytes('WAVE'), 0, $bytes, 8, 4)
  [Array]::Copy([Text.Encoding]::ASCII.GetBytes('fmt '), 0, $bytes, 12, 4)
  [BitConverter]::GetBytes([uint32]16).CopyTo($bytes, 16)
  [BitConverter]::GetBytes([uint16]1).CopyTo($bytes, 20)
  [BitConverter]::GetBytes([uint16]1).CopyTo($bytes, 22)
  [BitConverter]::GetBytes([uint32]22050).CopyTo($bytes, 24)
  [BitConverter]::GetBytes([uint32]44100).CopyTo($bytes, 28)
  [BitConverter]::GetBytes([uint16]2).CopyTo($bytes, 32)
  [BitConverter]::GetBytes([uint16]16).CopyTo($bytes, 34)
  [Array]::Copy([Text.Encoding]::ASCII.GetBytes('data'), 0, $bytes, 36, 4)
  [BitConverter]::GetBytes([uint32]4).CopyTo($bytes, 40)
  [BitConverter]::GetBytes([int16]$SampleValue).CopyTo($bytes, 44)
  [BitConverter]::GetBytes([int16](-$SampleValue)).CopyTo($bytes, 46)
  return ,$bytes
}

function Get-SHA256Hex([byte[]]$Bytes) {
  $sha = [Security.Cryptography.SHA256]::Create()
  try { return ([BitConverter]::ToString($sha.ComputeHash($Bytes))).Replace('-', '').ToLowerInvariant() }
  finally { $sha.Dispose() }
}

$tempRoot = Join-Path ([IO.Path]::GetTempPath()) ('fartclock-sound-import-' + [guid]::NewGuid().ToString('N'))
$repo = Join-Path $tempRoot 'repo'
$zipPath = Join-Path $tempRoot 'sound-handoff.zip'
$importer = Join-Path $PSScriptRoot 'import-sound-library.ps1'
New-Item -ItemType Directory -Path $repo -Force | Out-Null

try {
  $names = @(
    'assets/default.wav',
    'internal/builtins/default.wav',
    'assets/sound-library/Fart 1.wav',
    'assets/sound-library/Fart 2.wav',
    'assets/sound-library/Fart 3.wav',
    'assets/sound-library/Fart 4.wav'
  )
  $payload = @{}
  $payload['assets/default.wav'] = New-TestWav 1200
  $payload['internal/builtins/default.wav'] = $payload['assets/default.wav']
  $payload['assets/sound-library/Fart 1.wav'] = $payload['assets/default.wav']
  $payload['assets/sound-library/Fart 2.wav'] = New-TestWav 2400
  $payload['assets/sound-library/Fart 3.wav'] = New-TestWav 3600
  $payload['assets/sound-library/Fart 4.wav'] = New-TestWav 4800

  $manifest = New-Object System.Collections.Generic.List[string]
  foreach ($name in $names) { $manifest.Add((Get-SHA256Hex $payload[$name]) + '  ' + $name) }

  $zip = [System.IO.Compression.ZipFile]::Open($zipPath, [System.IO.Compression.ZipArchiveMode]::Create)
  try {
    $prefix = 'fartclock-audio-asset-handoff/'
    foreach ($name in $names) {
      $entry = $zip.CreateEntry($prefix + $name)
      $stream = $entry.Open()
      try { $data = $payload[$name]; $stream.Write($data, 0, $data.Length) }
      finally { $stream.Dispose() }
    }
    $entry = $zip.CreateEntry($prefix + 'SHA256SUMS.txt')
    $stream = $entry.Open()
    try {
      $data = [Text.Encoding]::UTF8.GetBytes(($manifest -join [Environment]::NewLine) + [Environment]::NewLine)
      $stream.Write($data, 0, $data.Length)
    }
    finally { $stream.Dispose() }
  }
  finally { $zip.Dispose() }

  & $importer -ArchivePath $zipPath -RepositoryRoot $repo
  foreach ($name in $names) {
    $target = Join-Path $repo ($name -replace '/', [IO.Path]::DirectorySeparatorChar)
    if (-not (Test-Path -LiteralPath $target -PathType Leaf)) { throw "Importer did not create '$name'." }
    if ((Get-SHA256Hex ([IO.File]::ReadAllBytes($target))) -ne (Get-SHA256Hex $payload[$name])) {
      throw "Imported file '$name' does not match the source bytes."
    }
  }

  # A repeat import is idempotent when the files already match.
  & $importer -ArchivePath $zipPath -RepositoryRoot $repo

  # A valid-looking but modified WAV must fail the checksum manifest
  # before any destination path is created or overwritten.
  $tamperedZip = Join-Path $tempRoot 'tampered-handoff.zip'
  $tamperedRepo = Join-Path $tempRoot 'tampered-repo'
  Copy-Item -LiteralPath $zipPath -Destination $tamperedZip
  $tamperedArchive = [System.IO.Compression.ZipFile]::Open($tamperedZip, [System.IO.Compression.ZipArchiveMode]::Update)
  try {
    $tamperedEntryName = 'fartclock-audio-asset-handoff/assets/sound-library/Fart 2.wav'
    $tamperedEntry = $tamperedArchive.GetEntry($tamperedEntryName)
    if ($null -eq $tamperedEntry) { throw 'Could not locate the synthetic Fart 2 entry to tamper with.' }
    $tamperedEntry.Delete()
    $tamperedEntry = $tamperedArchive.CreateEntry($tamperedEntryName)
    $tamperedStream = $tamperedEntry.Open()
    try {
      $tamperedBytes = New-TestWav 2401
      $tamperedStream.Write($tamperedBytes, 0, $tamperedBytes.Length)
    }
    finally { $tamperedStream.Dispose() }
  }
  finally { $tamperedArchive.Dispose() }

  $tamperRejected = $false
  try { & $importer -ArchivePath $tamperedZip -RepositoryRoot $tamperedRepo | Out-Null }
  catch { $tamperRejected = $true }
  if (-not $tamperRejected) { throw 'Importer accepted a modified WAV whose checksum no longer matches the manifest.' }
  if (Test-Path -LiteralPath $tamperedRepo) {
    throw 'Importer wrote destination files before validating every archive checksum.'
  }

  # A differing pre-existing file is protected unless -Force is explicit.
  $custom = [Text.Encoding]::UTF8.GetBytes('custom working-tree content')
  $customPath = Join-Path $repo 'assets/sound-library/Fart 2.wav'
  [IO.File]::WriteAllBytes($customPath, $custom)
  $blocked = $false
  try { & $importer -ArchivePath $zipPath -RepositoryRoot $repo | Out-Null }
  catch { $blocked = $true }
  if (-not $blocked) { throw 'Importer overwrote a differing existing asset without -Force.' }
  if ([Convert]::ToBase64String([IO.File]::ReadAllBytes($customPath)) -ne [Convert]::ToBase64String($custom)) {
    throw 'Importer changed the protected working-tree file.'
  }

  & $importer -ArchivePath $zipPath -RepositoryRoot $repo -Force
  if ((Get-SHA256Hex ([IO.File]::ReadAllBytes($customPath))) -ne (Get-SHA256Hex $payload['assets/sound-library/Fart 2.wav'])) {
    throw 'Explicit -Force did not restore the archive asset.'
  }

  Write-Host 'Sound handoff importer tests passed: valid PCM assets, tampered-archive rejection before writes, default parity, idempotence and overwrite protection.' -ForegroundColor Green
}
finally {
  if (Test-Path -LiteralPath $tempRoot) { Remove-Item -LiteralPath $tempRoot -Recurse -Force }
}
