$ErrorActionPreference = 'Stop'

$soundDir = 'assets/sound-library'
$expected = @('Fart 1.wav', 'Fart 2.wav', 'Fart 3.wav', 'Fart 4.wav')
$existing = if (Test-Path -LiteralPath $soundDir -PathType Container) {
  @(Get-ChildItem -LiteralPath $soundDir -Filter '*.wav' -File | ForEach-Object { $_.Name } | Sort-Object)
} else { @() }

if ($existing.Count -eq 4 -and (($existing -join '|') -eq (@($expected | Sort-Object) -join '|'))) {
  Write-Host 'Creator sound library exists; the normal Windows package smoke test will exercise the real WAV files.'
  exit 0
}
if ($existing.Count -ne 0) {
  throw "Sound component fixture test found a partial/unexpected library: $($existing -join ', '). Refusing to modify it."
}

function New-TestPCM16WAV([int]$SampleValue) {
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

$createdDirectory = $false
$createdFiles = New-Object System.Collections.Generic.List[string]
$setupPath = 'build/installer/FartClock-Setup.exe'
$iscc = "${env:ProgramFiles(x86)}\Inno Setup 6\ISCC.exe"
try {
  if (-not (Test-Path -LiteralPath $soundDir -PathType Container)) {
    New-Item -ItemType Directory -Path $soundDir -Force | Out-Null
    $createdDirectory = $true
  }

  $values = @(1200, 2400, 3600, 4800)
  for ($i = 0; $i -lt $expected.Count; $i++) {
    $path = Join-Path $soundDir $expected[$i]
    $bytes = New-TestPCM16WAV $values[$i]
    [IO.File]::WriteAllBytes($path, $bytes)
    $createdFiles.Add($path)
  }

  if (-not (Test-Path -LiteralPath $iscc -PathType Leaf)) {
    throw "Inno Setup compiler not found: $iscc"
  }
  & $iscc /DMyAppVersion=0.0.0-dev installer/FartClock.iss
  if ($LASTEXITCODE -ne 0 -or -not (Test-Path -LiteralPath $setupPath -PathType Leaf)) {
    throw 'Could not compile the synthetic sound-component test installer.'
  }

  ./scripts/check-installer.ps1
  ./scripts/test-installer-smoke.ps1 -SetupPath $setupPath
  Write-Host 'Synthetic sound-component installer test passed: default selection, per-user copy, user-edit preservation, user-added file preservation, uninstall preservation and Custom opt-out.' -ForegroundColor Green
}
finally {
  foreach ($path in $createdFiles) {
    if (Test-Path -LiteralPath $path -PathType Leaf) { Remove-Item -LiteralPath $path -Force }
  }
  if ($createdDirectory -and (Test-Path -LiteralPath $soundDir -PathType Container) -and
      -not (Get-ChildItem -LiteralPath $soundDir -Force | Select-Object -First 1)) {
    Remove-Item -LiteralPath $soundDir -Force
  }
  if (Test-Path -LiteralPath $setupPath -PathType Leaf) { Remove-Item -LiteralPath $setupPath -Force }
}
