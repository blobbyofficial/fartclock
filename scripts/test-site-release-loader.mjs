import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import test from 'node:test';
import vm from 'node:vm';

const source = await readFile('docs/site.js', 'utf8');

function createElement() {
  const attributes = new Map();
  const classes = new Set();
  return {
    textContent: '',
    content: '',
    href: '',
    attributes,
    classList: {
      add(value) { classes.add(value); },
      remove(value) { classes.delete(value); },
      contains(value) { return classes.has(value); }
    },
    setAttribute(name, value) { attributes.set(name, String(value)); },
    getAttribute(name) { return attributes.get(name) ?? null; },
    removeAttribute(name) {
      attributes.delete(name);
      if (name === 'href') this.href = '';
    }
  };
}

async function runSite(releases, fetchError = null) {
  let fetchOptions = null;
  const elements = Object.fromEntries([
    'installerDownload', 'finderDownload', 'checksumsDownload',
    'installerMeta', 'finderMeta', 'releaseState', 'releaseVersion',
    'pageDescription', 'socialDescription', 'releaseFaqAnswer', 'footerReleaseState'
  ].map((id) => [id, createElement()]));

  const context = {
    document: { getElementById(id) { return elements[id] ?? null; } },
    URL,
    Number,
    console: { warn() {} },
    fetch: async (_url, options) => {
      fetchOptions = options;
      if (fetchError) throw fetchError;
      return { ok: true, async json() { return releases; } };
    }
  };

  vm.runInNewContext(source, context, { filename: 'docs/site.js' });
  await new Promise((resolve) => setImmediate(resolve));
  elements.fetchOptions = fetchOptions;
  return elements;
}

function assertHostOnlyAlphaCopy(elements, label) {
  const copy = [
    elements.pageDescription.content,
    elements.socialDescription.content,
    elements.releaseFaqAnswer.textContent,
    elements.footerReleaseState.textContent
  ].join(' ');
  assert.match(copy, /host-only/i, label + ' copy must retain the host-only alpha scope');
  assert.match(copy, /Finder is discovery-only|Finder discovery-only/i,
    label + ' copy must explain Finder is discovery-only');
  assert.match(copy, /remote (?:dashboard )?control (?:is )?(?:unavailable|not available|not part|does not include)/i,
    label + ' copy must say remote control is unavailable');
}

function makeRelease(overrides = {}) {
  const tag = 'v0.1.0-alpha.1';
  const base = 'https://github.com/blobbyofficial/fartclock/releases/download/' + tag + '/';
  return {
    draft: false,
    prerelease: true,
    tag_name: tag,
    assets: [
      { name: 'FartClock-Setup.exe', browser_download_url: base + 'FartClock-Setup.exe', size: 1024 * 2 },
      { name: 'FartClock-Finder.zip', browser_download_url: base + 'FartClock-Finder.zip', size: 1024 },
      { name: 'SHA256SUMS.txt', browser_download_url: base + 'SHA256SUMS.txt', size: 160 }
    ],
    ...overrides
  };
}

test('uses browser-managed HTTP caching for the GitHub release feed', async () => {
  const elements = await runSite([]);
  assert.equal(elements.fetchOptions.cache, undefined,
    'The release loader should not disable browser caching on each page visit.');
  assert.equal(elements.fetchOptions.headers.Accept, 'application/vnd.github+json');
});

test('keeps all downloads disabled when there is no public release', async () => {
  const elements = await runSite([]);
  for (const id of ['installerDownload', 'finderDownload', 'checksumsDownload']) {
    assert.equal(elements[id].getAttribute('aria-disabled'), 'true');
    assert.equal(elements[id].href, '');
    assert.equal(elements[id].classList.contains('disabled'), true);
  }
  assert.equal(elements.releaseState.textContent, 'No public downloads available');
  assert.match(elements.releaseFaqAnswer.textContent, /There is no public download release yet/);
  assert.match(elements.footerReleaseState.textContent, /No public download release is available yet/);
  assert.match(elements.pageDescription.content, /no public download release is currently available/i);
  assert.match(elements.socialDescription.content, /no public download release is currently available/i);
  assertHostOnlyAlphaCopy(elements, 'No-release');
});

test('enables only the two separate packages and checksum file from the selected release', async () => {
  const elements = await runSite([makeRelease()]);
  assert.equal(elements.installerDownload.href, 'https://github.com/blobbyofficial/fartclock/releases/download/v0.1.0-alpha.1/FartClock-Setup.exe');
  assert.equal(elements.finderDownload.href, 'https://github.com/blobbyofficial/fartclock/releases/download/v0.1.0-alpha.1/FartClock-Finder.zip');
  assert.equal(elements.checksumsDownload.href, 'https://github.com/blobbyofficial/fartclock/releases/download/v0.1.0-alpha.1/SHA256SUMS.txt');
  assert.equal(elements.installerDownload.getAttribute('aria-disabled'), 'false');
  assert.equal(elements.finderDownload.getAttribute('aria-disabled'), 'false');
  assert.equal(elements.checksumsDownload.getAttribute('aria-disabled'), 'false');
  assert.match(elements.installerMeta.textContent, /2\.0 KB/);
  assert.match(elements.finderMeta.textContent, /1\.0 KB/);
  assert.equal(elements.releaseState.textContent, 'Experimental preview — physical QA outstanding');
  assert.match(elements.releaseVersion.textContent, /physical QA outstanding/);
  assert.match(elements.releaseFaqAnswer.textContent, /Physical Windows.*QA is outstanding/);
  assert.match(elements.footerReleaseState.textContent, /experimental preview alpha.*physical QA outstanding/i);
  assert.match(elements.releaseFaqAnswer.textContent, /v0.1.0-alpha.1 is available as a preview release/);
  assert.match(elements.footerReleaseState.textContent, /v0.1.0-alpha.1 preview release available/);
  assert.match(elements.pageDescription.content, /v0.1.0-alpha.1/);
  assert.match(elements.socialDescription.content, /v0.1.0-alpha.1/);
  assertHostOnlyAlphaCopy(elements, 'Preview-release');
});

test('labels the first preview as an unvalidated experimental alpha', async () => {
  const elements = await runSite([makeRelease()]);
  assert.equal(elements.releaseState.textContent, 'Experimental preview alpha — unvalidated');
  assert.match(elements.releaseVersion.textContent, /physical QA outstanding/);
  assert.match(elements.releaseFaqAnswer.textContent, /Physical Windows.*QA is outstanding/);
  assert.match(elements.footerReleaseState.textContent, /experimental preview alpha.*physical QA outstanding/i);
  assertHostOnlyAlphaCopy(elements, 'Initial preview alpha');
});

test('keeps the QA warning on later previews until a stable release exists', async () => {
  const newer = makeRelease({tag_name: 'v0.2.0-alpha.1'});
  const older = makeRelease();
  const elements = await runSite([newer, older]);
  assert.equal(elements.releaseState.textContent, 'Preview release available');
  assert.match(elements.releaseVersion.textContent, /physical QA outstanding/);
  assert.match(elements.releaseFaqAnswer.textContent, /Physical Windows.*QA is outstanding/);
  assert.match(elements.footerReleaseState.textContent, /experimental preview.*physical QA outstanding/i);
});

test('labels a complete stable release and updates all release copy', async () => {
  const release = makeRelease({ tag_name: 'v1.0.0', prerelease: false });
  release.assets = release.assets.map((asset) => ({
    ...asset,
    browser_download_url: asset.browser_download_url.replace('v0.1.0-alpha.1', 'v1.0.0')
  }));
  const elements = await runSite([release]);
  assert.equal(elements.releaseState.textContent, 'Stable release available');
  assert.doesNotMatch(elements.releaseVersion.textContent, /physical QA outstanding/);
  assert.match(elements.releaseFaqAnswer.textContent, /v1.0.0 is available as a stable release/);
  assert.match(elements.footerReleaseState.textContent, /v1.0.0 stable release available/);
  assert.equal(elements.installerDownload.getAttribute('aria-disabled'), 'false');
  assert.equal(elements.finderDownload.getAttribute('aria-disabled'), 'false');
  assert.equal(elements.checksumsDownload.getAttribute('aria-disabled'), 'false');
  assertHostOnlyAlphaCopy(elements, 'Stable-release');
});

test('fails closed when one required release asset is missing', async () => {
  const release = makeRelease({ assets: makeRelease().assets.slice(0, 2) });
  const elements = await runSite([release]);
  for (const id of ['installerDownload', 'finderDownload', 'checksumsDownload']) {
    assert.equal(elements[id].getAttribute('aria-disabled'), 'true');
    assert.equal(elements[id].href, '');
  }
  assert.equal(elements.releaseState.textContent, 'Release packages are incomplete');
  assert.match(elements.releaseFaqAnswer.textContent, /Downloads remain disabled/);
  assert.match(elements.footerReleaseState.textContent, /packages are incomplete/);
  assertHostOnlyAlphaCopy(elements, 'Incomplete-release');
});

test('rejects assets served from another repository', async () => {
  const release = makeRelease();
  release.assets[1].browser_download_url = 'https://github.com/other/repo/releases/download/v0.1.0-alpha.1/FartClock-Finder.zip';
  const elements = await runSite([release]);
  assert.equal(elements.finderDownload.getAttribute('aria-disabled'), 'true');
  assert.equal(elements.installerDownload.getAttribute('aria-disabled'), 'true');
});

test('rejects assets served from another release tag', async () => {
  const release = makeRelease();
  release.assets[1].browser_download_url = 'https://github.com/blobbyofficial/fartclock/releases/download/v0.2.0-alpha.1/FartClock-Finder.zip';
  const elements = await runSite([release]);
  assert.equal(elements.finderDownload.getAttribute('aria-disabled'), 'true');
  assert.equal(elements.installerDownload.getAttribute('aria-disabled'), 'true');
});
test('rejects a release URL with query parameters', async () => {
  const release = makeRelease();
  release.assets[1].browser_download_url += '?download=1';
  const elements = await runSite([release]);
  assert.equal(elements.finderDownload.getAttribute('aria-disabled'), 'true');
  assert.equal(elements.installerDownload.getAttribute('aria-disabled'), 'true');
});

test('does not fall back to an older complete release when the latest release is incomplete', async () => {
  const latest = makeRelease({
    tag_name: 'v0.2.0-alpha.1',
    assets: makeRelease().assets.slice(0, 2).map((asset) => ({
      ...asset,
      browser_download_url: asset.browser_download_url.replace('v0.1.0-alpha.1', 'v0.2.0-alpha.1')
    }))
  });
  const older = makeRelease();
  const elements = await runSite([latest, older]);
  for (const id of ['installerDownload', 'finderDownload', 'checksumsDownload']) {
    assert.equal(elements[id].getAttribute('aria-disabled'), 'true');
    assert.equal(elements[id].href, '');
  }
  assert.equal(elements.releaseState.textContent, 'Release packages are incomplete');
});


test('ignores draft releases', async () => {
  const draft = makeRelease({ draft: true });
  const elements = await runSite([draft]);
  assert.equal(elements.installerDownload.getAttribute('aria-disabled'), 'true');
  assert.equal(elements.finderDownload.getAttribute('aria-disabled'), 'true');
  assert.equal(elements.releaseState.textContent, 'No public downloads available');
  assert.match(elements.releaseFaqAnswer.textContent, /There is no public download release yet/);
});

test('keeps downloads disabled when the release feed cannot be checked', async () => {
  const elements = await runSite([], new Error('network unavailable'));
  for (const id of ['installerDownload', 'finderDownload', 'checksumsDownload']) {
    assert.equal(elements[id].getAttribute('aria-disabled'), 'true');
    assert.equal(elements[id].href, '');
  }
  assert.equal(elements.releaseState.textContent, 'Release feed unavailable');
  assert.match(elements.releaseFaqAnswer.textContent, /could not be checked/);
  assert.match(elements.footerReleaseState.textContent, /could not be verified/);
  assertHostOnlyAlphaCopy(elements, 'Feed-error');
});
