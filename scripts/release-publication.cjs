'use strict';

const { validatePublishedManifest, validateVersion } = require('./release-manifest.cjs');

function assert(condition, message) {
  if (!condition) throw new Error(message);
}

function finalizePublishedManifest(options) {
  const { release, manifest, version, channel, repository, installerSha256, assetSizes } = options ?? {};
  validateVersion(version, channel);
  assert(typeof repository === 'string' && /^[A-Za-z0-9_.-]+\/[A-Za-z0-9_.-]+$/.test(repository),
    'Repository must be an owner/name pair.');
  assert(release && typeof release === 'object' && !Array.isArray(release),
    'GitHub release response must be an object.');

  const tag = 'v' + version;
  assert(release.tag_name === tag && release.draft === false,
    'The uploaded GitHub release must match the requested published tag.');
  assert(release.prerelease === (channel === 'preview'),
    'The GitHub release prerelease flag must match the requested update channel.');

  const sizes = assetSizes ?? {};
  const expectedAssets = new Map([
    ['FartClock-Setup.exe', {
      url: 'https://github.com/' + repository + '/releases/download/' + tag + '/FartClock-Setup.exe',
      size: sizes.installer
    }],
    ['FartClock-Villain.zip', {
      url: 'https://github.com/' + repository + '/releases/download/' + tag + '/FartClock-Villain.zip',
      size: sizes.villain
    }],
    ['SHA256SUMS.txt', {
      url: 'https://github.com/' + repository + '/releases/download/' + tag + '/SHA256SUMS.txt',
      size: sizes.checksums
    }]
  ]);
  for (const [name, expected] of expectedAssets) {
    assert(Number.isSafeInteger(expected.size) && expected.size > 0,
      'Expected package size must be a positive integer for ' + name + '.');
  }

  const uploadedAssets = Array.isArray(release.assets) ? release.assets : [];
  assert(uploadedAssets.length === expectedAssets.size,
    'The GitHub release must contain exactly Setup.exe, Villain.zip and SHA256SUMS.txt.');
  for (const [name, expected] of expectedAssets) {
    const matches = uploadedAssets.filter((asset) => asset && asset.name === name);
    assert(matches.length === 1 && matches[0].state === 'uploaded' &&
      matches[0].browser_download_url === expected.url && matches[0].size === expected.size,
    'GitHub release asset is missing or mismatched: ' + name);
  }

  assert(manifest && typeof manifest === 'object' && !Array.isArray(manifest),
    'Generated updater manifest must be an object.');
  assert(manifest.version === version && manifest.channel === channel && manifest.published === false,
    'Generated updater manifest does not match the requested unpublished release candidate.');
  const installerUrl = expectedAssets.get('FartClock-Setup.exe').url;
  assert(manifest.installerUrl === installerUrl && manifest.sha256 === installerSha256,
    'Generated updater manifest URL or installer hash does not match the built package.');

  const publishedAt = Date.parse(release.published_at || '');
  assert(Number.isFinite(publishedAt), 'GitHub release does not have a valid publication timestamp.');
  const publishedManifest = {
    ...manifest,
    published: true,
    publishedAt: new Date(publishedAt).toISOString()
  };
  validatePublishedManifest(publishedManifest, { repository, channel });
  return publishedManifest;
}

module.exports = { finalizePublishedManifest };
