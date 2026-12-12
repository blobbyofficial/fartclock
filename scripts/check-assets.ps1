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
  'internal/server/web/assets/icon.svg'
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
Write-Host 'FartClock source, embedded dashboard and audio assets verified.'
