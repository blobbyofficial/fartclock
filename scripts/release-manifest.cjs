'use strict';

const crypto = require('node:crypto');
const fs = require('node:fs');
const path = require('node:path');

const SEMVER_PATTERN = /^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:-([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?$/;
const SHA256_PATTERN = /^[a-f0-9]{64}$/;
const REPOSITORY_PATTERN = /^[A-Za-z0-9_.-]+\/[A-Za-z0-9_.-]+$/;

function assert(condition, message) {
  if (!condition) throw new Error(message);
}

function validateVersion(version, channel) {
  assert(typeof version === 'string' && SEMVER_PATTERN.test(version),
    'Version must be valid SemVer without a leading v or build metadata.');
  assert(channel === 'preview' || channel === 'stable',
    'Channel must be either preview or stable.');

  const match = version.match(SEMVER_PATTERN);
  if (match[4]) {
    assert(!match[4].split('.').some((identifier) => /^0[0-9]+$/.test(identifier)),
      'Numeric prerelease identifiers must not contain leading zeroes.');
  }
  if (channel === 'preview') {
    assert(Boolean(match[4]), 'Preview releases must use a prerelease SemVer suffix.');
  } else {
    assert(!match[4], 'Stable releases cannot use a prerelease SemVer suffix.');
  }
}

function expectedInstallerUrl(repository, version) {
  assert(typeof repository === 'string' && REPOSITORY_PATTERN.test(repository),
    'Repository must be an owner/name pair.');
  return 'https://github.com/' + repository + '/releases/download/v' + version + '/FartClock-Setup.exe';
}

function validateManifestFields(manifest, options, expectedPublished) {
  assert(manifest && typeof manifest === 'object' && !Array.isArray(manifest),
    'Manifest must be a JSON object.');
  const { repository, channel } = options;

  assert(manifest.published === expectedPublished,
    expectedPublished
      ? 'Published manifest must declare published=true.'
      : 'Manifest candidate must declare published=false.');
  assert(manifest.channel === channel, 'Manifest channel does not match the requested channel.');
  validateVersion(manifest.version, channel);
  assert(manifest.installerUrl === expectedInstallerUrl(repository, manifest.version),
    'Manifest installer URL must match the exact repository, tag and Setup filename.');
  assert(typeof manifest.sha256 === 'string' && SHA256_PATTERN.test(manifest.sha256),
    'Manifest SHA-256 must be 64 lowercase hexadecimal characters.');
  assert(typeof manifest.notes === 'string' && manifest.notes.trim().length > 0,
    'Manifest release notes must be a non-empty string.');
  assert(typeof manifest.publishedAt === 'string', 'Manifest publication time must be a string.');

  if (expectedPublished) {
    const timestamp = new Date(manifest.publishedAt);
    assert(Number.isFinite(timestamp.getTime()) && timestamp.toISOString() === manifest.publishedAt,
      'Manifest publication time must be a valid canonical ISO 8601 timestamp.');
  } else {
    assert(manifest.publishedAt === '',
      'An unpublished manifest candidate must not claim a publication timestamp.');
  }

  return manifest;
}

function validateManifestCandidate(manifest, options = {}) {
  return validateManifestFields(manifest, options, false);
}

function validatePublishedManifest(manifest, options = {}) {
  return validateManifestFields(manifest, options, true);
}

function createReleaseManifest(options) {
  const { version, channel, repository, installerPath } = options;
  validateVersion(version, channel);
  const installerUrl = expectedInstallerUrl(repository, version);
  assert(typeof installerPath === 'string' && installerPath.length > 0,
    'Installer path is required.');

  const installer = fs.readFileSync(installerPath);
  assert(installer.length > 0, 'Installer file must not be empty.');
  const manifest = {
    version,
    channel,
    published: false,
    installerUrl,
    sha256: crypto.createHash('sha256').update(installer).digest('hex'),
    notes: 'FartClock ' + version + '. See the GitHub release notes for details.',
    publishedAt: ''
  };

  return validateManifestCandidate(manifest, { repository, channel });
}

function parseArguments(argv) {
  const values = new Map();
  for (let index = 0; index < argv.length; index += 1) {
    const key = argv[index];
    assert(key.startsWith('--'), 'Unexpected argument: ' + key);
    assert(index + 1 < argv.length && !argv[index + 1].startsWith('--'),
      'Missing value for ' + key + '.');
    assert(!values.has(key), 'Argument ' + key + ' was provided more than once.');
    values.set(key, argv[index + 1]);
    index += 1;
  }
  return values;
}

function runCli(argv) {
  const [command, ...rest] = argv;
  assert(command === 'create' || command === 'validate-candidate',
    'Usage: release-manifest.cjs create|validate-candidate --option value ...');
  const args = parseArguments(rest);
  const repository = args.get('--repository');
  const channel = args.get('--channel');

  if (command === 'create') {
    for (const key of ['--version', '--repository', '--channel', '--installer', '--output']) {
      assert(args.has(key), 'Missing required argument ' + key + '.');
    }
    const manifest = createReleaseManifest({
      version: args.get('--version'),
      repository,
      channel,
      installerPath: args.get('--installer')
    });
    const output = args.get('--output');
    fs.mkdirSync(path.dirname(path.resolve(output)), { recursive: true });
    fs.writeFileSync(output, JSON.stringify(manifest, null, 2) + '\n', { encoding: 'utf8', flag: 'wx' });
    process.stdout.write('Created and validated unpublished ' + channel + ' manifest candidate.\n');
    return;
  }

  for (const key of ['--manifest', '--repository', '--channel']) {
    assert(args.has(key), 'Missing required argument ' + key + '.');
  }
  const manifest = JSON.parse(fs.readFileSync(args.get('--manifest'), 'utf8'));
  validateManifestCandidate(manifest, { repository, channel });
  process.stdout.write('Validated unpublished ' + channel + ' manifest candidate.\n');
}

if (require.main === module) {
  try {
    runCli(process.argv.slice(2));
  } catch (error) {
    process.stderr.write('Release manifest validation failed: ' + error.message + '\n');
    process.exitCode = 1;
  }
}

module.exports = {
  createReleaseManifest,
  validateManifestCandidate,
  validatePublishedManifest,
  validateVersion
};
