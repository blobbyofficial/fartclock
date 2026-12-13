import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';

const release = await readFile('.github/workflows/release.yml', 'utf8');
const ci = await readFile('.github/workflows/ci.yml', 'utf8');
const build = await readFile('.github/workflows/build-windows.yml', 'utf8');
const pages = await readFile('.github/workflows/pages.yml', 'utf8');
const installerSmoke = await readFile('scripts/test-installer-smoke.ps1', 'utf8');
const installerScript = await readFile('installer/FartClock.iss', 'utf8');
const installerChecks = await readFile('scripts/check-installer.ps1', 'utf8');
const soundInstallerTest = await readFile('scripts/test-installer-sound-component.ps1', 'utf8');
const soundImporter = await readFile('scripts/import-sound-library.ps1', 'utf8');
const soundImporterTests = await readFile('scripts/test-sound-importer.ps1', 'utf8');
const windowsAppBuilder = await readFile('scripts/build-windows-apps.ps1', 'utf8');
assert.match(installerSmoke, /FartClock\.SingleInstance/, 'Windows smoke test must hold the real single-instance mutex while attempting uninstall');

assert.match(installerScript, /AlwaysShowComponentsList=yes/, 'Installer must display the optional component choice');
assert.match(installerScript, /Name: "soundlibrary"; Description: "Additional sound effects \(4 WAV files\)"; Types: full/, 'Sound library must be selected for a full install by default');
assert.ok(installerScript.includes("DestDir: \"{userappdata}\\FartClock\\sounds\"; Components: soundlibrary; Flags: ignoreversion onlyifdoesntexist uninsneveruninstall skipifsourcedoesntexist"), 'Bundled user sounds must not overwrite or be removed on uninstall');
assert.match(installerChecks, /onlyifdoesntexist/, 'Windows installer checks must validate user-sound preservation flags');
assert.match(installerSmoke, /Upgrade overwrote a user-edited bundled sound/, 'Installer smoke test must cover preserving user-edited default-library sounds');
assert.match(installerSmoke, /Custom installation should let users deselect the sound library/, 'Installer smoke test must cover opting out of the sound library');
assert.ok(build.includes('Exercise sound-library installer lifecycle (creator WAVs or isolated fixtures)') && build.includes('test-installer-sound-component.ps1'),
  'Windows package workflow must exercise the installer component with creator WAVs when present and safe fixtures otherwise');
assert.match(build, /check-assets\.ps1\s+-RequireSoundLibrary/,
  'Windows package workflow must enforce the four-file creator sound library and Fart 1 default parity gate');
assert.ok(soundInstallerTest.includes('finally {') && soundInstallerTest.includes('Remove-Item -LiteralPath $path -Force'),
  'Synthetic sound installer fixtures must be removed in a finally block');
assert.ok(soundInstallerTest.includes('test-installer-smoke.ps1'),
  'Synthetic sound installer fixtures must exercise the full install/upgrade/opt-out smoke test');

assert.match(installerSmoke, /Uninstall removed program files while FartClock\.SingleInstance was held/, 'Windows smoke test must confirm uninstall refusal preserves the installation');

assert.ok(build.includes('Test sound asset handoff importer') && build.includes('test-sound-importer.ps1'),
  'Windows package workflow must test the sound handoff importer');
assert.ok(soundImporter.includes('SHA-256 mismatch'), 'Sound importer must verify the supplied checksum manifest');
assert.ok(soundImporter.includes('Assert-PCM-WAV'), 'Sound importer must reject invalid or unsupported WAV assets');
assert.ok(soundImporter.includes('-not $Force'), 'Sound importer must protect differing working-tree assets unless explicitly forced');
assert.ok(soundImporterTests.includes('Explicit -Force'), 'Sound importer tests must cover the explicit overwrite path');
assert.ok(soundImporterTests.includes('without -Force'), 'Sound importer tests must cover protection of existing assets');
assert.ok(soundImporterTests.includes('tamperRejected') && soundImporterTests.includes('modified WAV'), 'Sound importer tests must reject a checksum-tampered WAV before writing files');
const manifestBuilder = await readFile('scripts/release-manifest.cjs', 'utf8');
const manifestTests = await readFile('scripts/test-release-manifest.cjs', 'utf8');
const publicationHelper = await readFile('scripts/release-publication.cjs', 'utf8');
const releaseNotesBuilder = await readFile('scripts/release-notes.cjs', 'utf8');
const releaseNotesTests = await readFile('scripts/test-release-notes.cjs', 'utf8');

const normalize = (text) => text.replace(/\r\n/g, '\n').replace(/\r/g, '\n');
const [releaseWorkflow, ciWorkflow, buildWorkflow, pagesWorkflow] =
  [release, ci, build, pages].map(normalize);

assert.match(releaseWorkflow, /^on:\n  workflow_dispatch:/m, 'Release workflow must be manually dispatched');
assert.match(pagesWorkflow, /^on:\n  workflow_dispatch:/m, 'Pages deployment must be manually dispatched');
assert.doesNotMatch(pagesWorkflow, /^  push:/m, 'Pages must not deploy automatically when documentation changes are pushed');
const pagesArtifactName = 'fartclock-pages-${{ github.run_id }}-${{ github.run_attempt }}';
assert.ok(pagesWorkflow.includes('name: ' + pagesArtifactName), 'Pages upload artifact must be unique to the workflow run attempt');
assert.ok(pagesWorkflow.includes('artifact_name: ' + pagesArtifactName), 'Pages deploy must select the exact artifact for the current run attempt');
assert.equal(pagesWorkflow.split(pagesArtifactName).length - 1, 3, 'Pages run-attempt artifact name must appear in the environment, upload and deploy settings');
assert.match(pagesWorkflow, /Wait for Pages artifact registration[\s\S]*?listWorkflowRunArtifacts/, 'Pages deployment must wait until the exact artifact is visible to the deploy API');
assert.doesNotMatch(pagesWorkflow, /uses: actions\/upload-pages-artifact@[^\n]*\n\s+with:\n\s+name:\s*github-pages(?:\r?\n|$)/, 'Pages upload must not use the shared default artifact name');
const releasePagesArtifactName = 'fartclock-release-pages-${{ github.run_id }}-${{ github.run_attempt }}';
assert.ok(releaseWorkflow.includes('name: ' + releasePagesArtifactName), 'Release workflow upload artifact must be unique to the run attempt');
assert.ok(releaseWorkflow.includes('artifact_name: ' + releasePagesArtifactName), 'Release workflow deploy must select its exact run-attempt artifact');
assert.equal(releaseWorkflow.split(releasePagesArtifactName).length - 1, 3, 'Release run-attempt artifact name must appear in the environment, upload and deploy settings');
assert.match(releaseWorkflow, /Wait for release Pages artifact registration[\s\S]*?listWorkflowRunArtifacts/, 'Release deployment must wait until its exact artifact is visible to the deploy API');
assert.doesNotMatch(releaseWorkflow, /uses: actions\/upload-pages-artifact@[^\n]*\n\s+with:\n\s+name:\s*github-pages(?:\r?\n|$)/, 'Release upload must not use the shared default artifact name');
assert.doesNotMatch(releaseWorkflow, /^  (?:push|pull_request|schedule|workflow_run):/m, 'Release workflow must not publish on ordinary repository events');
assert.match(releaseWorkflow, /confirmation:[\s\S]*?required: false[\s\S]*?type: string/, 'Publication confirmation must be optional during candidate preparation');
assert.match(releaseWorkflow, /confirmation !== 'PUBLISH'/, 'Second-stage publication must require explicit PUBLISH confirmation');
assert.match(releaseWorkflow, /const ownerLogin = repo\.data\.owner\.login;[\s\S]*?String\(context\.actor \|\| ''\)\.toLowerCase\(\) !== String\(ownerLogin\)\.toLowerCase\(\)/,
  'Release preflight must require the authenticated dispatcher to be the repository owner');
assert.match(releaseWorkflow, /windows_validation:[\s\S]*?ALPHA-TESTING-DEFERRED[\s\S]*?required: true[\s\S]*?type: string/, 'Explicit testing deferral input is required');
assert.match(releaseWorkflow, /^  preflight:[\s\S]*?runs-on: ubuntu-latest[\s\S]*?Verify publication gate and acknowledgements/m, 'A preflight job must always execute and report invalid release inputs');
assert.match(releaseWorkflow, /release:[\s\S]*?needs: preflight[\s\S]*?if: needs\.preflight\.result == 'success'/, 'Publishing must only run after explicit preflight success');
assert.doesNotMatch(releaseWorkflow, /^  release:[\s\S]*?^    if: inputs\./m, 'The publishing job must not be silently skipped by an input predicate');
assert.match(releaseWorkflow, /const alphaTestingDeferred = channel === 'preview' && validation === 'ALPHA-TESTING-DEFERRED'/, 'Testing deferral must only apply to preview releases');
assert.ok(releaseWorkflow.includes("if (alphaTestingDeferred && match[4] && match[4].split('.')[0] !== 'alpha')"), 'Deferred physical QA must only be allowed for alpha prerelease versions');
assert.match(releaseWorkflow, /windows_validation:[\s\S]*?ALPHA-TESTING-DEFERRED/, 'The exact deferral acknowledgement must be checked');
assert.match(releaseWorkflow, /if \(alphaTestingDeferred\)[\s\S]*?github\.paginate\(github\.rest\.repos\.listReleases[\s\S]*?previousReleases\.some\(\(release\) => !release\.draft && Boolean\(release\.published_at\)\)/, 'Testing deferral must only be usable on the first published release');
assert.match(releaseWorkflow, /const expectedRef = 'refs\/heads\/' \+ context\.payload\.repository\.default_branch/, 'Release must identify the default branch');
assert.match(releaseWorkflow, /context\.ref !== expectedRef/, 'Release must reject dispatches from unmerged branches');
assert.match(releaseWorkflow, /const fail = \(message\) => core\.setFailed\(message\)/, 'Release preflight must fail explicitly on invalid acknowledgements');

assert.match(releaseWorkflow, /^permissions:\n  contents: read$/m, 'Workflow-level token permissions should be read-only');
assert.match(releaseWorkflow, /^  preflight:\n    permissions:\n      actions: read\n      contents: read\n      pages: read$/m, 'Preflight must use read-only Actions, repository and Pages permissions');
assert.match(releaseWorkflow, /^  release:\n    needs: preflight\n    if: needs\.preflight\.result == 'success' && inputs\.operation == 'publish'\n    permissions:\n      actions: read\n      contents: write$/m, 'Only second-stage publication may receive Actions-read and content-write permissions after preflight succeeds');
assert.match(releaseWorkflow, /^  prepare:\n    needs: preflight\n    if: needs\.preflight\.result == 'success' && inputs\.operation == 'prepare'\n    permissions:\n      contents: read$/m, 'Preparation must be a read-only build and must not publish');
assert.match(releaseWorkflow, /^  deploy-site:[\s\S]*?permissions:\n      actions: read\n      contents: read\n      pages: write\n      id-token: write/m, 'Pages deployment must receive only deployment permissions');

for (const asset of ['FartClock-Setup.exe', 'FartClock-Villain.zip', 'SHA256SUMS.txt', 'VERSION.txt']) {
  assert.ok(release.includes(asset), 'Release workflow is missing package asset: ' + asset);
}

assert.match(releaseWorkflow, /build-windows-apps\.ps1[\s\S]*?-Version \$env:RELEASE_VERSION/,
  'Release preparation must use the shared Windows app builder with the selected release version.');
assert.match(windowsAppBuilder, /go-winres@v0\.3\.3/,
  'The native Windows icon resource tool must be pinned.');
assert.match(windowsAppBuilder, /"simply"[\s\S]*?assets\/icon\.ico/,
  'The Windows builder must embed the canonical ICO into both PE executables.');
assert.match(windowsAppBuilder, /"extract"[\s\S]*?embeddedArtwork -cne \$canonicalArtwork/,
  'The Windows builder must extract and verify each executable icon resource against the canonical ICO.');
assert.match(releaseWorkflow, /Get-FileHash[^\n]*SHA256/, 'Release workflow must generate package checksums');
assert.match(releaseWorkflow, /check-release-packages\.ps1[\s\S]*?-Version \$env:RELEASE_VERSION/, 'Release package validation must check the embedded Villain version');
assert.match(releaseWorkflow, /test-installer-smoke\.ps1/, 'Release workflow must smoke-test fresh install and uninstall before publication');
assert.match(buildWorkflow, /test-installer-smoke\.ps1/, 'Windows package workflow must smoke-test fresh install and uninstall');
assert.match(releaseWorkflow, /check-assets\.ps1\s+-RequireSoundLibrary/, 'Release workflow must refuse publication until all supplied sounds and the Fart 1 default are committed');
assert.match(releaseWorkflow, /Test sound asset handoff importer[\s\S]*?test-sound-importer\.ps1/, 'Release candidate preparation must rerun the sound-library importer regression tests');
assert.match(releaseWorkflow, /Exercise sound-library installer lifecycle[\s\S]*?test-installer-sound-component\.ps1/, 'Release candidate preparation must rerun the sound-library installer lifecycle tests');
assert.match(releaseWorkflow, /prepare:[\s\S]*?actions\/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1[\s\S]*?ref: \$\{\{ github\.sha \}\}/, 'Preparation must build from the exact default-branch commit that passed preflight');

assert.match(installerSmoke, /\[guid\]::NewGuid\(\)/, 'Installer smoke test must use a unique temporary installation');
assert.match(installerSmoke, /existing startup entry/i, 'Installer smoke test must refuse to overwrite an existing startup entry');
assert.match(installerSmoke, /existing Start Menu group/i, 'Installer smoke test must refuse to overwrite an existing Start Menu group');
assert.match(installerSmoke, /\$appDataDirectoryExisted = Test-Path[^\n]*\$appDataPath/, 'Installer smoke test must remember whether the user data directory existed before the test');
assert.match(installerSmoke, /\$soundsDirectoryExisted = Test-Path[^\n]*\$soundsDir/, 'Installer smoke test must remember whether the sounds directory existed before the test');
assert.match(installerSmoke, /if \(-not \$soundsDirectoryExisted -and \(Test-Path -LiteralPath \$soundsDir\)/, 'Installer smoke cleanup must not remove a pre-existing sounds directory');
assert.match(installerSmoke, /if \(-not \$appDataDirectoryExisted -and \(Test-Path -LiteralPath \$appDataPath\)/, 'Installer smoke cleanup must not remove a pre-existing user data directory');
assert.match(installerSmoke, /Start-Process -FilePath \$resolvedSetup[\s\S]*?Start-Process -FilePath \$resolvedSetup/, 'Installer smoke test must run both a fresh install and a second install/upgrade');
assert.match(installerSmoke, /legacy Finder executable placeholder[\s\S]*?legacy Finder shortcut placeholder/, 'Installer smoke test must seed both legacy Finder leftovers before upgrade');
assert.match(installerSmoke, /Upgrade did not remove the legacy bundled Finder executable/, 'Installer smoke test must assert legacy Finder executable cleanup');
assert.match(installerSmoke, /Upgrade did not remove the legacy Finder Start Menu shortcut/, 'Installer smoke test must assert legacy Finder shortcut cleanup');
assert.match(installerSmoke, /\$shortcutFiles\.Count -ne 1/, 'Installer smoke test must verify there is exactly one host shortcut');
assert.match(installerSmoke, /ordinary uninstall must preserve user data/i, 'Installer smoke test must verify settings and uploaded sounds survive uninstall');
assert.match(installerSmoke, /Remove-Item -LiteralPath \$testRoot -Recurse -Force/, 'Installer smoke test cleanup must be confined to its unique temporary root');

assert.match(releaseWorkflow, /node scripts\/release-manifest\.cjs create/, 'Release workflow must create a real-package manifest candidate before publication');
assert.match(releaseWorkflow, /node scripts\/release-manifest\.cjs validate-candidate/, 'Release workflow must validate an unpublished candidate before publication');
assert.match(releaseWorkflow, /build\/release\/updater-manifest\.json/, 'Release workflow must publish the exact validated manifest candidate');
assert.match(manifestBuilder, /crypto\.createHash\('sha256'\)/, 'Shared manifest builder must hash the exact installer bytes');
assert.match(manifestTests, /preview manifest candidate hashes the exact installer and remains unpublished/, 'Preview manifest generation must have a package-hash regression test and remain unpublished');
assert.match(manifestBuilder, /published: false/, 'A build-time manifest candidate must not claim that a release has been published');
assert.match(manifestBuilder, /publishedAt: ''/, 'A build-time manifest candidate must not claim a publication timestamp');
assert.match(manifestTests, /rejects altered package URL, channel, digest, timestamp and repository/, 'Manifest tampering must be covered by regression tests');
assert.match(manifestTests, /only with a publication timestamp/, 'A candidate must only become a published manifest after a publication timestamp exists');
assert.ok(
  releaseWorkflow.includes('Generate channel-specific release notes') &&
    releaseWorkflow.includes('scripts/release-notes.cjs') &&
    releaseWorkflow.includes('--validation'),
  'Release workflow must generate release notes from the actual release version, channel and validation acknowledgement'
);
assert.ok(
  releaseWorkflow.includes('RELEASE_VALIDATION: ${{ inputs.windows_validation }}'),
  'Release-note disclosure must use the exact publication validation acknowledgement'
);
assert.ok(
  releaseWorkflow.includes('body_path: build/release/RELEASE-NOTES.md') &&
    releaseWorkflow.includes('generate_release_notes: true'),
  'Experimental disclosure must be prepended to GitHub-generated changelog notes'
);
assert.ok(
  releaseNotesBuilder.includes('EXPERIMENTAL PREVIEW — NOT A VALIDATED STABLE RELEASE'),
  'Preview release notes must prominently disclose their experimental status'
);
assert.ok(
  releaseNotesBuilder.includes('Physical Windows runtime') &&
    releaseNotesBuilder.includes('second-device discovery') &&
    releaseNotesBuilder.includes('clean-machine installer testing'),
  'Initial preview notes must identify the physical QA that remains outstanding'
);
assert.ok(
  releaseNotesTests.includes('initial preview notes prominently disclose experimental status and deferred physical QA'),
  'Release-note disclosure must have a regression test'
);
assert.ok(
  releaseNotesTests.includes('stable release notes require Windows-tested acknowledgement'),
  'Stable release-note wording must have a regression test'
);
for (const [name, workflow] of [['CI', ciWorkflow], ['Windows build', buildWorkflow], ['Pages', pagesWorkflow], ['Release', releaseWorkflow]]) {
  assert.ok(workflow.includes('node --test scripts/test-release-notes.cjs'), name + ' workflow must test release-note generation');
}
assert.match(releaseWorkflow, /createOrUpdateFileContents/, 'Updater manifest must be written to the default branch');
assert.match(releaseWorkflow, /getReleaseByTag/, 'Updater manifest must be tied to the release actually published by GitHub');
assert.match(releaseWorkflow, /finalizePublishedManifest/, 'Release workflow must use the independently tested publication verifier');
assert.match(publicationHelper, /uploadedAssets.length === expectedAssets.size/, 'Publication verifier must reject missing or unexpected uploaded assets');
assert.match(publicationHelper, /browser_download_url/, 'Publication verifier must check exact GitHub download URLs');
assert.match(publicationHelper, /release.published_at/, 'Publication verifier must use the GitHub release timestamp');
assert.match(publicationHelper, /release\.prerelease === \(channel === 'preview'\)/, 'Publication verifier must match the release prerelease flag to the channel');
assert.match(publicationHelper, /manifest.published === false/, 'Publication verifier must start from an unpublished manifest candidate');
assert.match(publicationHelper, /validatePublishedManifest/, 'Publication verifier must validate the final published manifest');
assert.match(manifestTests, /finalizes a preview release only after exact assets and manifest match/, 'Post-publication validation must have a mocked success regression test');
assert.match(manifestTests, /rejects malformed published release metadata and assets/, 'Post-publication validation must test malformed release metadata and assets');
assert.match(manifestTests, /rejects a mismatched manifest or installer digest/, 'Post-publication validation must reject manifest and package digest mismatches');
assert.ok(release.indexOf('Publish GitHub release assets') < release.indexOf('Update verified updater manifest'), 'Manifest must not be published before the release assets exist');
assert.ok(
  releaseWorkflow.includes('- name: Verify publication gate and acknowledgements\n        id: verify') &&
    releaseWorkflow.includes('candidate_run_id: ${{ steps.verify.outputs.candidate_run_id }}'),
  'Preflight must expose the candidate outputs consumed by publication'
);
assert.match(releaseWorkflow, /target_commitish: \$\{\{ github\.sha \}\}/, 'The published release tag must point to the exact commit from which the reviewed candidate was built');
assert.match(releaseWorkflow, /repos\.getCommit\([\s\S]*?ref: tag[\s\S]*?taggedCommit\.data\.sha !== context\.sha/, 'Updater publication must verify the created tag resolves to the reviewed candidate commit');
assert.match(releaseWorkflow, /deploy-site:\n    needs: release/, 'Pages deployment must wait for successful release publication');

for (const [name, workflow] of [['CI', ci], ['Windows build', build], ['Pages', pages]]) {
  assert.doesNotMatch(workflow, /softprops\/action-gh-release|createOrUpdateFileContents/, name + ' must not publish a release or updater manifest');
  assert.match(workflow, /contents: read/, name + ' workflow should retain read-only content permissions');
}

assert.match(ciWorkflow, /node scripts\/check-release-workflow\.mjs/, 'CI must run release gate validation');
assert.match(ciWorkflow, /node --test scripts\/test-release-manifest\.cjs/, 'CI must run updater manifest generation tests');
assert.match(buildWorkflow, /node --test scripts\/test-release-manifest\.cjs/, 'Windows package workflow must run updater manifest generation tests');
assert.match(pagesWorkflow, /node --test scripts\/test-release-manifest\.cjs/, 'Pages validation must run updater manifest generation tests');
assert.match(releaseWorkflow, /node --test scripts\/test-release-manifest\.cjs/, 'Release workflow must run updater manifest generation tests');
assert.match(buildWorkflow, /release-manifest\.cjs create[\s\S]*?release-manifest\.cjs validate-candidate/, 'Windows package workflow must exercise an unpublished preview candidate using its real Setup.exe');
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
  [release, 'actions/download-artifact@9000827ccba6bdab643e8b6fd33ac0654aef8333'],
  [release, 'actions/upload-artifact@cf430e030ddbb5b0abf93d22962f4752f3646cd9'],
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


assert.match(releaseWorkflow, /operation:[\s\S]*?options: \[prepare, publish\]/, 'Release workflow must offer separate preparation and publication operations');
assert.match(releaseWorkflow, /candidate_run_id:[\s\S]*?required: false/, 'Publication must identify the exact successful preparation run');
assert.match(releaseWorkflow, /if \(operation === 'prepare'\)[\s\S]*?Preparation only: no release, tag, update manifest or Pages deployment/, 'Preparation must stop before publication');
assert.match(releaseWorkflow, /GITHUB_TRIGGERING_ACTOR[\s\S]*?String\(triggeringActor \|\| ''\)\.toLowerCase\(\) !== String\(ownerLogin\)\.toLowerCase\(\)/, 'Re-runs must also be dispatched by the repository owner');
assert.match(releaseWorkflow, /candidate\.workflow_id !== currentRun\.data\.workflow_id/, 'The selected candidate must come from this release workflow');
assert.match(releaseWorkflow, /candidate\.head_sha !== context\.sha/, 'Publication must reject candidates from a stale default-branch commit');
assert.match(releaseWorkflow, /const defaultBranchRef = await github\.rest\.git\.getRef[\s\S]*?defaultBranchRef\.data\.object\.sha !== context\.sha/, 'Preparation and publication must reject a default branch that moved after dispatch');
assert.match(releaseWorkflow, /release:[\s\S]*?ref: \$\{\{ github\.sha \}\}/, 'Publication must check out the exact workflow-dispatch commit used to prepare the candidate');
assert.match(releaseWorkflow, /candidate\.actor\.login[\s\S]*?ownerLogin/, 'Only an owner-built candidate can be published');
assert.match(releaseWorkflow, /listWorkflowRunArtifacts[\s\S]*?matches\.length !== 1[\s\S]*?matches\[0\]\.digest/, 'Publication must select one unexpired artifact with a verified SHA-256 digest');
assert.ok(releaseWorkflow.includes('FartClock-Release-Candidate-${{ github.run_id }}-${{ github.run_attempt }}'), 'Each candidate artifact must have a run/attempt-specific immutable name');
assert.match(releaseWorkflow, /actions\/download-artifact@9000827ccba6bdab643e8b6fd33ac0654aef833[\s\S]*?needs\.preflight\.outputs\.candidate_run_id/, 'Publication must download from the exact reviewed preparation run using the pinned v8.0.2 action');
assert.ok(releaseWorkflow.includes('digest-mismatch: error'), 'Publication must fail closed if the downloaded candidate artifact digest differs from GitHub metadata');
assert.match(releaseWorkflow, /CANDIDATE_ARTIFACT_DIGEST[\s\S]*?candidate\.sourceSha[\s\S]*?candidate\.setupSha256/, 'Downloaded candidate provenance and package hashes must be rechecked before publishing');
assert.ok(releaseWorkflow.includes('CANDIDATE_ARTIFACT_DIGEST -notmatch') && releaseWorkflow.includes('a-f0-9]{64}'), 'Publication must reject a missing or malformed immutable-artifact digest');
assert.match(releaseWorkflow, /Upload immutable owner-review candidate[\s\S]*?actions\/upload-artifact@cf430e030ddbb5b0abf93d22962f4752f3646cd9/, 'Preparation must upload an immutable review artifact');
assert.match(releaseWorkflow, /Show the owner what to inspect[\s\S]*?Nothing has been published/, 'Preparation summary must explicitly state that nothing was published');
assert.match(releaseWorkflow, /concurrency:[\s\S]*?cancel-in-progress: false/, 'Same-version release runs must serialize without cancellation');
assert.match(releaseWorkflow, /deploy-site:[\s\S]*?if: needs\.release\.result == 'success' && inputs\.operation == 'publish'/, 'Pages must deploy only after a successful second-stage publication');


console.log('Release workflow manual gate, branch guard, token scopes, immutable action pins and package contracts verified.');