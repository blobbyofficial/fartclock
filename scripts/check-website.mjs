import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';

const html = await readFile('docs/index.html', 'utf8');
const css = await readFile('docs/site.css', 'utf8');
const js = await readFile('docs/site.js', 'utf8');

assert.match(html, /id="installerMeta">Windows 11 x64 · Setup\.exe<\/p>/,
  'Victim website metadata must match the Windows 11 x64 support policy.');
assert.match(html, /id="finderMeta">Windows 11 x64 · ZIP package<\/p>/,
  'Villain website metadata must match the Windows 11 x64 support policy.');
assert.doesNotMatch(html, /Windows 10 or later/i,
  'The website must not advertise Windows 10 as a supported target.');

for (const text of [
  'Are you the ',
  '>victim</a>',
  '>villain</a>?',
  '© FartClock',
  'Arial Narrow',
  'font-size: clamp(28px, 5.208333vw, 100px)',
  'site.css?v=20261212-10',
  'site.js?v=20261212-10',
  'favicon.ico?v=20261213-1',
  'font-size: 1.2em',
  'Villain is a standalone Windows controller',
  'Download the standalone FartClock Villain controller.',
  'host owner must enable remote control'
]) {
  const source = [html, css, js].join('\n').toLowerCase();
  assert.ok(source.includes(text.toLowerCase()), 'Website is missing required content or styling: ' + text);
}

for (const id of ['siteNav', 'repoLink', 'previewNotice', 'main', 'heroText', 'releaseDetails', 'installerDownload', 'finderDownload', 'footerText', 'releaseState', 'releaseVersion', 'pageDescription', 'socialDescription', 'releaseFaqAnswer', 'footerReleaseState', 'installerMeta', 'finderMeta', 'checksumsDownload']) {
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

for (const match of html.matchAll(/<a\b([^>]*)>/gi)) {
  const attributes = match[1];
  const id = attributes.match(/\bid="([^"]+)"/i)?.[1];
  if (['installerDownload', 'finderDownload', 'checksumsDownload'].includes(id) && /\bhref=/i.test(attributes)) {
    assert.match(attributes, /\baria-disabled="false"|\btabindex="-1"/i,
      'Download anchors must start without an active URL.');
  }
}

for (const id of ['installerDownload', 'finderDownload', 'checksumsDownload']) {
  const element = html.match(new RegExp('<a\\b(?=[^>]*\\bid="' + id + '")[^>]*>', 'i'));
  assert.ok(element, 'Missing download anchor: ' + id);
  assert.match(element[0], /aria-disabled="true"/i, id + ' must start disabled');
  assert.doesNotMatch(element[0], /\bhref=/i, id + ' must not have a fake clickable destination before release');
}

assert.match(html, /<meta name="viewport"/i, 'A responsive viewport declaration is required');
assert.match(html, /id="releaseDetails"[^>]*\bhidden\b/i, 'Release metadata must remain hidden even if stylesheets are stale.');
assert.match(html, /id="installerDownload"[^>]*aria-disabled="true"[^>]*tabindex="-1"/i, 'Unavailable host download must be inert and not keyboard-focusable.');
assert.match(html, /id="finderDownload"[^>]*aria-disabled="true"[^>]*tabindex="-1"/i, 'Unavailable control-panel download must be inert and not keyboard-focusable.');

assert.match(html, /id="previewNotice"[^>]*hidden/, 'The preview validation disclosure must start hidden until a preview release is listed');
assert.ok(html.includes('This is not a validated release.'), 'Preview copy must disclose that a preview is not validated');
assert.ok(
  js.includes('const validationOutstanding = release.prerelease &&') &&
    js.includes('!publicReleases.some((item) => !item.prerelease)'),
  'Preview releases must stay unvalidated until a stable release exists'
);
assert.ok(js.includes('setPreviewNotice(validationOutstanding, tag)'), 'The notice must follow the selected release state');
assert.ok(
  css.includes('.preview-notice {') && css.includes('bottom: 48px;') && css.includes('bottom: 44px;'),
  'Preview notice must clear both desktop and mobile footers'
);
assert.ok(css.includes('.character-space::after') && css.includes('font-weight: 400 !important'), 'Whitespace must never receive visible emphasis');
assert.equal([...html.matchAll(/<nav\b/gi)].length, 1,
  'The page must contain exactly one minimal navigation element.');
assert.match(html, /<nav class="site-nav" id="siteNav" aria-label="Site navigation">/i,
  'A single top-right navigation element is required.');
assert.match(html, /id="repoLink"[\s\S]*?href="https:\/\/github\.com\/blobbyofficial\/fartclock"/i,
  'The repo link must point to the official FartClock GitHub repository.');
assert.match(html, /id="repoLink"[\s\S]*?target="_blank"[\s\S]*?rel="noopener noreferrer"/i,
  'The external repository link must open safely in a new tab.');
assert.match(css, /\.site-nav[\s\S]*?font-family:\s*"Arial Narrow"/i,
  'The repo link must use Arial Narrow.');
assert.ok(js.includes("installCharacterHover(byId('siteNav'))"),
  'The repo link must use the shared character hover behaviour.');
assert.doesNotMatch(html, /<header\b|<section\b|role-card/i,
  'The landing page must not add extra sections or cards.');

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
assert.ok(html.includes('<link rel="icon" href="favicon.ico?v=20261213-1" type="image/x-icon">'), 'The website must use the supplied ICO favicon.');
assert.match(css, /@media\s*\(max-width:/, 'Mobile typography styles are required');
assert.match(css, /:focus-visible/, 'Visible keyboard focus styles are required');
assert.match(css, /prefers-reduced-motion/, 'Reduced-motion preference must be respected');
assert.ok(css.includes('.character.weight-3::after') && css.includes('font-weight: 700;'), 'The strongest hover level must use actual bold font weight.');
assert.ok(css.includes('opacity: 0.72;') && css.includes('opacity: 0.45;'), 'The two surrounding hover levels must fade progressively.');
assert.match(js, /distance <= 2 \? 2 : distance <= 5 \? 1/, 'The hover effect must taper across two and then three neighbouring characters.');
assert.match(js, /character-space/, 'Whitespace must remain a hover target in the character sequence.');
assert.match(js, /level > 0 && !character\.classList\.contains\('character-space'\)/,
  'Whitespace must remain indexed but must never receive an emphasis class.');
assert.ok(css.includes('height: 100vh;') && css.includes('height: 100svh;'), 'The main area must use the full viewport height for vertical centring.');
assert.match(js, /Villain requires certificate-pinned HTTPS/i,
  'Release announcements must describe the secure standalone controller.');
assert.doesNotMatch(css, /animation\s*:/i, 'Public site should not add decorative CSS animations.');

for (const assetName of ['FartClock-Setup.exe', 'FartClock-Villain.zip', 'SHA256SUMS.txt']) {
  assert.ok(js.includes(assetName), 'Release loader is missing required asset: ' + assetName);
}
assert.ok(!js.includes('FartClock-Finder.exe'), 'Website must link to the separate Villain ZIP, not a raw executable fallback');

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

assert.ok(js.includes("installCharacterHover(byId('main'))"), 'The entire main text must receive the hover effect.');
assert.ok(js.includes("word-hovered"), 'Red download labels must use whole-word hover emphasis.');
assert.ok(css.includes('.download-link.word-hovered .character'), 'Whole-word emphasis must be isolated to the hovered download label.');
assert.ok(css.includes('height: 38px;') && css.includes('line-height: 36px;'), 'The copyright footer must have enough height for its text.');
assert.doesNotMatch(css, /\.character\.weight-[123]\s*\{[^}]*font-weight/i, 'Hover emphasis must not change font metrics.');
console.log('Website layout, stable hover, whole-word download hover and update manifests verified.');
