import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';

const html = await readFile('docs/index.html', 'utf8');
const css = await readFile('docs/site.css', 'utf8');
const js = await readFile('docs/site.js', 'utf8');

for (const required of [
  'Are you the ',
  'id="installerDownload"',
  'id="finderDownload"',
  '© FartClock',
  'id="releaseState"',
  'id="releaseVersion"',
  'id="installerMeta"',
  'id="finderMeta"',
  'id="releaseFaqAnswer"',
  'id="footerReleaseState"',
  'aria-label="Download the FartClock host application"',
  'aria-label="Download FartClock Finder, the discovery-only utility"'
]) {
  assert.ok(html.includes(required), 'Website is missing required content: ' + required);
}

for (const id of [
  'main', 'headline', 'installerDownload', 'finderDownload', 'copyright',
  'releaseState', 'releaseVersion', 'installerMeta', 'finderMeta',
  'releaseFaqAnswer', 'footerReleaseState', 'pageDescription', 'socialDescription'
]) {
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
  if (/\btarget="_blank"/i.test(match[1])) {
    assert.match(match[1], /\brel="[^"]*noopener[^"]*"/i,
      'External links opening a new tab must include rel=noopener');
  }
}

for (const id of ['installerDownload', 'finderDownload']) {
  const element = html.match(new RegExp('<a\\b(?=[^>]*\\bid="' + id + '")[^>]*>', 'i'));
  assert.ok(element, 'Missing download anchor: ' + id);
  assert.match(element[0], /aria-disabled="true"/i, id + ' must start disabled');
  assert.match(element[0], /tabindex="-1"/i, id + ' must not be keyboard-activatable before release');
  assert.doesNotMatch(element[0], /\bhref=/i, id + ' must not have a fake clickable destination before release');
}

assert.match(html, /<meta name="viewport"/i, 'A responsive viewport declaration is required');
assert.match(html, /<meta property="og:title"/i, 'Open Graph title metadata is required');
assert.match(html, /<meta[^>]*property="og:description"/i, 'Open Graph description metadata is required');
assert.match(html, /<link rel="icon"/i, 'A favicon declaration is required');
assert.match(html, /<script defer src="site\.js"><\/script>/i, 'The page must load the external release/hover script');
assert.match(html, /<link rel="stylesheet" href="site\.css">/i, 'The page must load the external stylesheet');
assert.match(html, /aria-live="polite"/i, 'Release status needs a screen-reader live region');

const csp = html.match(/<meta http-equiv="Content-Security-Policy" content="([^"]+)"/i)?.[1] || '';
for (const directive of [
  "default-src 'self'", "script-src 'self'", "style-src 'self'", "img-src 'self'",
  'connect-src https://api.github.com', "base-uri 'none'", "object-src 'none'", "form-action 'none'"
]) {
  assert.ok(csp.includes(directive), 'The website CSP is missing required directive: ' + directive);
}
for (const match of html.matchAll(/<script\b([^>]*)>/gi)) {
  assert.match(match[1], /\bsrc=/i, 'The website must not add inline scripts under its self-only script policy');
}
assert.doesNotMatch(html, /\bstyle=/i, 'The website must not add inline style attributes under its self-only style policy');

assert.match(css, /color-scheme:\s*light/i, 'The landing page must use a light colour scheme');
assert.match(css, /background:\s*#ffffff/i, 'The landing page background must be white');
assert.match(css, /font-family:\s*Arial, Helvetica, sans-serif/i, 'Main text must use Arial');
assert.match(css, /font-size:\s*100px/i, 'Main text must use a 100px desktop base size');
assert.match(css, /font-size:\s*1\.2em/i, 'Download words must be 120px relative to 100px main text');
assert.match(css, /font-family:\s*"Arial Narrow"/i, 'The footer must use Arial Narrow');
assert.match(css, /font-size:\s*28px/i, 'Footer type size must match the reference');
assert.match(css, /\.download-word\s*\{[^}]*color:\s*#ff0000/is, 'Download words must be red');
assert.match(css, /\.site-footer\s*\{[^}]*border-top:\s*1px solid/is, 'Footer must have the thin full-width top rule');
assert.match(css, /\.glyph\s*\{[^}]*transition:\s*font-weight/is, 'Glyph weights must transition smoothly');
assert.match(css, /@media\s*\(max-width:/i, 'Responsive type/layout rules are required');
assert.match(css, /:focus-visible/, 'Enabled download links need visible keyboard focus');
assert.match(css, /prefers-reduced-motion/, 'Reduced-motion preference must be respected');
assert.match(js, /distance === 0\s*\? 700/, 'Hovered character must receive the strongest weight');
assert.match(js, /distance <= 2\s*\? 600/, 'Two neighbouring characters must receive the second weight');
assert.match(js, /distance <= 5\s*\? 500/, 'The following three characters must receive the third weight');
assert.match(js, /pointerleave/, 'Hover weights must reset when the pointer leaves the text');
assert.match(js, /focusin/, 'Keyboard focus must activate the same text-weight feedback');
assert.doesNotMatch(css, /animation\s*:/i, 'The minimal landing page must not add decorative animations');

for (const assetName of ['FartClock-Setup.exe', 'FartClock-Finder.zip', 'SHA256SUMS.txt']) {
  assert.ok(js.includes(assetName), 'Release loader is missing required asset: ' + assetName);
}
assert.ok(!js.includes('FartClock-Finder.exe'), 'Website must link to the separate Finder ZIP, not a raw executable fallback');
assert.match(js, /remote dashboard control is unavailable/i,
  'Release copy must retain the host-only alpha limitation');
assert.match(js, /checksums/i, 'Release activation must require the published checksums');

for (const channel of ['stable', 'preview']) {
  const manifest = JSON.parse(await readFile('docs/updates/' + channel + '.json', 'utf8'));
  assert.equal(manifest.channel, channel, channel + ' manifest has the wrong channel');
  assert.equal(typeof manifest.published, 'boolean', channel + ' manifest must declare publication state');
  assert.match(manifest.version, /^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:-[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?$/,
    channel + ' manifest version must be SemVer');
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
  assert.ok(url.pathname.startsWith('/blobbyofficial/fartclock/releases/download/v' + manifest.version + '/'),
    channel + ' manifest URL must point to this exact repository and version');
  assert.ok(Number.isFinite(Date.parse(manifest.publishedAt)), channel + ' manifest must have a valid publication timestamp');
  if (channel === 'stable') assert.ok(!manifest.version.includes('-'), 'Stable manifest cannot use a prerelease version');
  if (channel === 'preview') assert.ok(manifest.version.includes('-'), 'Preview manifest must use a prerelease version');
}

console.log('Minimal homepage structure, typography, hover effect, disabled download state and update manifests verified.');
