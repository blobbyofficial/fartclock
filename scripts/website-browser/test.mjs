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
const downloadIds = ['installerDownload', 'finderDownload'];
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

function makeRelease(tag = 'v0.1.0-alpha.1', prerelease = true) {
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
  assert.deepEqual(diagnostics, [], label + ' produced browser errors or uncaught exceptions:\\n' + diagnostics.join('\\n'));
}

async function openSite(browser, baseUrl, releases, options = {}) {
  const context = await browser.newContext({
    viewport: options.viewport ?? { width: 1647, height: 928 },
    reducedMotion: options.reducedMotion
  });
  const page = await context.newPage();
  const diagnostics = [];

  page.on('pageerror', (error) => diagnostics.push('pageerror: ' + error.message));
  page.on('console', (message) => {
    if (message.type() !== 'error') return;
    const text = message.text();
    const expectedMockedApiFailure = options.apiStatus && options.apiStatus >= 400 &&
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

async function assertUnavailable(page) {
  for (const id of downloadIds) {
    const link = page.locator('#' + id);
    assert.equal(await link.getAttribute('aria-disabled'), 'true', id + ' must be disabled');
    assert.equal(await link.getAttribute('href'), null, id + ' must not contain a placeholder or stale URL');
    assert.equal(await link.getAttribute('tabindex'), '-1', id + ' must not be keyboard-activatable');
    assert.equal(await link.evaluate((element) => element.matches('a[href]')), false,
      id + ' must not behave as a navigable link while unavailable');
    assert.equal(await link.isVisible(), true, id + ' must remain visible in the minimal headline');
    assert.equal((await link.textContent()).trim(), id === 'installerDownload' ? 'victim' : 'villain');
  }
}

async function assertAvailable(page, tag, channel) {
  const expected = [
    ['installerDownload', 'FartClock-Setup.exe'],
    ['finderDownload', 'FartClock-Finder.zip']
  ];
  for (const [id, filename] of expected) {
    const link = page.locator('#' + id);
    assert.equal(await link.getAttribute('aria-disabled'), 'false', id + ' should be enabled');
    assert.equal(await link.getAttribute('href'),
      'https://github.com/blobbyofficial/fartclock/releases/download/' + tag + '/' + filename);
    assert.equal(await link.getAttribute('tabindex'), null);
    assert.equal(await link.evaluate((element) => element.matches('a[href]')), true);
  }

  assert.equal(await page.locator('#releaseState').textContent(), channel + ' release available');
  assert.ok((await page.locator('#releaseVersion').textContent()).includes(tag));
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
      await assertUnavailable(site.page);
      assert.match(await site.page.locator('#releaseFaqAnswer').textContent(), /There is no public download release yet/);
      assert.match(await site.page.locator('#footerReleaseState').textContent(), /No public download release is available yet/);
    } finally {
      await closeSite(site);
    }
    console.log('PASS: no-release state keeps the two red words visible but non-clickable.');
  }

  {
    const tag = 'v0.1.0-alpha.1';
    const site = await openSite(browser, baseUrl, [makeRelease(tag, true)]);
    try {
      await assertAvailable(site.page, tag, 'Preview');
    } finally {
      await closeSite(site);
    }
    console.log('PASS: complete preview release activates Victim Setup and Villain Finder links.');
  }

  {
    const tag = 'v1.0.0';
    const site = await openSite(browser, baseUrl, [makeRelease(tag, false)]);
    try {
      await assertAvailable(site.page, tag, 'Stable');
    } finally {
      await closeSite(site);
    }
    console.log('PASS: complete stable release activates both exact official package URLs.');
  }

  {
    const completeOlder = makeRelease('v0.1.0-alpha.1', true);
    const incompleteLatest = makeRelease('v0.2.0-alpha.1', true);
    incompleteLatest.assets = incompleteLatest.assets.slice(0, 2);
    const site = await openSite(browser, baseUrl, [incompleteLatest, completeOlder]);
    try {
      assert.equal(await site.page.locator('#releaseState').textContent(), 'Release packages are incomplete');
      await assertUnavailable(site.page);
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
      await assertUnavailable(site.page);
    } finally {
      await closeSite(site);
    }
    console.log('PASS: an untrusted asset hostname cannot activate either download.');
  }

  {
    const site = await openSite(browser, baseUrl, [], { apiStatus: 503 });
    try {
      assert.equal(await site.page.locator('#releaseState').textContent(), 'Release feed unavailable');
      await assertUnavailable(site.page);
    } finally {
      await closeSite(site);
    }
    console.log('PASS: release API failure remains fail-closed.');
  }
}

async function testReferenceTypography(browser, baseUrl) {
  const site = await openSite(browser, baseUrl, []);
  try {
    const metrics = await site.page.evaluate(() => {
      const headline = document.querySelector('#headline');
      const word = document.querySelector('#installerDownload');
      const footer = document.querySelector('#copyright');
      const mainRect = headline.getBoundingClientRect();
      const footerRect = document.querySelector('.site-footer').getBoundingClientRect();
      const headlineStyle = getComputedStyle(headline);
      const wordStyle = getComputedStyle(word);
      const footerStyle = getComputedStyle(footer);
      return {
        headlineFont: headlineStyle.fontFamily,
        headlineSize: headlineStyle.fontSize,
        headlineWeight: headlineStyle.fontWeight,
        headlineColor: headlineStyle.color,
        headlineLeft: mainRect.left,
        headlineRight: mainRect.right,
        headlineCenter: mainRect.left + mainRect.width / 2,
        wordFontSize: wordStyle.fontSize,
        wordWeight: wordStyle.fontWeight,
        wordColor: wordStyle.color,
        footerFont: footerStyle.fontFamily,
        footerSize: footerStyle.fontSize,
        footerWeight: footerStyle.fontWeight,
        footerBottom: footerRect.bottom,
        viewportWidth: window.innerWidth,
        viewportHeight: window.innerHeight,
        documentWidth: document.documentElement.scrollWidth
      };
    });

    assert.match(metrics.headlineFont, /Arial/);
    assert.equal(metrics.headlineSize, '100px');
    assert.equal(metrics.headlineWeight, '400');
    assert.equal(metrics.headlineColor, 'rgb(0, 0, 0)');
    assert.equal(metrics.wordFontSize, '120px');
    assert.equal(metrics.wordWeight, '400');
    assert.equal(metrics.wordColor, 'rgb(255, 0, 0)');
    assert.match(metrics.footerFont, /Arial Narrow/);
    assert.equal(metrics.footerSize, '28px');
    assert.equal(metrics.footerWeight, '400');
    assert.ok(Math.abs(metrics.headlineCenter - metrics.viewportWidth / 2) <= 1,
      'Headline must be horizontally centred.');
    assert.ok(Math.abs(metrics.footerBottom - metrics.viewportHeight) <= 1,
      'Footer must sit on the bottom edge of the viewport.');
    assert.ok(metrics.documentWidth <= metrics.viewportWidth, 'Desktop layout must not overflow horizontally.');
  } finally {
    await closeSite(site);
  }
  console.log('PASS: Arial 100px headline, 120px red links and narrow footer match reference styling.');
}

async function testHoverWeightFalloff(browser, baseUrl) {
  const site = await openSite(browser, baseUrl, []);
  try {
    const page = site.page;
    const target = page.locator('#installerDownload .glyph').nth(3);
    const bounds = await target.boundingBox();
    assert.ok(bounds, 'A character glyph must have a measurable box.');
    const targetIndex = await target.evaluate((element) =>
      [...element.closest('.headline').querySelectorAll('.glyph')].indexOf(element)
    );

    await page.mouse.move(bounds.x + bounds.width / 2, bounds.y + bounds.height / 2);
    await page.waitForTimeout(120);

    const weights = await page.locator('#headline .glyph').evaluateAll((elements) =>
      elements.map((element) => Number.parseInt(element.style.fontWeight || '400', 10))
    );
    assert.equal(weights[targetIndex], 700, 'The character directly under the pointer must be +3 (700).');
    assert.equal(weights[targetIndex - 1], 600, 'The first previous character must be +2 (600).');
    assert.equal(weights[targetIndex + 1], 600, 'The first next character must be +2 (600).');
    assert.equal(weights[targetIndex - 2], 600, 'The second previous character must be +2 (600).');
    assert.equal(weights[targetIndex + 2], 600, 'The second next character must be +2 (600).');
    assert.equal(weights[targetIndex - 3], 500, 'The third previous character must be +1 (500).');
    assert.equal(weights[targetIndex + 3], 500, 'The third next character must be +1 (500).');
    assert.equal(weights[targetIndex - 5], 500, 'The fifth previous character must be +1 (500).');
    assert.equal(weights[targetIndex + 5], 500, 'The fifth next character must be +1 (500).');
    assert.equal(weights[targetIndex - 6], 400, 'Characters beyond the falloff must remain regular.');
    assert.equal(weights[targetIndex + 6], 400, 'Characters beyond the falloff must remain regular.');

    await page.mouse.move(1, 1);
    await page.waitForTimeout(120);
    const resetWeight = await page.locator('#headline .glyph').nth(targetIndex).evaluate((element) => element.style.fontWeight);
    assert.equal(resetWeight, '400', 'Weights must return to regular when the pointer leaves the text.');

    const footerTarget = page.locator('#copyright .glyph').nth(2);
    const footerBounds = await footerTarget.boundingBox();
    assert.ok(footerBounds);
    await page.mouse.move(footerBounds.x + footerBounds.width / 2, footerBounds.y + footerBounds.height / 2);
    await page.waitForTimeout(120);
    const footerHoverWeight = await footerTarget.evaluate((element) => element.style.fontWeight);
    assert.equal(footerHoverWeight, '700', 'Footer characters must receive the same hover effect.');
  } finally {
    await closeSite(site);
  }
  console.log('PASS: +3/+2/+1 symmetrical per-character hover profile works on headline and footer.');
}

async function testResponsiveLayout(browser, baseUrl) {
  for (const viewport of [
    { width: 320, height: 800 },
    { width: 390, height: 844 },
    { width: 768, height: 900 },
    { width: 1280, height: 900 },
    { width: 1647, height: 928 }
  ]) {
    const site = await openSite(browser, baseUrl, [], { viewport });
    try {
      await assertUnavailable(site.page);
      const layout = await site.page.evaluate(() => {
        const rect = document.querySelector('#headline').getBoundingClientRect();
        return {
          viewportWidth: window.innerWidth,
          documentWidth: document.documentElement.scrollWidth,
          bodyWidth: document.body.scrollWidth,
          left: rect.left,
          right: rect.right,
          width: rect.width
        };
      });
      assert.ok(layout.documentWidth <= layout.viewportWidth,
        viewport.width + 'px layout has horizontal document overflow: ' + JSON.stringify(layout));
      assert.ok(layout.bodyWidth <= layout.viewportWidth,
        viewport.width + 'px layout has horizontal body overflow: ' + JSON.stringify(layout));
      assert.ok(layout.width > 0, 'Headline must remain visible.');
      assert.ok(layout.left >= -1 && layout.right <= layout.viewportWidth + 1,
        viewport.width + 'px headline must fit inside the viewport: ' + JSON.stringify(layout));
    } finally {
      await closeSite(site);
    }
    console.log('PASS: minimal headline fits without horizontal overflow at ' + viewport.width + 'px.');
  }
}

async function testKeyboardAndReducedMotion(browser, baseUrl) {
  {
    const site = await openSite(browser, baseUrl, [makeRelease()]);
    try {
      const page = site.page;
      await page.keyboard.press('Tab');
      const first = await page.evaluate(() => ({
        id: document.activeElement.id,
        outlineStyle: getComputedStyle(document.activeElement).outlineStyle,
        outlineWidth: parseFloat(getComputedStyle(document.activeElement).outlineWidth)
      }));
      assert.equal(first.id, 'installerDownload', 'First tab stop must be the Victim download.');
      assert.equal(first.outlineStyle, 'solid');
      assert.ok(first.outlineWidth >= 3);

      await page.keyboard.press('Tab');
      assert.equal(await page.evaluate(() => document.activeElement.id), 'finderDownload',
        'Second tab stop must be the Villain download.');
      const focusedWeight = await page.locator('#finderDownload .glyph').nth(3).evaluate((element) => element.style.fontWeight);
      assert.equal(focusedWeight, '700', 'Keyboard focus should trigger the local weight profile.');
    } finally {
      await closeSite(site);
    }
    console.log('PASS: both download words are keyboard accessible with a visible focus outline.');
  }

  {
    const site = await openSite(browser, baseUrl, [], { reducedMotion: 'reduce' });
    try {
      const duration = await site.page.locator('#headline .glyph').first().evaluate((element) =>
        getComputedStyle(element).transitionDuration
      );
      assert.equal(duration, '0s', 'Reduced motion must remove the hover-weight transition.');
    } finally {
      await closeSite(site);
    }
    console.log('PASS: reduced-motion preference removes glyph transitions.');
  }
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
  await testReferenceTypography(browser, baseUrl);
  await testHoverWeightFalloff(browser, baseUrl);
  await testResponsiveLayout(browser, baseUrl);
  await testKeyboardAndReducedMotion(browser, baseUrl);
  console.log('All real-browser minimal-homepage regression checks passed.');
} finally {
  if (browser) await browser.close();
  await new Promise((resolve, reject) => server.close((error) => error ? reject(error) : resolve()));
}
