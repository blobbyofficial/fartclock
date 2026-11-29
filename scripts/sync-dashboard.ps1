$ErrorActionPreference = 'Stop'

$copies = @(
  @{ Source = 'web/index.html'; Destination = 'internal/server/web/index.html' },
  @{ Source = 'web/dashboard.css'; Destination = 'internal/server/web/assets/dashboard.css' },
  @{ Source = 'web/dashboard.js'; Destination = 'internal/server/web/assets/dashboard.js' }
)

foreach ($item in $copies) {
  if (!(Test-Path $item.Source)) { throw "Dashboard source missing: $($item.Source)" }
  $directory = Split-Path $item.Destination -Parent
  New-Item -ItemType Directory -Force $directory | Out-Null
  Copy-Item -LiteralPath $item.Source -Destination $item.Destination -Force
}

Write-Host 'Embedded dashboard copies synchronized.'
