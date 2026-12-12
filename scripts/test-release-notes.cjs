'use strict';

const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');
const test = require('node:test');

const { buildReleaseNotes } = require('./release-notes.cjs');

test('initial preview notes prominently disclose experimental status and deferred physical QA', () => {
  const notes = buildReleaseNotes({
    version: '0.1.0-alpha.1',
    channel: 'preview',
    validation: 'ALPHA-TESTING-DEFERRED'
  });

  assert.match(notes, /EXPERIMENTAL PREVIEW — NOT A VALIDATED STABLE RELEASE/);
  assert.match(notes, /ALPHA-TESTING-DEFERRED/);
  assert.match(notes, /physical\/manual QA/);
  assert.match(notes, /audio-device and tray\/session behaviour/);
  assert.match(notes, /second-device discovery/);
  assert.match(notes, /clean-machine installer testing/);
  assert.match(notes, /before a stable release/);
  assert.match(notes, /Remote LAN dashboard access, remote pairing and phone-as-controller are unavailable/);
  assert.match(notes, /FartClock-Setup\.exe/);
  assert.match(notes, /FartClock-Finder\.zip/);
  assert.match(notes, /SHA256SUMS\.txt/);
});

test('later preview notes retain prerelease disclosure without claiming QA is deferred', () => {
  const notes = buildReleaseNotes({
    version: '0.1.0-beta.2',
    channel: 'preview',
    validation: 'WINDOWS-TESTED'
  });

  assert.match(notes, /EXPERIMENTAL PREVIEW — NOT A VALIDATED STABLE RELEASE/);
  assert.match(notes, /WINDOWS-TESTED/);
  assert.doesNotMatch(notes, /ALPHA-TESTING-DEFERRED/);
  assert.doesNotMatch(notes, /Physical Windows runtime, actual audio-device/);
});

test('stable release notes require Windows-tested acknowledgement and never use preview language', () => {
  const notes = buildReleaseNotes({
    version: '1.0.0',
    channel: 'stable',
    validation: 'WINDOWS-TESTED'
  });

  assert.match(notes, /Stable release/);
  assert.match(notes, /WINDOWS-TESTED/);
  assert.doesNotMatch(notes, /EXPERIMENTAL PREVIEW/);
  assert.doesNotMatch(notes, /ALPHA-TESTING-DEFERRED/);
});

test('release-note inputs reject invalid version, channel and acknowledgement combinations', () => {
  assert.throws(() => buildReleaseNotes({
    version: 'v0.1.0-alpha.1', channel: 'preview', validation: 'ALPHA-TESTING-DEFERRED'
  }), /valid SemVer/);
  assert.throws(() => buildReleaseNotes({
    version: '0.1.0', channel: 'preview', validation: 'ALPHA-TESTING-DEFERRED'
  }), /prerelease SemVer/);
  assert.throws(() => buildReleaseNotes({
    version: '0.1.0-beta.1', channel: 'preview', validation: 'ALPHA-TESTING-DEFERRED'
  }), /requires an alpha prerelease/);
  assert.throws(() => buildReleaseNotes({
    version: '0.1.0-rc.1', channel: 'preview', validation: 'ALPHA-TESTING-DEFERRED'
  }), /requires an alpha prerelease/);
  assert.doesNotThrow(() => buildReleaseNotes({
    version: '0.1.0-alpha.2', channel: 'preview', validation: 'ALPHA-TESTING-DEFERRED'
  }));
  assert.throws(() => buildReleaseNotes({
    version: '1.0.0-alpha.1', channel: 'stable', validation: 'WINDOWS-TESTED'
  }), /cannot use a prerelease/);
  assert.throws(() => buildReleaseNotes({
    version: '1.0.0', channel: 'stable', validation: 'ALPHA-TESTING-DEFERRED'
  }), /require the WINDOWS-TESTED/);
  assert.throws(() => buildReleaseNotes({
    version: '0.1.0-alpha.1', channel: 'preview', validation: 'UNRECOGNISED'
  }), /Validation must be/);
  assert.throws(() => buildReleaseNotes({
    version: '0.1.0-alpha.01', channel: 'preview', validation: 'WINDOWS-TESTED'
  }), /leading zeroes/);
});

test('command-line generator writes the exact channel-specific release-note file', () => {
  const temporaryDirectory = fs.mkdtempSync(path.join(os.tmpdir(), 'fartclock-release-notes-'));
  const output = path.join(temporaryDirectory, 'release', 'RELEASE-NOTES.md');
  const script = path.join(__dirname, 'release-notes.cjs');

  try {
    const result = spawnSync(process.execPath, [
      script,
      '--version', '0.1.0-alpha.1',
      '--channel', 'preview',
      '--validation', 'ALPHA-TESTING-DEFERRED',
      '--output', output
    ], { encoding: 'utf8' });

    assert.equal(result.status, 0, result.stderr);
    assert.match(fs.readFileSync(output, 'utf8'), /EXPERIMENTAL PREVIEW — NOT A VALIDATED STABLE RELEASE/);
  } finally {
    fs.rmSync(temporaryDirectory, { recursive: true, force: true });
  }
});
