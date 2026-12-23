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

const { finalizePublishedManifest } = require('./release-publication.cjs');

function makePublicationFixture(overrides = {}) {
  const version = '0.1.0-alpha.3';
  const channel = 'preview';
  const repository = 'blobbyofficial/fartclock';
  const tag = 'v' + version;
  const assetSizes = { installer: 1200, villain: 640, checksums: 150 };
  const installerSha256 = crypto.createHash('sha256').update('approved setup bytes').digest('hex');
  const base = 'https://github.com/' + repository + '/releases/download/' + tag + '/';
  const manifest = {
    version, channel, published: false,
    installerUrl: base + 'FartClock-Setup.exe',
    sha256: installerSha256,
    notes: 'FartClock ' + version + '. See the GitHub release notes for details.',
    publishedAt: ''
  };
  const release = {
    tag_name: tag, draft: false, prerelease: true,
    published_at: '2026-12-10T20:00:00Z',
    assets: [
      { name: 'FartClock-Setup.exe', browser_download_url: base + 'FartClock-Setup.exe', size: assetSizes.installer, state: 'uploaded' },
      { name: 'FartClock-Villain.zip', browser_download_url: base + 'FartClock-Villain.zip', size: assetSizes.villain, state: 'uploaded' },
      { name: 'SHA256SUMS.txt', browser_download_url: base + 'SHA256SUMS.txt', size: assetSizes.checksums, state: 'uploaded' }
    ]
  };
  return {
    version, channel, repository, tag,
    assetSizes: overrides.assetSizes || assetSizes,
    installerSha256: overrides.installerSha256 || installerSha256,
    manifest: { ...manifest, ...(overrides.manifest || {}) },
    release: { ...release, ...(overrides.release || {}) }
  };
}

test('finalizes a preview release only after exact assets and manifest match', () => {
  const fixture = makePublicationFixture();
  const result = finalizePublishedManifest(fixture);
  assert.equal(result.published, true);
  assert.equal(result.publishedAt, '2026-12-10T20:00:00.000Z');
  assert.equal(result.sha256, fixture.installerSha256);
  assert.equal(fixture.manifest.published, false, 'Finalization must not mutate the unpublished candidate');
  assert.doesNotThrow(() => validatePublishedManifest(result, {
    repository: fixture.repository, channel: fixture.channel
  }));
});

test('accepts a stable release and normalizes a timestamp without milliseconds', () => {
  const fixture = makePublicationFixture();
  fixture.version = '1.0.0';
  fixture.channel = 'stable';
  fixture.tag = 'v1.0.0';
  fixture.release = {
    ...fixture.release,
    tag_name: 'v1.0.0',
    prerelease: false,
    assets: fixture.release.assets.map((asset) => ({
      ...asset,
      browser_download_url: asset.browser_download_url.replace('v0.1.0-alpha.3', 'v1.0.0')
    }))
  };
  fixture.manifest = {
    ...fixture.manifest,
    version: '1.0.0',
    channel: 'stable',
    installerUrl: fixture.manifest.installerUrl.replace('v0.1.0-alpha.3', 'v1.0.0')
  };
  const result = finalizePublishedManifest(fixture);
  assert.equal(result.publishedAt, '2026-12-10T20:00:00.000Z');
  assert.equal(result.channel, 'stable');
});

test('rejects malformed published release metadata and assets', () => {
  const validAssets = makePublicationFixture().release.assets;
  const mutations = [
    [{ release: { tag_name: 'v9.9.9' } }, /requested published tag/],
    [{ release: { draft: true } }, /requested published tag/],
    [{ release: { prerelease: false } }, /prerelease flag/],
    [{ release: { published_at: '' } }, /publication timestamp/],
    [{ release: { assets: [] } }, /exactly Setup\.exe/],
    [{ release: { assets: [...validAssets, { name: 'extra' }] } }, /exactly Setup\.exe/],
    [{ release: { assets: validAssets.map((asset, i) => i === 0 ? { ...asset, state: 'new' } : asset) } }, /missing or mismatched/],
    [{ release: { assets: validAssets.map((asset, i) => i === 1 ? { ...asset, size: asset.size + 1 } : asset) } }, /missing or mismatched/],
    [{ release: { assets: validAssets.map((asset, i) => i === 2 ? { ...asset, browser_download_url: 'https://example.com/SHA256SUMS.txt' } : asset) } }, /missing or mismatched/],
    [{ release: { assets: [validAssets[0], validAssets[1], { ...validAssets[2], name: 'FartClock-Setup.exe' }] } }, /missing or mismatched/]
  ];
  for (const [overrides, pattern] of mutations) {
    assert.throws(() => finalizePublishedManifest(makePublicationFixture(overrides)), pattern);
  }
});

test('rejects a mismatched manifest or installer digest', () => {
  const mutations = [
    [{ manifest: { version: '0.2.0-alpha.1' } }, /manifest does not match/],
    [{ manifest: { published: true } }, /manifest does not match/],
    [{ manifest: { installerUrl: 'https://example.com/Setup.exe' } }, /URL or installer hash/],
    [{ installerSha256: '0'.repeat(64) }, /URL or installer hash/]
  ];
  for (const [overrides, pattern] of mutations) {
    assert.throws(() => finalizePublishedManifest(makePublicationFixture(overrides)), pattern);
  }
});
