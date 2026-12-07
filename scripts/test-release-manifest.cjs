'use strict';

const assert = require('node:assert/strict');
const crypto = require('node:crypto');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const test = require('node:test');

const {
  createReleaseManifest,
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

test('preview manifest is derived from the exact installer bytes', () => {
  const bytes = Buffer.from('CI-only synthetic Windows installer bytes');
  withInstaller(bytes, (installerPath) => {
    const manifest = createReleaseManifest({
      version: '0.1.0-alpha.2',
      channel: 'preview',
      repository,
      installerPath
    });

    assert.equal(manifest.published, true);
    assert.equal(manifest.channel, 'preview');
    assert.equal(manifest.installerUrl,
      'https://github.com/' + repository + '/releases/download/v0.1.0-alpha.2/FartClock-Setup.exe');
    assert.equal(manifest.sha256, crypto.createHash('sha256').update(bytes).digest('hex'));
    assert.ok(Number.isFinite(Date.parse(manifest.publishedAt)));
    assert.doesNotThrow(() => validatePublishedManifest(manifest, { repository, channel: 'preview' }));
  });
});

test('stable manifest requires a stable SemVer version', () => {
  withInstaller(Buffer.from('stable candidate'), (installerPath) => {
    const manifest = createReleaseManifest({
      version: '1.2.3',
      channel: 'stable',
      repository,
      installerPath
    });
    assert.equal(manifest.channel, 'stable');
    assert.doesNotThrow(() => validatePublishedManifest(manifest, { repository, channel: 'stable' }));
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

test('rejects altered package URL, channel, digest and timestamp', () => {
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
      ['publishedAt', 'yesterday', /ISO 8601/]
    ]) {
      const tampered = { ...original, [field]: value };
      assert.throws(() => validatePublishedManifest(tampered, { repository, channel: 'preview' }), pattern);
    }
    assert.throws(() => validatePublishedManifest(original, {
      repository: 'attacker/fork',
      channel: 'preview'
    }), /exact repository/);
  });
});

test('rejects unpublished manifests as release candidates', () => {
  assert.throws(() => validatePublishedManifest({
    version: '0.1.0-alpha.1',
    channel: 'preview',
    published: false,
    installerUrl: '',
    sha256: '',
    notes: 'not published',
    publishedAt: ''
  }, { repository, channel: 'preview' }), /published=true/);
});
