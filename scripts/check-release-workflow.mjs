import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';

const release = await readFile('.github/workflows/release.yml', 'utf8');
const ci = await readFile('.github/workflows/ci.yml', 'utf8');
const build = await readFile('.github/workflows/build-windows.yml', 'utf8');
const pages = await readFile('.github/workflows/pages.yml', 'utf8');

assert.match(release, /^on:\n  workflow_dispatch:/m, 'Release workflow must be manually dispatched');
assert.doesNotMatch(release, /^  (?:push|pull_request|schedule|workflow_run):/m, 'Release workflow must not publish on ordinary repository events');
assert.match(release, /confirmation:[\s\S]*?required: true[\s\S]*?type: string/, 'Explicit owner confirmation input is required');
assert.match(release, /windows_validation:[\s\S]*?required: true[\s\S]*?type: string/, 'Explicit Windows validation input is required');
assert.match(release, /if: inputs\.confirmation == 'PUBLISH' && inputs\.windows_validation == 'WINDOWS-TESTED'/, 'Release job must be guarded by both confirmations');
assert.match(release, /const expectedRef = 'refs\/heads\/' \+ context\.payload\.repository\.default_branch/, 'Release must identify the default branch');
assert.match(release, /context\.ref !== expectedRef/, 'Release must reject dispatches from unmerged branches');

assert.match(release, /^permissions:\n  contents: read$/m, 'Workflow-level token permissions should be read-only');
assert.match(release, /^  release:\n    permissions:\n      contents: write$/m, 'Only the release job should receive content write permission');
assert.match(release, /^  deploy-site:[\s\S]*?permissions:\n      actions: read\n      contents: read\n      pages: write\n      id-token: write/m, 'Pages deployment must receive only deployment permissions');

for (const asset of ['FartClock-Setup.exe', 'FartClock-Finder.zip', 'SHA256SUMS.txt', 'VERSION.txt']) {
  assert.ok(release.includes(asset), 'Release workflow is missing package asset: ' + asset);
}
assert.match(release, /Get-FileHash[^\n]*SHA256/, 'Release workflow must generate package checksums');
assert.match(release, /check-release-packages\.ps1[\s\S]*?-Version \$env:RELEASE_VERSION/, 'Release package validation must check the embedded Finder version');
assert.match(release, /crypto\.createHash\('sha256'\)/, 'Updater manifest hash must be calculated from the built installer');
assert.match(release, /createOrUpdateFileContents/, 'Updater manifest must be written to the default branch');
assert.ok(release.indexOf('Publish GitHub release assets') < release.indexOf('Update verified updater manifest'), 'Manifest must not be published before the release assets exist');
assert.match(release, /deploy-site:\n    needs: release/, 'Pages deployment must wait for successful release publication');

for (const [name, workflow] of [['CI', ci], ['Windows build', build], ['Pages', pages]]) {
  assert.doesNotMatch(workflow, /softprops\/action-gh-release|createOrUpdateFileContents/, name + ' must not publish a release or updater manifest');
  assert.match(workflow, /contents: read/, name + ' workflow should retain read-only content permissions');
}

assert.match(ci, /node scripts\/check-release-workflow\.mjs/, 'CI must run release gate validation');
assert.match(build, /node scripts\/check-release-workflow\.mjs/, 'Windows package validation must run release gate checks');
assert.match(pages, /node scripts\/check-release-workflow\.mjs/, 'Pages validation must run release gate checks');

for (const [name, workflow] of [['CI', ci], ['Windows build', build], ['Pages', pages], ['Release', release]]) {
  const usesLines = workflow.split('\\n').filter((line) => /^\\s+uses:/.test(line));
  assert.ok(usesLines.length > 0, name + ' workflow should use external actions');
  for (const line of usesLines) {
    assert.match(line, /@[a-f0-9]{40}\\s+#\\s+v[0-9]+/i, name + ' action must be pinned to a reviewed commit SHA: ' + line.trim());
  }
}

console.log('Release workflow manual gate, branch guard, token scopes, immutable action pins and package contracts verified.');
