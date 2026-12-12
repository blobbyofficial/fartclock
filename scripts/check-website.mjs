import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';

const html = await readFile('docs/index.html', 'utf8');
const css = await readFile('docs/site.css', 'utf8');
const js = await readFile('docs/site.js', 'utf8');

for (const text of [
  'Are you the <span>victim</span>',
  'Victim — FartClock Setup',
  'Villain — FartClock Finder',
  'Checking official releases',
  'the first alpha is host-only',
  'The first preview may be published as an explicitly unvalidated alpha',
  'Finder is discovery-only and does not enable remote dashboard control',
  'remote-control endpoints must be disabled and fail closed',
  'blocks dashboard pages, assets and controller API access from other devices',
  'Extract the complete ZIP; keep <code>assets/icon.ico</code> beside the executable',
  'Extract the entire ZIP into one folder'
]) {
  assert.ok(html.toLowerCase().includes(text.toLowerCase()), 'Website is missing required copy: ' + text);
}

for (const id of ['main', 'roles', 'how-it-works', 'safety', 'faq', 'installerDownload', 'finderDownload', 'checksumsDownload', 'releaseState', 'releaseVersion', 'pageDescription', 'socialDescription', 'releaseFaqAnswer', 'footerReleaseState']) {
  assert.match(html, new RegExp('id="' + id + '"'), 'Website is missing element id: ' + id);
}

const ids = [...html.matchAll(/\bid="([^"]+)"/g)].map((match) => match[1]);
assert.equal(new Set(ids).size, ids.length, 'Website element IDs must be unique');

for (const match of html.matchAll(/\bhref="#([^"]+)"/g)) {
  assert.ok(ids.includes(match[1]), 'Broken in-page link: #' + match[1]);
}

for (const match of html.matchAll(/\b(?:href|src)="([^"]+)"/gi)) {
  const reference = match[1];
  if (/^(?:[a-z][a-z\d+.-]*:|\/\/|#)/i.test(reference)) continue;
  const localPath = reference.split(/[?#]/, 1)[0];
  assert.ok(localPath && !localPath.startsWith('/') && !localPath.split('/').includes('..'),
    'Local site asset path must remain inside docs/: ' + reference);
  const asset = await readFile('docs/' + localPath);
  assert.ok(asset.length > 0, 'Local site asset must not be empty: ' + reference);
}

for (const match of html.matchAll(/<img\b([^>]*)>/gi)) {
  assert.match(match[1], /\balt="/i, 'Every image must declare alt text (empty is valid for decorative images)');
}

for (const match of html.matchAll(/<a\b([^>]*)>/gi)) {
  const attributes = match[1];
  if (/\btarget="_blank"/i.test(attributes)) {
    assert.match(attributes, /\brel="[^"]*noopener[^"]*"/i, 'External links opening a new tab must include rel=noopener');
  }
}

for (const id of ['installerDownload', 'finderDownload', 'checksumsDownload']) {
  const element = html.match(new RegExp('<a\\b(?=[^>]*\\bid="' + id + '")[^>]*>', 'i'));
  assert.ok(element, 'Missing download anchor: ' + id);
  assert.match(element[0], /aria-disabled="true"/i, id + ' must start disabled');
  assert.doesNotMatch(element[0], /\bhref=/i, id + ' must not have a fake clickable destination before release');
}

assert.match(html, /<meta name="viewport"/i, 'A responsive viewport declaration is required');
assert.doesNotMatch(html, /Host-approved pairing and controller authentication are still release blockers/i,
  'Website must not present remote pairing as a first-alpha requirement after the owner deferred remote control');
assert.match(js, /Experimental preview — physical QA outstanding/, 'The website must visibly label the initial alpha as unvalidated');
assert.match(js, /!publicReleases\.some\(\(item\) => !item\.prerelease\)/, 'The unvalidated warning must only apply while the initial release is the only public release');
assert.match(js, /Physical Windows, audio\/tray\/session, installer and second-device discovery QA is outstanding/, 'Preview copy must disclose post-publication QA until a stable release exists');
assert.match(js, /remote dashboard control is unavailable/i,
  'Every release state must retain the host-only alpha limitation in dynamic release copy');
const csp = html.match(/<meta http-equiv="Content-Security-Policy" content="([^"]+)"/i)?.[1] || '';
for (const directive of ["default-src 'self'", "script-src 'self'", "style-src 'self'", "img-src 'self'", 'connect-src https://api.github.com', "base-uri 'none'", "object-src 'none'", "form-action 'none'"]) {
  assert.ok(csp.includes(directive), 'The website CSP is missing required directive: ' + directive);
}
for (const match of html.matchAll(/<script\b([^>]*)>/gi)) {
  assert.match(match[1], /\bsrc=/i, 'The website must not add inline scripts under its self-only script policy');
}
assert.doesNotMatch(html, /\bstyle=/i, 'The website must not add inline style attributes under its self-only style policy');
assert.match(html, /<meta property="og:title"/i, 'Open Graph title metadata is required');
assert.match(html, /<meta[^>]*property="og:description"/i, 'Open Graph description metadata is required');
assert.doesNotMatch(html.match(/<meta id="pageDescription"[^>]+>/i)?.[0] || '', /no public alpha|no public download release/i, 'Static meta description must not become stale after a release');
assert.doesNotMatch(html.match(/<meta id="socialDescription"[^>]+>/i)?.[0] || '', /no public alpha|no public download release/i, 'Static social description must not become stale after a release');
assert.doesNotMatch(html.match(/<p id="releaseFaqAnswer"[^>]*>[\s\S]*?<\/p>/i)?.[0] || '', /no public alpha|no public download release yet/i, 'FAQ release copy must not hard-code the no-release state');
assert.doesNotMatch(html.match(/<p id="footerReleaseState"[^>]*>[\s\S]*?<\/p>/i)?.[0] || '', /no public alpha|no public download release/i, 'Footer release copy must not hard-code the no-release state');
assert.match(html, /<link rel="icon"/i, 'A favicon declaration is required');
assert.match(css, /@media\s*\(max-width:/, 'Mobile layout styles are required');
assert.match(css, /:focus-visible/, 'Visible keyboard focus styles are required');
assert.match(css, /prefers-reduced-motion/, 'Reduced-motion preference must be respected');
assert.ok(!/animation\s*:/i.test(css), 'Public site should not add decorative CSS animations');

for (const assetName of ['FartClock-Setup.exe', 'FartClock-Finder.zip', 'SHA256SUMS.txt']) {
  assert.ok(js.includes(assetName), 'Release loader is missing required asset: ' + assetName);
}
assert.ok(!js.includes('FartClock-Finder.exe'), 'Website must link to the separate Finder ZIP, not a raw executable fallback');

for (const channel of ['stable', 'preview']) {
  const manifest = JSON.parse(await readFile('docs/updates/' + channel + '.json', 'utf8'));
  assert.equal(manifest.channel, channel, channel + ' manifest has the wrong channel');
  assert.equal(typeof manifest.published, 'boolean', channel + ' manifest must declare publication state');
  assert.match(manifest.version, /^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:-[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?$/, channel + ' manifest version must be SemVer');
  assert.equal(typeof manifest.installerUrl, 'string');
  assert.equal(typeof manifest.sha256, 'string');
  assert.equal(typeof manifest.notes, 'string');
  assert.equal(typeof manifest.publishedAt, 'string');

  if (!manifest.published) {
    assert.equal(manifest.installerUrl, '', channel + ' unpublished manifest must not contain a download URL');
    assert.equal(manifest.sha256, '', channel + ' unpublished manifest must not contain a checksum');
    assert.equal(manifest.publishedAt, '', channel + ' unpublished manifest must not claim a publication date');
    continue;
  }

  assert.match(manifest.sha256, /^[a-f0-9]{64}$/i, channel + ' manifest must contain a SHA-256 digest');
  const url = new URL(manifest.installerUrl);
  assert.equal(url.protocol, 'https:', channel + ' installer URL must use HTTPS');
  assert.equal(url.hostname, 'github.com', channel + ' installer URL must use GitHub release infrastructure');
  assert.ok(url.pathname.endsWith('/FartClock-Setup.exe'), channel + ' manifest must target the Setup installer');
  assert.ok(url.pathname.startsWith('/blobbyofficial/fartclock/releases/download/v' + manifest.version + '/'), channel + ' manifest URL must point to this exact repository and version');
  assert.ok(Number.isFinite(Date.parse(manifest.publishedAt)), channel + ' manifest must have a valid publication timestamp');
  if (channel === 'stable') assert.ok(!manifest.version.includes('-'), 'Stable manifest cannot use a prerelease version');
  if (channel === 'preview') assert.ok(manifest.version.includes('-'), 'Preview manifest must use a prerelease version');
}

console.log('Website links, disabled release state, accessibility hooks and update manifests verified.');
