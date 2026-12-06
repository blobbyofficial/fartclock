param(
    [string]$SetupPath = 'build/FartClock-Setup.exe',
    [string]$FinderPackagePath = 'build/FartClock-Finder.zip',
    [string]$ChecksumsPath = 'build/SHA256SUMS.txt'
)

$ErrorActionPreference = 'Stop'

foreach ($path in @($SetupPath, $FinderPackagePath, $ChecksumsPath)) {
    if (-not (Test-Path -LiteralPath $path -PathType Leaf)) {
        throw "Required release package file is missing: $path"
    }
}

Add-Type -AssemblyName System.IO.Compression.FileSystem
$archive = [System.IO.Compression.ZipFile]::OpenRead((Resolve-Path -LiteralPath $FinderPackagePath).Path)
try {
    $entries = @($archive.Entries | Where-Object { -not $_.FullName.EndsWith('/') } | ForEach-Object { $_.FullName } | Sort-Object)
    $expected = @('FartClock-Finder.exe', 'assets/icon.ico') | Sort-Object
    if ($entries.Count -ne $expected.Count) {
        throw "Finder ZIP must contain exactly the Finder executable and its icon. Found: $($entries -join ', ')"
    }
    for ($index = 0; $index -lt $expected.Count; $index++) {
        if ($entries[$index] -ne $expected[$index]) {
            throw "Unexpected Finder ZIP contents. Expected: $($expected -join ', '); found: $($entries -join ', ')"
        }
    }
    if ($entries -contains 'FartClock.exe') {
        throw 'Finder ZIP must not contain the Victim host executable.'
    }
}
finally {
    $archive.Dispose()
}

$expectedChecksums = @(
    ((Get-FileHash -LiteralPath $SetupPath -Algorithm SHA256).Hash.ToLowerInvariant() + '  FartClock-Setup.exe'),
    ((Get-FileHash -LiteralPath $FinderPackagePath -Algorithm SHA256).Hash.ToLowerInvariant() + '  FartClock-Finder.zip')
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
