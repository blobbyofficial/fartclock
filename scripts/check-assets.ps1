param([switch]$RequireSoundLibrary)

$ErrorActionPreference = 'Stop'
$required = @(
  'assets/icon.ico',
  'docs/favicon.ico',
  'web/assets/favicon.ico',
  'internal/server/web/assets/favicon.ico',
  'assets/icon.svg',
  'docs/assets/icon.svg',
  'assets/default.wav',
  'internal/builtins/default.wav',
  'web/index.html',
  'web/dashboard.css',
  'web/dashboard.js',
  'internal/server/web/index.html',
  'internal/server/web/assets/dashboard.css',
  'internal/server/web/assets/dashboard.js',
  'internal/server/web/assets/icon.svg',
  'internal/controller/ui/index.html',
  'internal/controller/ui/dashboard.css',
  'internal/controller/ui/dashboard.js',
  'internal/controller/ui/assets/controller-config.js',
  'internal/controller/ui/assets/icon.svg'
)
foreach ($path in $required) {
  if (!(Test-Path $path)) { throw "Required asset missing: $path" }
}

$pairs = @(
  @('assets/default.wav', 'internal/builtins/default.wav'),
  @('assets/icon.ico', 'docs/favicon.ico'),
  @('assets/icon.ico', 'web/assets/favicon.ico'),
  @('assets/icon.ico', 'internal/server/web/assets/favicon.ico'),
  @('assets/icon.svg', 'docs/assets/icon.svg'),
  @('assets/icon.svg', 'internal/server/web/assets/icon.svg'),
  @('web/index.html', 'internal/server/web/index.html'),
  @('web/dashboard.css', 'internal/server/web/assets/dashboard.css'),
  @('web/dashboard.js', 'internal/server/web/assets/dashboard.js')
)
foreach ($pair in $pairs) {
  $left = (Get-FileHash $pair[0] -Algorithm SHA256).Hash
  $right = (Get-FileHash $pair[1] -Algorithm SHA256).Hash
  if ($left -ne $right) { throw "Asset copies differ: $($pair[0]) and $($pair[1]). Run scripts/sync-dashboard.ps1 if the dashboard source changed." }
}

# The Villain has its own UI package. It intentionally shares visual assets
# with the host dashboard but must boot through its controller-only API, not
# the Victim's dashboard server or browser pairing flow.
$villainHtml = Get-Content 'internal/controller/ui/index.html' -Raw
$villainJs = Get-Content 'internal/controller/ui/dashboard.js' -Raw
$villainConfig = Get-Content 'internal/controller/ui/assets/controller-config.js' -Raw
if ($villainHtml -notmatch 'id="controllerGate"' -or
    $villainHtml -notmatch 'id="appShell"' -or
    $villainHtml -notmatch '/assets/controller-config\.js') {
  throw 'Villain UI is missing its standalone connection gate or controller bootstrap.'
}
if ($villainJs -notmatch 'FARTCLOCK_ROLE === .controller.' -or
    $villainJs -notmatch '/api/local/scan' -or
    $villainJs -notmatch '/api/local/pair/confirm' -or
    $villainJs -notmatch '/api/local/disconnect' -or
    $villainJs -notmatch '/api/local/pair/cancel') {
  throw 'Villain UI must use its own local controller API for discovery, pairing and disconnect.'
}
if ($villainConfig -notmatch "FARTCLOCK_ROLE = 'controller'") {
  throw 'Villain controller role bootstrap is missing.'
}
if ($RequireSoundLibrary) {
  $soundRoot = 'assets/sound-library'
  if (!(Test-Path -LiteralPath $soundRoot -PathType Container)) {
    throw 'Release candidate is missing assets/sound-library.'
  }

  $expectedSounds = @('Fart 1.wav', 'Fart 2.wav', 'Fart 3.wav', 'Fart 4.wav')
  $actualSounds = @(Get-ChildItem -LiteralPath $soundRoot -Filter '*.wav' -File | ForEach-Object { $_.Name } | Sort-Object)
  $expectedSorted = @($expectedSounds | Sort-Object)
  if ($actualSounds.Count -ne 4 -or ($actualSounds -join '|') -ne ($expectedSorted -join '|')) {
    throw "Release candidate must contain exactly Fart 1.wav through Fart 4.wav. Found: $($actualSounds -join ', ')."
  }

  foreach ($name in $expectedSounds) {
    $path = Join-Path $soundRoot $name
    [byte[]]$bytes = [IO.File]::ReadAllBytes($path)
    if ($bytes.Length -lt 44 -or
        [Text.Encoding]::ASCII.GetString($bytes, 0, 4) -ne 'RIFF' -or
        [Text.Encoding]::ASCII.GetString($bytes, 8, 4) -ne 'WAVE' -or
        ([long][BitConverter]::ToUInt32($bytes, 4) + 8) -ne $bytes.Length) {
      throw "Release sound '$name' is not a size-consistent RIFF/WAVE file."
    }

    $formatSeen = $false
    $dataSeen = $false
    [uint16]$formatTag = 0
    [uint16]$channels = 0
    [uint16]$bits = 0
    [uint16]$blockAlign = 0
    [uint32]$sampleRate = 0
    [uint32]$byteRate = 0
    [long]$dataLength = 0
    [long]$position = 12
    while ($position + 8 -le $bytes.Length) {
      $chunk = [Text.Encoding]::ASCII.GetString($bytes, [int]$position, 4)
      $chunkLength = [long][BitConverter]::ToUInt32($bytes, [int]($position + 4))
      $chunkStart = $position + 8
      $chunkEnd = $chunkStart + $chunkLength
      if ($chunkEnd -gt $bytes.Length) { throw "Release sound '$name' contains a truncated WAV chunk." }
      if ($chunk -eq 'fmt ') {
        if ($formatSeen -or $chunkLength -lt 16) { throw "Release sound '$name' has an invalid WAV fmt chunk." }
        $formatTag = [BitConverter]::ToUInt16($bytes, [int]$chunkStart)
        $channels = [BitConverter]::ToUInt16($bytes, [int]($chunkStart + 2))
        $sampleRate = [BitConverter]::ToUInt32($bytes, [int]($chunkStart + 4))
        $byteRate = [BitConverter]::ToUInt32($bytes, [int]($chunkStart + 8))
        $blockAlign = [BitConverter]::ToUInt16($bytes, [int]($chunkStart + 12))
        $bits = [BitConverter]::ToUInt16($bytes, [int]($chunkStart + 14))
        $formatSeen = $true
      }
      elseif ($chunk -eq 'data') {
        if ($dataSeen) { throw "Release sound '$name' contains multiple data chunks." }
        $dataLength = $chunkLength
        $dataSeen = $chunkLength -gt 0
      }
      $position = $chunkEnd + ($chunkLength % 2)
      if ($position -gt $bytes.Length) { throw "Release sound '$name' has invalid chunk padding." }
    }

    if ($position -ne $bytes.Length -or -not $formatSeen -or -not $dataSeen -or
        $formatTag -ne 1 -or $channels -ne 1 -or $sampleRate -ne 22050 -or
        $bits -ne 16 -or $blockAlign -ne 2 -or $byteRate -ne 44100 -or
        ($dataLength % 2) -ne 0) {
      throw "Release sound '$name' must be valid mono 22.05 kHz PCM-16 WAV."
    }
  }

  $defaultHash = (Get-FileHash 'assets/default.wav' -Algorithm SHA256).Hash
  $embeddedHash = (Get-FileHash 'internal/builtins/default.wav' -Algorithm SHA256).Hash
  $soundOneHash = (Get-FileHash (Join-Path $soundRoot 'Fart 1.wav') -Algorithm SHA256).Hash
  if ($defaultHash -ne $embeddedHash -or $defaultHash -ne $soundOneHash) {
    throw 'Release default WAV, embedded default and Fart 1 must be byte-identical.'
  }

  Write-Host 'Release audio gate passed: four PCM-16 sounds and matching Fart 1 defaults verified.' -ForegroundColor Green
}
Write-Host 'FartClock source, embedded dashboard and audio assets verified.'
