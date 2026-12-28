param(
    [string]$SetupPath = 'build/FartClock-Setup.exe',
    [string]$VillainPackagePath = 'build/FartClock-Villain.zip',
    [string]$ChecksumsPath = 'build/SHA256SUMS.txt',
    [string]$Version = '0.0.0-dev'
)

$ErrorActionPreference = 'Stop'

foreach ($path in @($SetupPath, $VillainPackagePath, $ChecksumsPath)) {
    if (-not (Test-Path -LiteralPath $path -PathType Leaf)) {
        throw "Required release package file is missing: $path"
    }
}

Add-Type -AssemblyName System.IO.Compression.FileSystem
$archive = [System.IO.Compression.ZipFile]::OpenRead((Resolve-Path -LiteralPath $VillainPackagePath).Path)
try {
    $entries = @($archive.Entries | Where-Object { -not $_.FullName.EndsWith('/') } | ForEach-Object { $_.FullName } | Sort-Object)
    $expected = @('FartClock-Villain.exe', 'assets/icon.ico', 'VERSION.txt', 'README.txt') | Sort-Object
    if ($entries.Count -ne $expected.Count) {
        throw "Villain ZIP must contain the Villain executable, icon, VERSION.txt and portable README.txt only. Found: $($entries -join ', ')"
    }
    for ($index = 0; $index -lt $expected.Count; $index++) {
        if ($entries[$index] -ne $expected[$index]) {
            throw "Unexpected Villain ZIP contents. Expected: $($expected -join ', '); found: $($entries -join ', ')"
        }
    }
    if ($entries -contains 'FartClock.exe') {
        throw 'Villain ZIP must not contain the Victim host executable.'
    }


    $readmeEntry = $archive.GetEntry('README.txt')
    if ($null -eq $readmeEntry) {
        throw 'Villain ZIP is missing its portable README.txt.'
    }
    $readmeReader = [System.IO.StreamReader]::new($readmeEntry.Open())
    try {
        $portableReadme = $readmeReader.ReadToEnd()
    }
    finally {
        $readmeReader.Dispose()
    }
    if ([string]::IsNullOrWhiteSpace($portableReadme)) {
        throw 'Villain ZIP README.txt must not be empty.'
    }
    foreach ($requiredText in @('Start Menu shortcut', 'Update', 'Remove the application', '%APPDATA%\FartClock\Villain', 'does NOT revoke')) {
        if ($portableReadme -notmatch [regex]::Escape($requiredText)) {
            throw "Villain ZIP README.txt is missing required portable lifecycle guidance: $requiredText"
        }
    }

    $versionEntry = $archive.GetEntry('VERSION.txt')
    if ($null -eq $versionEntry) {
        throw 'Villain ZIP is missing VERSION.txt.'
    }
    $reader = [System.IO.StreamReader]::new($versionEntry.Open())
    try {
        $packageVersion = $reader.ReadToEnd().Trim()
    }
    finally {
        $reader.Dispose()
    }
    if ([string]::IsNullOrWhiteSpace($Version) -or $packageVersion -ne $Version) {
        throw "Villain package version mismatch. Expected '$Version'; found '$packageVersion'."
    }
}
finally {
    $archive.Dispose()
}

$expectedChecksums = @(
    ((Get-FileHash -LiteralPath $SetupPath -Algorithm SHA256).Hash.ToLowerInvariant() + '  FartClock-Setup.exe'),
    ((Get-FileHash -LiteralPath $VillainPackagePath -Algorithm SHA256).Hash.ToLowerInvariant() + '  FartClock-Villain.zip')
)
$actualChecksums = @(Get-Content -LiteralPath $ChecksumsPath)
if ($actualChecksums.Count -ne $expectedChecksums.Count) {
    throw "Checksum file must contain exactly $($expectedChecksums.Count) entries."
}
for ($index = 0; $index -lt $expectedChecksums.Count; $index++) {
    if ($actualChecksums[$index].Trim() -ne $expectedChecksums[$index]) {
        throw "Checksum mismatch or unexpected entry on line $($index + 1)."
    }
}

Write-Host 'Separate Victim/Villain packages and SHA-256 checksums verified.' -ForegroundColor Green
