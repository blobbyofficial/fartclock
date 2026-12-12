import assert from 'node:assert/strict';
import { createReadStream } from 'node:fs';
import { stat } from 'node:fs/promises';
import { createServer } from 'node:http';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { chromium } from 'playwright';

const scriptDirectory = path.dirname(fileURLToPath(import.meta.url));
const repositoryDirectory = path.resolve(scriptDirectory, '../..');
const siteDirectory = path.join(repositoryDirectory, 'docs');
const downloadIds = ['installerDownload', 'finderDownload', 'checksumsDownload'];
const apiPattern = 'https://api.github.com/repos/blobbyofficial/fartclock/releases**';
const mimeTypes = {
  '.html': 'text/html; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.js': 'text/javascript; charset=utf-8',
  '.svg': 'image/svg+xml'
};

const server = createServer(async (request, response) => {
  if (request.method !== 'GET' && request.method !== 'HEAD') {
    response.writeHead(405, { Allow: 'GET, HEAD' }).end();
    return;
  }

  let pathname;
  try {
    pathname = decodeURIComponent(new URL(request.url ?? '/', 'http://127.0.0.1').pathname);
  } catch {
    response.writeHead(400).end('Bad request');
    return;
  }

  const relativePath = pathname === '/' ? 'index.html' : pathname.replace(/^\/+/, '');
  const filename = path.resolve(siteDirectory, relativePath);
  const relative = path.relative(siteDirectory, filename);
  if (relative.startsWith('..') || path.isAbsolute(relative)) {
    response.writeHead(403).end('Forbidden');
    return;
  }

  try {
    const info = await stat(filename);
    if (!info.isFile()) {
      response.writeHead(404).end('Not found');
      return;
    }
    response.writeHead(200, {
      'Content-Type': mimeTypes[path.extname(filename).toLowerCase()] ?? 'application/octet-stream',
      'Content-Length': info.size,
      'Cache-Control': 'no-store'
    });
    if (request.method === 'HEAD') response.end();
    else createReadStream(filename).pipe(response);
  } catch {
    response.writeHead(404).end('Not found');
  }
});

function makeRelease(tag, prerelease) {
  const base = 'https://github.com/blobbyofficial/fartclock/releases/download/' + tag + '/';
  return {
    draft: false,
    prerelease,
    tag_name: tag,
    assets: [
      { name: 'FartClock-Setup.exe', browser_download_url: base + 'FartClock-Setup.exe', size: 2048 },
      { name: 'FartClock-Finder.zip', browser_download_url: base + 'FartClock-Finder.zip', size: 1024 },
      { name: 'SHA256SUMS.txt', browser_download_url: base + 'SHA256SUMS.txt', size: 160 }
    ]
  };
}

function checkDiagnostics(diagnostics, label) {
  assert.deepEqual(diagnostics, [], label + ' produced browser errors or uncaught exceptions:\n' + diagnostics.join('\n'));
}

async function openSite(browser, baseUrl, releases, options = {}) {
  const context = await browser.newContext({
    viewport: options.viewport ?? { width: 1280, height: 900 },
    reducedMotion: options.reducedMotion
  });
  const page = await context.newPage();
  const diagnostics = [];

  page.on('pageerror', (error) => diagnostics.push('pageerror: ' + error.message));
  page.on('console', (message) => {
    if (message.type() !== 'error') return;
    const text = message.text();
    const expectedMockedApiFailure = options.apiStatus >= 400 &&
      text.includes('status of ' + options.apiStatus);
    if (!expectedMockedApiFailure) diagnostics.push('console.error: ' + text);
  });

  await page.route(apiPattern, async (route) => {
    const headers = {
      'access-control-allow-origin': '*',
      'access-control-allow-methods': 'GET, OPTIONS',
      'access-control-allow-headers': 'Accept',
      'content-type': 'application/vnd.github+json; charset=utf-8'
    };
    if (options.apiStatus && options.apiStatus >= 400) {
      await route.fulfill({
        status: options.apiStatus,
        headers,
        body: JSON.stringify({ message: 'Mock release-feed failure' })
      });
      return;
    }
    await route.fulfill({ status: 200, headers, body: JSON.stringify(releases) });
  });

  await page.goto(baseUrl, { waitUntil: 'domcontentloaded' });
  await page.waitForFunction(() => {
    const status = document.querySelector('#releaseState');
    return status && status.textContent !== 'Checking official releases…';
  }, null, { timeout: 10000 });
  await page.waitForLoadState('networkidle');

  return { context, page, diagnostics };
}

async function assertUnavailable(page, expectedLabel) {
  for (const id of downloadIds) {
    const link = page.locator('#' + id);
    assert.equal(await link.getAttribute('aria-disabled'), 'true', id + ' must be disabled');
    assert.equal(await link.getAttribute('href'), null, id + ' must not contain a placeholder or stale URL');
    assert.match(await link.getAttribute('class'), /\bdisabled\b/, id + ' must have its disabled style');
    assert.equal(await link.evaluate((element) => element.matches('a[href]')), false,
      id + ' must not behave as a navigable link while unavailable');
    assert.equal(await link.isVisible(), true, id + ' must remain visible while unavailable');
    if (expectedLabel) assert.match(await link.textContent(), expectedLabel);
  }
}

async function assertAvailable(page, tag, channel, validationOutstanding = false) {
  const expected = [
    ['installerDownload', 'FartClock-Setup.exe'],
    ['finderDownload', 'FartClock-Finder.zip'],
    ['checksumsDownload', 'SHA256SUMS.txt']
  ];
  for (const [id, filename] of expected) {
    const link = page.locator('#' + id);
    assert.equal(await link.getAttribute('aria-disabled'), 'false', id + ' should be enabled');
    assert.equal(await link.getAttribute('href'),
      'https://github.com/blobbyofficial/fartclock/releases/download/' + tag + '/' + filename);
    assert.equal(await link.evaluate((element) => element.matches('a[href]')), true);
  }

  assert.equal(await page.locator('#releaseState').textContent(), validationOutstanding
    ? 'Experimental preview — physical QA outstanding'
    : channel + ' release available');
  assert.ok((await page.locator('#releaseVersion').textContent()).includes(tag));
  if (validationOutstanding) {
    assert.match(await page.locator('#releaseVersion').textContent(), /physical QA outstanding/);
    assert.match(await page.locator('#releaseFaqAnswer').textContent(), /Physical Windows.*QA is outstanding/);
    assert.match(await page.locator('#footerReleaseState').textContent(), /experimental preview.*physical QA outstanding/i);
  } else {
    assert.ok((await page.locator('#releaseFaqAnswer').textContent()).includes(tag + ' is available as a ' + channel.toLowerCase() + ' release'));
    assert.ok((await page.locator('#footerReleaseState').textContent()).includes(tag + ' ' + channel.toLowerCase() + ' release available'));
  }
  assert.ok((await page.locator('#pageDescription').getAttribute('content')).includes(tag));
  assert.ok((await page.locator('#socialDescription').getAttribute('content')).includes(tag));
  assert.match(await page.locator('#installerMeta').textContent(), /2\.0 KB/);
  assert.match(await page.locator('#finderMeta').textContent(), /1\.0 KB/);
}

async function closeSite(site) {
  await site.context.close();
  checkDiagnostics(site.diagnostics, 'Website page');
}

async function testReleaseStates(browser, baseUrl) {
  {
    const site = await openSite(browser, baseUrl, []);
    try {
      assert.equal(await site.page.locator('#releaseState').textContent(), 'No public downloads available');
      assert.match(await site.page.locator('#releaseVersion').textContent(), /still being validated/);
      assert.doesNotMatch(await site.page.locator('#releaseVersion').textContent(), /\bv?\d+\.\d+\.\d+/);
      assert.match(await site.page.locator('#releaseFaqAnswer').textContent(), /There is no public download release yet/);
      assert.match(await site.page.locator('#footerReleaseState').textContent(), /No public download release is available yet/);
      assert.match(await site.page.locator('#pageDescription').getAttribute('content'), /no public download release is currently available/i);
      assert.match(await site.page.locator('#socialDescription').getAttribute('content'), /no public download release is currently available/i);
      await assertUnavailable(site.page, /No public alpha|not published/);
    } finally {
      await closeSite(site);
    }
    console.log('PASS: no-release state keeps all downloads disabled and release copy consistent.');
  }

  {
    const tag = 'v0.1.0-alpha.1';
    const site = await openSite(browser, baseUrl, [makeRelease(tag, true)]);
    try {
      await assertAvailable(site.page, tag, 'Preview', true);
      assert.match(await site.page.locator('#installerDownload').textContent(), /Download FartClock Setup\.exe/);
      assert.match(await site.page.locator('#finderDownload').textContent(), /Download FartClock Finder\.zip/);
      assert.match(await site.page.locator('#checksumsDownload').textContent(), /Download SHA256SUMS\.txt/);
    } finally {
      await closeSite(site);
    }
    console.log('PASS: complete preview release exposes its Setup, Finder ZIP and checksum assets.');
  }

  {
    const newer = makeRelease('v0.2.0-alpha.1', true);
    const older = makeRelease('v0.1.0-alpha.1', true);
    const site = await openSite(browser, baseUrl, [newer, older]);
    try {
      await assertAvailable(site.page, 'v0.2.0-alpha.1', 'Preview', true);
      assert.match(await site.page.locator('#releaseFaqAnswer').textContent(), /Physical Windows.*QA is outstanding/);
    } finally {
      await closeSite(site);
    }
    console.log('PASS: later preview releases keep the QA warning until a stable release exists.');
  }

  {
    const tag = 'v1.0.0';
    const site = await openSite(browser, baseUrl, [makeRelease(tag, false), makeRelease('v0.1.0-alpha.1', true)]);
    try {
      await assertAvailable(site.page, tag, 'Stable');
    } finally {
      await closeSite(site);
    }
    console.log('PASS: complete stable release updates status, FAQ, footer and metadata.');
  }

  {
    const completeOlder = makeRelease('v0.1.0-alpha.1', true);
    const incompleteLatest = makeRelease('v0.2.0-alpha.1', true);
    incompleteLatest.assets = incompleteLatest.assets.slice(0, 2);
    const site = await openSite(browser, baseUrl, [incompleteLatest, completeOlder]);
    try {
      assert.equal(await site.page.locator('#releaseState').textContent(), 'Release packages are incomplete');
      assert.match(await site.page.locator('#releaseVersion').textContent(), /v0\.2\.0-alpha\.1/);
      await assertUnavailable(site.page, /Packages not ready|Checksums not ready/);
      assert.match(await site.page.locator('#releaseFaqAnswer').textContent(), /Downloads remain disabled/);
      assert.match(await site.page.locator('#footerReleaseState').textContent(), /packages are incomplete/);
    } finally {
      await closeSite(site);
    }
    console.log('PASS: incomplete latest release fails closed without older-release fallback.');
  }

  {
    const release = makeRelease('v0.3.0-alpha.1', true);
    release.assets[1].browser_download_url =
      'https://github.com.attacker.example/blobbyofficial/fartclock/releases/download/v0.3.0-alpha.1/FartClock-Finder.zip';
    const site = await openSite(browser, baseUrl, [release]);
    try {
      assert.equal(await site.page.locator('#releaseState').textContent(), 'Release packages are incomplete');
      await assertUnavailable(site.page, /Packages not ready|Checksums not ready/);
    } finally {
      await closeSite(site);
    }
    console.log('PASS: an untrusted asset hostname cannot activate any download link.');
  }

  {
    const release = makeRelease('v0.3.1-alpha.1', true);
    release.assets[1].browser_download_url = 'not a valid URL';
    const site = await openSite(browser, baseUrl, [release]);
    try {
      assert.equal(await site.page.locator('#releaseState').textContent(), 'Release packages are incomplete');
      await assertUnavailable(site.page, /Packages not ready|Checksums not ready/);
    } finally {
      await closeSite(site);
    }
    console.log('PASS: a malformed asset URL cannot activate any download link.');
  }

  {
    const site = await openSite(browser, baseUrl, [], { apiStatus: 503 });
    try {
      assert.equal(await site.page.locator('#releaseState').textContent(), 'Release feed unavailable');
      assert.match(await site.page.locator('#releaseVersion').textContent(), /remain disabled/);
      await assertUnavailable(site.page, /Release check unavailable/);
    } finally {
      await closeSite(site);
    }
    console.log('PASS: release API failure remains fail-closed with readable status copy.');
  }
}

async function testResponsiveLayouts(browser, baseUrl) {
  const viewports = [
    { width: 320, height: 800, columns: 1 },
    { width: 390, height: 844, columns: 1 },
    { width: 768, height: 900, columns: 2 },
    { width: 1280, height: 900, columns: 2 }
  ];

  for (const viewport of viewports) {
    const site = await openSite(browser, baseUrl, [], { viewport });
    try {
      await assertUnavailable(site.page, /No public alpha|not published/);
      assert.equal(await site.page.locator('.role-card').count(), 2);
      assert.equal(await site.page.locator('.role-card:visible').count(), 2);
      const layout = await site.page.evaluate(() => {
        const cards = [...document.querySelectorAll('.role-card')].map((card) => {
          const rect = card.getBoundingClientRect();
          return { left: rect.left, right: rect.right, top: rect.top, width: rect.width, height: rect.height };
        });
        return {
          viewportWidth: window.innerWidth,
          documentWidth: document.documentElement.scrollWidth,
          bodyWidth: document.body.scrollWidth,
          cards,
          navigationLinks: document.querySelectorAll('.main-nav a').length
        };
      });
      assert.ok(layout.documentWidth <= layout.viewportWidth,
        viewport.width + 'px layout has horizontal document overflow: ' + JSON.stringify(layout));
      assert.ok(layout.bodyWidth <= layout.viewportWidth,
        viewport.width + 'px layout has horizontal body overflow: ' + JSON.stringify(layout));
      assert.equal(layout.navigationLinks, 4);
      for (const card of layout.cards) {
        assert.ok(card.width > 0 && card.height > 0, 'Role card must have a visible layout box.');
        assert.ok(card.left >= -1 && card.right <= layout.viewportWidth + 1,
          viewport.width + 'px role card must fit inside the viewport: ' + JSON.stringify(card));
      }
      const sameRow = Math.abs(layout.cards[0].top - layout.cards[1].top) < 2;
      assert.equal(sameRow, viewport.columns === 2,
        viewport.width + 'px role cards should use ' + viewport.columns + ' column(s).');
    } finally {
      await closeSite(site);
    }
    console.log('PASS: responsive layout at ' + viewport.width + 'px has no horizontal overflow.');
  }
}

async function testKeyboardAndDisabledSemantics(browser, baseUrl) {
  const site = await openSite(browser, baseUrl, []);
  try {
    const page = site.page;
    await page.keyboard.press('Tab');
    const firstFocus = await page.evaluate(() => ({
      className: document.activeElement.className,
      outlineStyle: getComputedStyle(document.activeElement).outlineStyle,
      outlineWidth: parseFloat(getComputedStyle(document.activeElement).outlineWidth),
      top: document.activeElement.getBoundingClientRect().top
    }));
    assert.match(String(firstFocus.className), /skip-link/, 'First keyboard stop must be the skip link.');
    assert.equal(firstFocus.outlineStyle, 'solid', 'Keyboard focus must have a visible outline.');
    assert.ok(firstFocus.outlineWidth >= 3, 'Keyboard focus outline must be at least 3px wide.');
    assert.ok(firstFocus.top >= 0, 'Focused skip link must move into the visible viewport.');

    await page.keyboard.press('Tab');
    const secondFocus = await page.evaluate(() => document.activeElement.className);
    assert.match(String(secondFocus), /brand/, 'Second keyboard stop should reach the home link.');

    await page.keyboard.press('Tab');
    const thirdFocus = await page.evaluate(() => ({
      tagName: document.activeElement.tagName,
      inNavigation: Boolean(document.activeElement.closest('.main-nav'))
    }));
    assert.equal(thirdFocus.tagName, 'A');
    assert.equal(thirdFocus.inNavigation, true, 'Keyboard navigation must reach the primary navigation.');

    for (const id of downloadIds) {
      const link = page.locator('#' + id);
      assert.equal(await link.getAttribute('aria-disabled'), 'true');
      assert.equal(await link.getAttribute('href'), null);
      assert.equal(await link.evaluate((element) => element.matches('a[href]')), false,
        'Unavailable downloads must not be exposed as active links.');
    }
  } finally {
    await closeSite(site);
  }
  console.log('PASS: skip navigation, visible focus and disabled download semantics.');
}

async function testReducedMotion(browser, baseUrl) {
  const site = await openSite(browser, baseUrl, [], { reducedMotion: 'reduce' });
  try {
    const scrollBehavior = await site.page.locator('html').evaluate((element) =>
      getComputedStyle(element).scrollBehavior
    );
    assert.equal(scrollBehavior, 'auto',
      'The website must disable smooth scrolling when reduced motion is requested.');
  } finally {
    await closeSite(site);
  }
  console.log('PASS: reduced-motion preference disables smooth scrolling.');
}

let browser;
try {
  await new Promise((resolve, reject) => {
    server.once('error', reject);
    server.listen(0, '127.0.0.1', resolve);
  });
  const address = server.address();
  if (!address || typeof address === 'string') throw new Error('Local website server did not bind to a TCP port.');
  const baseUrl = 'http://127.0.0.1:' + address.port + '/';

  browser = await chromium.launch({ headless: true });
  await testReleaseStates(browser, baseUrl);
  await testResponsiveLayouts(browser, baseUrl);
  await testKeyboardAndDisabledSemantics(browser, baseUrl);
  await testReducedMotion(browser, baseUrl);
  console.log('All real-browser website regression checks passed.');
} finally {
  if (browser) await browser.close();
  await new Promise((resolve, reject) => server.close((error) => error ? reject(error) : resolve()));
}
