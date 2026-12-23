param(
  [Parameter(Mandatory = $true)]
  [string]$OutputDirectory,

  [string]$Version = "0.0.0-dev"
)

$ErrorActionPreference = "Stop"

function Invoke-Checked {
  param(
    [Parameter(Mandatory = $true)][string]$Command,
    [Parameter(Mandatory = $true)][string[]]$Arguments
  )

  & $Command @Arguments
  if ($LASTEXITCODE -ne 0) {
    throw "Command failed with exit code $LASTEXITCODE : $Command $($Arguments -join ' ')"
  }
}

function Get-Icon256PngBase64 {
  param([Parameter(Mandatory = $true)][string]$Path)

  [byte[]]$bytes = [IO.File]::ReadAllBytes($Path)
  if ($bytes.Length -lt 6 -or
      [BitConverter]::ToUInt16($bytes, 0) -ne 0 -or
      [BitConverter]::ToUInt16($bytes, 2) -ne 1) {
    throw "Invalid ICO header: $Path"
  }

  $count = [BitConverter]::ToUInt16($bytes, 4)
  if ($count -lt 1 -or $bytes.Length -lt (6 + 16 * $count)) {
    throw "Invalid ICO directory: $Path"
  }

  [byte[]]$pngSignature = @(137, 80, 78, 71, 13, 10, 26, 10)
  for ($index = 0; $index -lt $count; $index++) {
    $entry = 6 + (16 * $index)
    $width = if ($bytes[$entry] -eq 0) { 256 } else { [int]$bytes[$entry] }
    $height = if ($bytes[$entry + 1] -eq 0) { 256 } else { [int]$bytes[$entry + 1] }
    if ($width -ne 256 -or $height -ne 256) { continue }

    $length = [long][BitConverter]::ToUInt32($bytes, $entry + 8)
    $offset = [long][BitConverter]::ToUInt32($bytes, $entry + 12)
    if ($length -lt 8 -or $offset -lt 0 -or $offset + $length -gt $bytes.Length) {
      throw "Invalid 256px image entry in $Path"
    }

    $isPng = $true
    for ($byteIndex = 0; $byteIndex -lt 8; $byteIndex++) {
      if ($bytes[[int]($offset + $byteIndex)] -ne $pngSignature[$byteIndex]) {
        $isPng = $false
        break
      }
    }
    if (-not $isPng) { continue }

    [byte[]]$frame = [byte[]]::new([int]$length)
    [Array]::Copy($bytes, [int]$offset, $frame, 0, [int]$length)
    return [Convert]::ToBase64String($frame)
  }

  throw "No 256x256 PNG frame found in $Path"
}

$originalGoOS = [Environment]::GetEnvironmentVariable("GOOS", "Process")
$originalGoARCH = [Environment]::GetEnvironmentVariable("GOARCH", "Process")
$createdResources = @()
$temporaryDirectories = @()

try {
  # go-winres must run as a native tool on the build runner. It emits a COFF
  # resource object for Windows, which Go then links into each PE executable.
  [Environment]::SetEnvironmentVariable("GOOS", $null, "Process")
  [Environment]::SetEnvironmentVariable("GOARCH", $null, "Process")
  Invoke-Checked "go" @("install", "github.com/tc-hib/go-winres@v0.3.3")

  $goBin = (& go env GOBIN | Out-String).Trim()
  if ([string]::IsNullOrWhiteSpace($goBin)) {
    $goPath = (& go env GOPATH | Out-String).Trim()
    $goBin = Join-Path $goPath "bin"
  }
  $toolName = if ($env:OS -eq "Windows_NT") { "go-winres.exe" } else { "go-winres" }
  $goWinres = Join-Path $goBin $toolName
  if (-not (Test-Path -LiteralPath $goWinres -PathType Leaf)) {
    throw "Pinned go-winres tool was not installed at $goWinres"
  }

  $apps = @(
    @{
      Package = "cmd/fartclock"
      Product = "FartClock"
      Description = "FartClock"
      OriginalFilename = "FartClock.exe"
      OutputFilename = "FartClock.exe"
    },
    @{
      Package = "cmd/fartclock-villain"
      Product = "FartClock"
      Description = "FartClock Villain"
      OriginalFilename = "FartClock-Villain.exe"
      OutputFilename = "FartClock-Villain.exe"
    }
  )

  $canonicalArtwork = Get-Icon256PngBase64 "assets/icon.ico"
  foreach ($app in $apps) {
    $resourcePath = Join-Path $app.Package "rsrc_windows_amd64.syso"
    if (Test-Path -LiteralPath $resourcePath) {
      throw "Refusing to overwrite an existing resource object: $resourcePath"
    }
    $resourcePrefix = Join-Path $app.Package "rsrc"

    Invoke-Checked $goWinres @(
      "simply",
      "--arch", "amd64",
      "--icon", "assets/icon.ico",
      "--manifest", "gui",
      "--file-description", $app.Description,
      "--product-name", $app.Product,
      "--original-filename", $app.OriginalFilename,
      "--out", $resourcePrefix
    )
    if (-not (Test-Path -LiteralPath $resourcePath -PathType Leaf)) {
      throw "go-winres did not create the expected resource object: $resourcePath"
    }
    $createdResources += $resourcePath
  }

  $output = [IO.Path]::GetFullPath($OutputDirectory)
  New-Item -ItemType Directory -Force -Path $output | Out-Null

  [Environment]::SetEnvironmentVariable("GOOS", "windows", "Process")
  [Environment]::SetEnvironmentVariable("GOARCH", "amd64", "Process")
  $ldflags = "-H=windowsgui -X main.version=$Version"

  foreach ($app in $apps) {
    $exePath = Join-Path $output $app.OutputFilename
    Invoke-Checked "go" @(
      "build",
      "-trimpath",
      "-ldflags=$ldflags",
      "-o", $exePath,
      "./$($app.Package)"
    )

    if (-not (Test-Path -LiteralPath $exePath -PathType Leaf)) {
      throw "Windows executable was not produced: $exePath"
    }

    # Extract the compiled PE resources and compare the embedded icon's
    # 256px PNG frame byte-for-byte against the canonical installer/favicon ICO.
    $extractPath = Join-Path $output (".icon-check-" + [IO.Path]::GetFileNameWithoutExtension($exePath))
    if (Test-Path -LiteralPath $extractPath) {
      Remove-Item -LiteralPath $extractPath -Recurse -Force
    }
    New-Item -ItemType Directory -Force -Path $extractPath | Out-Null
    $temporaryDirectories += $extractPath
    Invoke-Checked $goWinres @("extract", "--dir", $extractPath, $exePath)

    $embeddedIcon = Join-Path $extractPath "#1_0000.ico"
    if (-not (Test-Path -LiteralPath $embeddedIcon -PathType Leaf)) {
      throw "$($app.OutputFilename) is missing its embedded Windows application icon resource."
    }
    $embeddedArtwork = Get-Icon256PngBase64 $embeddedIcon
    if ($embeddedArtwork -cne $canonicalArtwork) {
      throw "$($app.OutputFilename) has embedded icon artwork that differs from assets/icon.ico."
    }
    Write-Host "Verified embedded application icon: $($app.OutputFilename)" -ForegroundColor Green
  }
}
finally {
  foreach ($path in $createdResources) {
    if (Test-Path -LiteralPath $path) {
      Remove-Item -LiteralPath $path -Force
    }
  }
  foreach ($path in $temporaryDirectories) {
    if (Test-Path -LiteralPath $path) {
      Remove-Item -LiteralPath $path -Recurse -Force
    }
  }
  [Environment]::SetEnvironmentVariable("GOOS", $originalGoOS, "Process")
  [Environment]::SetEnvironmentVariable("GOARCH", $originalGoARCH, "Process")
}
