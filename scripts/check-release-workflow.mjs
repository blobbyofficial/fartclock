import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';

const release = await readFile('.github/workflows/release.yml', 'utf8');
const ci = await readFile('.github/workflows/ci.yml', 'utf8');
const build = await readFile('.github/workflows/build-windows.yml', 'utf8');
const pages = await readFile('.github/workflows/pages.yml', 'utf8');
const installerSmoke = await readFile('scripts/test-installer-smoke.ps1', 'utf8');

const normalize = (text) => text.replace(/\r\n/g, '\n').replace(/\r/g, '\n');
const [releaseWorkflow, ciWorkflow, buildWorkflow, pagesWorkflow] =
  [release, ci, build, pages].map(normalize);

assert.match(releaseWorkflow, /^on:\n  workflow_dispatch:/m, 'Release workflow must be manually dispatched');
assert.doesNotMatch(releaseWorkflow, /^  (?:push|pull_request|schedule|workflow_run):/m, 'Release workflow must not publish on ordinary repository events');
assert.match(releaseWorkflow, /confirmation:[\s\S]*?required: true[\s\S]*?type: string/, 'Explicit owner confirmation input is required');
assert.match(releaseWorkflow, /windows_validation:[\s\S]*?required: true[\s\S]*?type: string/, 'Explicit Windows validation input is required');
assert.match(releaseWorkflow, /if: inputs\.confirmation == 'PUBLISH' && inputs\.windows_validation == 'WINDOWS-TESTED'/, 'Release job must be guarded by both confirmations');
assert.match(releaseWorkflow, /const expectedRef = 'refs\/heads\/' \+ context\.payload\.repository\.default_branch/, 'Release must identify the default branch');
assert.match(releaseWorkflow, /context\.ref !== expectedRef/, 'Release must reject dispatches from unmerged branches');

assert.match(releaseWorkflow, /^permissions:\n  contents: read$/m, 'Workflow-level token permissions should be read-only');
assert.match(releaseWorkflow, /^  release:\n    permissions:\n      contents: write$/m, 'Only the release job should receive content write permission');
assert.match(releaseWorkflow, /^  deploy-site:[\s\S]*?permissions:\n      actions: read\n      contents: read\n      pages: write\n      id-token: write/m, 'Pages deployment must receive only deployment permissions');

for (const asset of ['FartClock-Setup.exe', 'FartClock-Finder.zip', 'SHA256SUMS.txt', 'VERSION.txt']) {
  assert.ok(release.includes(asset), 'Release workflow is missing package asset: ' + asset);
}
assert.match(releaseWorkflow, /Get-FileHash[^\n]*SHA256/, 'Release workflow must generate package checksums');
assert.match(releaseWorkflow, /check-release-packages\.ps1[\s\S]*?-Version \$env:RELEASE_VERSION/, 'Release package validation must check the embedded Finder version');
assert.match(releaseWorkflow, /test-installer-smoke\.ps1/, 'Release workflow must smoke-test fresh install and uninstall before publication');
assert.match(buildWorkflow, /test-installer-smoke\.ps1/, 'Windows package workflow must smoke-test fresh install and uninstall');
assert.match(installerSmoke, /\[guid\]::NewGuid\(\)/, 'Installer smoke test must use a unique temporary installation');
assert.match(installerSmoke, /existing startup entry/i, 'Installer smoke test must refuse to overwrite an existing startup entry');
assert.match(installerSmoke, /existing Start Menu group/i, 'Installer smoke test must refuse to overwrite an existing Start Menu group');
assert.match(installerSmoke, /Start-Process -FilePath \$resolvedSetup[\s\S]*?Start-Process -FilePath \$resolvedSetup/, 'Installer smoke test must run both a fresh install and a second install/upgrade');
assert.match(installerSmoke, /legacy Finder executable placeholder[\s\S]*?legacy Finder shortcut placeholder/, 'Installer smoke test must seed both legacy Finder leftovers before upgrade');
assert.match(installerSmoke, /Upgrade did not remove the legacy bundled Finder executable/, 'Installer smoke test must assert legacy Finder executable cleanup');
assert.match(installerSmoke, /Upgrade did not remove the legacy Finder Start Menu shortcut/, 'Installer smoke test must assert legacy Finder shortcut cleanup');
assert.match(installerSmoke, /\$shortcutFiles\.Count -ne 1/, 'Installer smoke test must verify there is exactly one host shortcut');
assert.match(installerSmoke, /\[System\.Threading\.Mutex\]::new\(\$false, 'FartClock\.SingleInstance'/, 'Installer smoke test must hold the same named mutex as the running host');
assert.match(installerSmoke, /Uninstaller proceeded while the FartClock single-instance mutex existed/, 'Installer smoke test must assert uninstall is blocked while the host mutex exists');
assert.match(installerSmoke, /WaitForExit\(15000\)/, 'Blocked uninstall probe must have a finite timeout');
assert.match(installerSmoke, /Stop-Process -Id \$blockedUninstall\.Id -Force/, 'Blocked uninstall probe must clean up only its own stuck test process');
assert.match(installerSmoke, /With the host's named mutex released, ordinary uninstall must now succeed/, 'Installer smoke test must release the mutex before the normal uninstall');
assert.match(installerSmoke, /ordinary uninstall must preserve user data/i, 'Installer smoke test must verify settings and uploaded sounds survive uninstall');
assert.match(installerSmoke, /Remove-Item -LiteralPath \$testRoot -Recurse -Force/, 'Installer smoke test cleanup must be confined to its unique temporary root');

assert.match(releaseWorkflow, /crypto\.createHash\('sha256'\)/, 'Updater manifest hash must be calculated from the built installer');
assert.match(releaseWorkflow, /createOrUpdateFileContents/, 'Updater manifest must be written to the default branch');
assert.ok(release.indexOf('Publish GitHub release assets') < release.indexOf('Update verified updater manifest'), 'Manifest must not be published before the release assets exist');
assert.match(releaseWorkflow, /deploy-site:\n    needs: release/, 'Pages deployment must wait for successful release publication');

for (const [name, workflow] of [['CI', ci], ['Windows build', build], ['Pages', pages]]) {
  assert.doesNotMatch(workflow, /softprops\/action-gh-release|createOrUpdateFileContents/, name + ' must not publish a release or updater manifest');
  assert.match(workflow, /contents: read/, name + ' workflow should retain read-only content permissions');
}

assert.match(ciWorkflow, /node scripts\/check-release-workflow\.mjs/, 'CI must run release gate validation');
assert.match(buildWorkflow, /node scripts\/check-release-workflow\.mjs/, 'Windows package validation must run release gate checks');
assert.match(pagesWorkflow, /node scripts\/check-release-workflow\.mjs/, 'Pages validation must run release gate checks');

const requiredPins = [
  [ci, 'actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1'],
  [ci, 'actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5'],
  [build, 'actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1'],
  [build, 'actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5'],
  [build, 'actions/upload-artifact@cf430e030ddbb5b0abf93d22962f4752f3646cd9'],
  [pages, 'actions/github-script@3a2844b7e9c422d3c10d287c895573f7108da1b3'],
  [pages, 'actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1'],
  [pages, 'actions/configure-pages@45bfe0192ca1faeb007ade9deae92b16b8254a0d'],
  [pages, 'actions/upload-pages-artifact@fc324d3547104276b827a68afc52ff2a11cc49c9'],
  [pages, 'actions/deploy-pages@368f82528645a54fb793d4d04e342629a3f51346'],
  [release, 'actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1'],
  [release, 'actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5'],
  [release, 'actions/github-script@3a2844b7e9c422d3c10d287c895573f7108da1b3'],
  [release, 'softprops/action-gh-release@88b783939ccdbabad21b9a37510aed7fad5f2e60'],
  [release, 'actions/upload-pages-artifact@fc324d3547104276b827a68afc52ff2a11cc49c9'],
  [release, 'actions/deploy-pages@368f82528645a54fb793d4d04e342629a3f51346']
];
for (const [rawWorkflow, pin] of requiredPins) {
  const workflow = normalize(rawWorkflow);
  assert.ok(workflow.includes(pin), 'Workflow is missing immutable action pin: ' + pin);
}
for (const [name, rawWorkflow] of [['CI', ci], ['Windows build', build], ['Pages', pages], ['Release', release]]) {
  const workflow = normalize(rawWorkflow);
  assert.doesNotMatch(workflow, /^\s*uses:\s+[^\n]+@(?![a-f0-9]{40}\s+#\s+v[0-9]+)/m, name + ' workflow contains an action that is not pinned to a versioned commit SHA');
}

console.log('Release workflow manual gate, branch guard, token scopes, immutable action pins and package contracts verified.');
