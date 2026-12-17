'use strict';

const fs = require('node:fs');
const path = require('node:path');

const VERSION_PATTERN = /^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:-([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?$/;

function validateReleaseNoteInputs({ version, channel, validation }) {
  if (typeof version !== 'string' || !VERSION_PATTERN.test(version)) {
    throw new Error('Version must be valid SemVer without a leading v.');
  }

  const match = version.match(VERSION_PATTERN);
  if (match[4] && match[4].split('.').some((identifier) => /^0[0-9]+$/.test(identifier))) {
    throw new Error('Numeric prerelease identifiers must not contain leading zeroes.');
  }

  if (channel !== 'preview' && channel !== 'stable') {
    throw new Error('Channel must be preview or stable.');
  }
  if (validation !== 'WINDOWS-TESTED' && validation !== 'ALPHA-TESTING-DEFERRED') {
    throw new Error('Validation must be WINDOWS-TESTED or ALPHA-TESTING-DEFERRED.');
  }
  if (channel === 'preview' && !match[4]) {
    throw new Error('Preview releases must use a prerelease SemVer suffix.');
  }
  if (channel === 'stable' && match[4]) {
    throw new Error('Stable releases cannot use a prerelease SemVer suffix.');
  }
  if (channel === 'stable' && validation !== 'WINDOWS-TESTED') {
    throw new Error('Stable releases require the WINDOWS-TESTED acknowledgement.');
  }
  if (validation === 'ALPHA-TESTING-DEFERRED' && channel !== 'preview') {
    throw new Error('ALPHA-TESTING-DEFERRED is only valid for a preview release.');
  }
  if (validation === 'ALPHA-TESTING-DEFERRED' && match[4].split('.')[0] !== 'alpha') {
    throw new Error('ALPHA-TESTING-DEFERRED requires an alpha prerelease version, such as 0.1.0-alpha.1.');
  }
}

function buildReleaseNotes({ version, channel, validation }) {
  validateReleaseNoteInputs({ version, channel, validation });

  const packageList = [
    '- **FartClock-Setup.exe** — Windows host installer.',
    '- **FartClock-Villain.zip** — standalone Windows controller application.',
    '- **SHA256SUMS.txt** — SHA-256 checksums for both downloads.'
  ].join('\n');

  if (channel === 'preview') {
    const validationStatus = validation === 'ALPHA-TESTING-DEFERRED'
      ? [
          '**Validation status: experimental and not yet physically validated.**',
          '',
          'This is the repository’s initial preview-alpha sequence. The owner-approved ALPHA-TESTING-DEFERRED acknowledgement permits this first preview to be published before physical/manual QA; it does not mean that QA has passed.',
          '',
          'Physical Windows runtime, actual audio-device and tray/session behaviour, second-device discovery, and clean-machine installer testing remain outstanding. These checks must be completed, and any critical defects fixed, before a stable release.'
        ].join('\n')
      : [
          '**Validation status: preview channel.**',
          '',
          'The release workflow received the WINDOWS-TESTED acknowledgement for this preview. This remains a prerelease and is not a stable release.'
        ].join('\n');

    return [
      '# FartClock v' + version + ' — Experimental preview',
      '',
      '**EXPERIMENTAL PREVIEW — NOT A VALIDATED STABLE RELEASE**',
      '',
      'This build is an experimental preview of FartClock. Expect defects and do not treat hosted CI or installer smoke tests as proof of physical Windows behaviour.',
      '',
      '## Supported scope',
      '',
      '- Windows host application with a local dashboard on the same computer.',
      '- Villain is a separate controller app. It connects only through certificate-pinned HTTPS after matching the pairing code and explicit host approval.',
      '- The host dashboard remains local to the host computer. Remote control is available only through the standalone Villain app after the host owner enables it, verifies the pairing code and approves the device.',
      '',
      '## Validation status',
      '',
      validationStatus,
      '',
      '## Included downloads',
      '',
      packageList,
      '',
      'Review the repository README and SECURITY policy for the current scope and limitations.'
    ].join('\n') + '\n';
  }

  return [
    '# FartClock v' + version + ' — Stable release',
    '',
    'This is a stable-channel release. The release workflow requires the owner to provide the WINDOWS-TESTED acknowledgement before publication.',
    '',
    'The host dashboard remains local to the host computer. Remote control is available only through the standalone Villain app after verified HTTPS pairing and explicit host approval.',
    '',
    '## Included downloads',
    '',
    packageList,
    '',
    'Review the repository README and SECURITY policy for supported behaviour, known limitations and safety information.'
  ].join('\n') + '\n';
}

function parseArguments(argv) {
  const values = new Map();
  const allowed = new Set(['--version', '--channel', '--validation', '--output']);

  for (let index = 0; index < argv.length; index += 1) {
    const key = argv[index];
    if (!allowed.has(key)) throw new Error('Unknown argument: ' + key);
    if (values.has(key)) throw new Error('Duplicate argument: ' + key);
    const value = argv[index + 1];
    if (!value || value.startsWith('--')) throw new Error('Missing value for ' + key);
    values.set(key, value);
    index += 1;
  }

  for (const key of allowed) {
    if (!values.has(key)) throw new Error('Required argument is missing: ' + key);
  }

  return {
    version: values.get('--version'),
    channel: values.get('--channel'),
    validation: values.get('--validation'),
    output: values.get('--output')
  };
}

function main(argv) {
  const options = parseArguments(argv);
  const notes = buildReleaseNotes(options);
  const output = path.resolve(options.output);
  fs.mkdirSync(path.dirname(output), { recursive: true });
  fs.writeFileSync(output, notes, 'utf8');
  process.stdout.write('Generated channel-specific FartClock release notes: ' + output + '\n');
}

if (require.main === module) {
  try {
    main(process.argv.slice(2));
  } catch (error) {
    process.stderr.write((error && error.message ? error.message : String(error)) + '\n');
    process.exitCode = 1;
  }
}

module.exports = {
  buildReleaseNotes,
  validateReleaseNoteInputs
};
