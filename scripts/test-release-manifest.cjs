'use strict';

const assert = require('node:assert/strict');
const crypto = require('node:crypto');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const test = require('node:test');

const {
  createReleaseManifest,
  validateManifestCandidate,
  validatePublishedManifest,
  validateVersion
} = require('./release-manifest.cjs');

const repository = 'blobbyofficial/fartclock';

function withInstaller(bytes, callback) {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'fartclock-release-manifest-'));
  const installerPath = path.join(root, 'FartClock-Setup.exe');
  fs.writeFileSync(installerPath, bytes);
  try {
    callback(installerPath);
  } finally {
    fs.rmSync(root, { recursive: true, force: true });
  }
}

test('preview manifest candidate hashes the exact installer and remains unpublished', () => {
  const bytes = Buffer.from('CI-only synthetic Windows installer bytes');
  withInstaller(bytes, (installerPath) => {
    const manifest = createReleaseManifest({
      version: '0.1.0-alpha.2',
      channel: 'preview',
      repository,
      installerPath
    });

    assert.equal(manifest.published, false);
    assert.equal(manifest.channel, 'preview');
    assert.equal(manifest.installerUrl,
      'https://github.com/' + repository + '/releases/download/v0.1.0-alpha.2/FartClock-Setup.exe');
    assert.equal(manifest.sha256, crypto.createHash('sha256').update(bytes).digest('hex'));
    assert.equal(manifest.publishedAt, '');
    assert.doesNotThrow(() => validateManifestCandidate(manifest, { repository, channel: 'preview' }));
    assert.throws(() => validatePublishedManifest(manifest, { repository, channel: 'preview' }), /published=true/);
  });
});

test('stable manifest candidate requires a stable SemVer version and remains unpublished', () => {
  withInstaller(Buffer.from('stable candidate'), (installerPath) => {
    const manifest = createReleaseManifest({
      version: '1.2.3',
      channel: 'stable',
      repository,
      installerPath
    });
    assert.equal(manifest.published, false);
    assert.equal(manifest.publishedAt, '');
    assert.doesNotThrow(() => validateManifestCandidate(manifest, { repository, channel: 'stable' }));
  });
});

test('a candidate becomes a valid published manifest only with a publication timestamp', () => {
  withInstaller(Buffer.from('approved package'), (installerPath) => {
    const candidate = createReleaseManifest({
      version: '0.1.0-alpha.1',
      channel: 'preview',
      repository,
      installerPath
    });
    const published = {
      ...candidate,
      published: true,
      publishedAt: '2026-12-07T08:00:00.000Z'
    };
    assert.doesNotThrow(() => validatePublishedManifest(published, { repository, channel: 'preview' }));
    assert.throws(() => validateManifestCandidate(published, { repository, channel: 'preview' }), /published=false/);
  });
});

test('rejects invalid versions, channels and numeric prerelease leading zeroes', () => {
  assert.throws(() => validateVersion('v1.2.3', 'stable'), /valid SemVer/);
  assert.throws(() => validateVersion('01.2.3', 'stable'), /valid SemVer/);
  assert.throws(() => validateVersion('1.2.3+build.1', 'stable'), /valid SemVer/);
  assert.throws(() => validateVersion('1.2.3-alpha.01', 'preview'), /leading zeroes/);
  assert.throws(() => validateVersion('1.2.3', 'preview'), /prerelease/);
  assert.throws(() => validateVersion('1.2.3-beta', 'stable'), /cannot use a prerelease/);
  assert.throws(() => validateVersion('1.2.3-alpha', 'nightly'), /Channel/);
});

test('rejects empty installers and malformed repository names', () => {
  withInstaller(Buffer.alloc(0), (installerPath) => {
    assert.throws(() => createReleaseManifest({
      version: '0.1.0-alpha.1',
      channel: 'preview',
      repository,
      installerPath
    }), /must not be empty/);
  });
  assert.throws(() => createReleaseManifest({
    version: '0.1.0-alpha.1',
    channel: 'preview',
    repository: 'https://github.com/blobbyofficial/fartclock',
    installerPath: __filename
  }), /owner\/name/);
});

test('rejects altered package URL, channel, digest, timestamp and repository', () => {
  withInstaller(Buffer.from('candidate'), (installerPath) => {
    const original = createReleaseManifest({
      version: '0.1.0-alpha.1',
      channel: 'preview',
      repository,
      installerPath
    });

    for (const [field, value, pattern] of [
      ['installerUrl', 'https://example.com/FartClock-Setup.exe', /exact repository/],
      ['installerUrl', original.installerUrl + '?download=1', /exact repository/],
      ['channel', 'stable', /channel/],
      ['sha256', 'abc', /SHA-256/],
      ['publishedAt', 'yesterday', /publication timestamp/],
      ['published', true, /published=false/]
    ]) {
      const tampered = { ...original, [field]: value };
      assert.throws(() => validateManifestCandidate(tampered, { repository, channel: 'preview' }), pattern);
    }
    assert.throws(() => validateManifestCandidate(original, {
      repository: 'attacker/fork',
      channel: 'preview'
    }), /exact repository/);
  });
});

test('rejects empty unpublished feed templates as build candidates', () => {
  assert.throws(() => validateManifestCandidate({
    version: '0.0.0-alpha.1',
    channel: 'preview',
    published: false,
    installerUrl: '',
    sha256: '',
    notes: 'No preview release has been published.',
    publishedAt: ''
  }, { repository, channel: 'preview' }), /exact repository/);
});
