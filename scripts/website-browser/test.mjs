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
  '.svg': 'image/svg+xml',
  '.ico': 'image/x-icon'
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

  const relativePath = pathname === '/' ? 'index.html' : pathname.slice(1);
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
      { name: 'FartClock-Villain.zip', browser_download_url: base + 'FartClock-Villain.zip', size: 1024 },
      { name: 'SHA256SUMS.txt', browser_download_url: base + 'SHA256SUMS.txt', size: 160 }
    ]
  };
}

function makeLegacyHostOnlyPreview() {
  const tag = 'v0.1.0-alpha.1';
  const base = 'https://github.com/blobbyofficial/fartclock/releases/download/' + tag + '/';
  return {
    draft: false,
    prerelease: true,
    tag_name: tag,
    assets: [
      { name: 'FartClock-Setup.exe', browser_download_url: base + 'FartClock-Setup.exe', size: 7966651 },
      { name: 'FartClock-Finder.zip', browser_download_url: base + 'FartClock-Finder.zip', size: 2688808 },
      { name: 'SHA256SUMS.txt', browser_download_url: base + 'SHA256SUMS.txt', size: 175 }
    ]
  };
}

function checkDiagnostics(diagnostics, label) {
  assert.deepEqual(diagnostics, [], label + ' produced browser errors or uncaught exceptions: ' + diagnostics.join(' | '));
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
    const messageText = message.text();
    const expectedMockedApiFailure = options.apiStatus >= 400 &&
      messageText.includes('status of ' + options.apiStatus);
    if (!expectedMockedApiFailure) diagnostics.push('console.error: ' + messageText);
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
    assert.equal(await link.getAttribute('data-release-status'), null, id + ' must not display a status-message replacement');
    assert.equal(await link.evaluate((element) => element.tabIndex), -1, id + ' must not be keyboard-focusable');
    assert.ok((await link.getAttribute('class') || '').includes('disabled'), id + ' must retain its disabled class');
  }

  assert.equal(await page.locator('#installerDownload').textContent(), 'victim');
  assert.equal(await page.locator('#finderDownload').textContent(), 'villain');
  assert.equal(await page.locator('#installerDownload').isVisible(), true);
  assert.equal(await page.locator('#finderDownload').isVisible(), true);
  assert.equal(await page.locator('#releaseDetails').isVisible(), false,
    'Release diagnostics and package details must never appear in the visible page.');
  assert.equal(await page.locator('#checksumsDownload').isVisible(), false);

  const currentUrl = page.url();
  await page.locator('#installerDownload').click();
  assert.equal(page.url(), currentUrl, 'Clicking a disabled download label must do nothing.');
}

async function assertAvailable(page, tag, channel, validationOutstanding = false) {
  const expected = [
    ['installerDownload', 'FartClock-Setup.exe'],
    ['finderDownload', 'FartClock-Villain.zip'],
    ['checksumsDownload', 'SHA256SUMS.txt']
  ];
  for (const [id, filename] of expected) {
    const link = page.locator('#' + id);
    assert.equal(await link.getAttribute('aria-disabled'), 'false', id + ' should be enabled');
    assert.equal(await link.getAttribute('href'),
      'https://github.com/blobbyofficial/fartclock/releases/download/' + tag + '/' + filename);
  }

  assert.equal(await page.locator('#installerDownload').textContent(), 'victim');
  assert.equal(await page.locator('#finderDownload').textContent(), 'villain');
  assert.equal(await page.locator('#releaseState').textContent(),
    validationOutstanding ? 'Experimental preview — physical QA outstanding' : channel + ' release available');
  assert.ok((await page.locator('#releaseVersion').textContent()).includes(tag));

  const faq = await page.locator('#releaseFaqAnswer').textContent();
  const footer = await page.locator('#footerReleaseState').textContent();
  if (validationOutstanding) {
    assert.ok(faq.includes(tag + ' is an experimental preview'));
    assert.ok(faq.includes('Physical Windows, audio/tray/session, installer and second-device discovery QA is outstanding and must be completed before a stable release'));
    assert.ok(footer.includes(tag + ' experimental preview — physical QA outstanding'));
  } else {
    assert.ok(faq.includes(tag + ' is available as a ' + channel.toLowerCase() + ' release'));
    assert.ok(footer.includes(tag + ' ' + channel.toLowerCase() + ' release available'));
  }

  assert.ok((await page.locator('#pageDescription').getAttribute('content')).includes(tag));
  assert.ok((await page.locator('#socialDescription').getAttribute('content')).includes(tag));
  assert.ok((await page.locator('#installerMeta').textContent()).includes('2.0 KB'));
  assert.ok((await page.locator('#finderMeta').textContent()).includes('1.0 KB'));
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
      assert.equal(await site.page.locator('#previewNotice').isVisible(), false,
        'The experimental QA notice must remain hidden when no release is listed.');
      await assertUnavailable(site.page);
    } finally {
      await closeSite(site);
    }
    console.log('PASS: no-release state keeps both visible downloads disabled and unchanged.');
  }

  {
    const tag = 'v0.1.0-alpha.1';
    const site = await openSite(browser, baseUrl, [makeLegacyHostOnlyPreview()]);
    try {
      const page = site.page;
      const victim = page.locator('#installerDownload');
      const villain = page.locator('#finderDownload');
      assert.equal(await page.locator('#releaseState').textContent(),
        'Experimental host-only preview — Villain unavailable');
      assert.equal(await victim.getAttribute('aria-disabled'), 'false',
        'the genuine alpha.1 Victim installer should remain downloadable');
      assert.equal(await victim.getAttribute('href'),
        'https://github.com/blobbyofficial/fartclock/releases/download/' + tag + '/FartClock-Setup.exe');
      assert.equal(await victim.evaluate(element => element.tabIndex), 0);
      assert.ok((await victim.getAttribute('aria-label')).includes('7.6 MB'),
        'the accessible Victim label should include the real installer size');
      assert.ok((await victim.getAttribute('title')).includes('Windows 11 x64'),
        'the Victim download tooltip should match the supported Windows 11 x64 policy');
      assert.equal(await villain.getAttribute('aria-disabled'), 'true',
        'the legacy Finder must never be enabled as the Villain controller');
      assert.equal(await villain.getAttribute('href'), null);
      assert.equal(await villain.evaluate(element => element.tabIndex), -1);
      assert.match(await villain.getAttribute('aria-label'), /legacy Finder ZIP is discovery-only/);
      assert.equal(await page.locator('#checksumsDownload').getAttribute('aria-disabled'), 'false');
      assert.ok((await page.locator('#previewNotice').textContent()).includes('host-only preview'));
      assert.ok((await page.locator('#previewNotice').textContent()).includes('Physical QA remains outstanding'));
      assert.ok((await page.locator('#releaseVersion').textContent()).includes('host-only'));
      const faq = await page.locator('#releaseFaqAnswer').textContent();
      assert.ok(faq.includes('legacy Finder is discovery-only'));
      assert.ok(faq.includes('does not include Villain, secure controller pairing or remote control'));
    } finally {
      await closeSite(site);
    }
    console.log('PASS: alpha.1 offers only its genuine Victim installer; its discovery-only Finder is never labelled as Villain.');
  }

  {
    const tag = 'v0.2.0-alpha.1';
    const site = await openSite(browser, baseUrl, [makeRelease(tag, true)]);
    try {
      await assertAvailable(site.page, tag, 'Preview', true);
      assert.equal(await site.page.locator('#previewNotice').isVisible(), true,
        'A later complete preview must still disclose outstanding physical QA.');
    } finally {
      await closeSite(site);
    }
    console.log('PASS: later complete preview enables both official package links.');
  }

  {
    const tag = 'v1.0.0';
    const site = await openSite(browser, baseUrl, [makeRelease(tag, false)]);
    try {
      await assertAvailable(site.page, tag, 'Stable');
      assert.equal(await site.page.locator('#previewNotice').isVisible(), false,
        'A stable release must clear the experimental preview notice.');
    } finally {
      await closeSite(site);
    }
    console.log('PASS: complete stable release enables the two official package links.');
  }

  {
    const incompleteLatest = makeRelease('v0.2.0-alpha.1', true);
    incompleteLatest.assets = [incompleteLatest.assets[0], incompleteLatest.assets[2]];
    const site = await openSite(browser, baseUrl, [incompleteLatest, makeLegacyHostOnlyPreview()]);
    try {
      assert.equal(await site.page.locator('#releaseState').textContent(), 'Release packages are incomplete');
      await assertUnavailable(site.page);
    } finally {
      await closeSite(site);
    }
    console.log('PASS: incomplete latest release cannot fall back to older packages.');
  }

  for (const [tag, invalidUrl] of [
    ['v0.3.0-alpha.1', 'https://github.com.attacker.example/blobbyofficial/fartclock/releases/download/v0.3.0-alpha.1/FartClock-Villain.zip'],
    ['v0.3.1-alpha.1', 'not a valid URL']
  ]) {
    const release = makeRelease(tag, true);
    release.assets[1].browser_download_url = invalidUrl;
    const site = await openSite(browser, baseUrl, [release]);
    try {
      assert.equal(await site.page.locator('#releaseState').textContent(), 'Release packages are incomplete');
      await assertUnavailable(site.page);
    } finally {
      await closeSite(site);
    }
  }
  console.log('PASS: untrusted and malformed package URLs cannot activate a download.');

  {
    const site = await openSite(browser, baseUrl, [], { apiStatus: 503 });
    try {
      assert.equal(await site.page.locator('#releaseState').textContent(), 'Release feed unavailable');
      await assertUnavailable(site.page);
    } finally {
      await closeSite(site);
    }
    console.log('PASS: release-feed failures remain fail-closed.');
  }
}

async function testReferenceLayout(browser, baseUrl) {
  const site = await openSite(browser, baseUrl, [], { viewport: { width: 1920, height: 1080 } });
  try {
    const layout = await site.page.evaluate(() => {
      const heading = document.querySelector('#heroText');
      const victim = document.querySelector('#installerDownload');
      const villain = document.querySelector('#finderDownload');
      const footer = document.querySelector('.site-footer');
      const headingRect = heading.getBoundingClientRect();
      const footerRect = footer.getBoundingClientRect();
      return {
        viewport: { width: innerWidth, height: innerHeight },
        documentWidth: document.documentElement.scrollWidth,
        background: getComputedStyle(document.body).backgroundColor,
        heading: {
          x: headingRect.x,
          y: headingRect.y,
          width: headingRect.width,
          height: headingRect.height,
          fontSize: getComputedStyle(heading).fontSize,
          fontFamily: getComputedStyle(heading).fontFamily,
          fontWeight: getComputedStyle(heading).fontWeight,
        centerY: headingRect.top + headingRect.height / 2,
        mainHeight: document.querySelector('#main').getBoundingClientRect().height
        },
        victim: {
          fontSize: getComputedStyle(victim).fontSize,
          color: getComputedStyle(victim).color
        },
        villain: {
          fontSize: getComputedStyle(villain).fontSize,
          color: getComputedStyle(villain).color
        },
        footer: {
          top: footerRect.top,
          height: footerRect.height,
          fontSize: getComputedStyle(footer).fontSize,
          fontFamily: getComputedStyle(footer).fontFamily,
          lineHeight: getComputedStyle(footer).lineHeight
        }
      };
    });

    assert.equal(layout.viewport.width, 1920);
    assert.equal(layout.viewport.height, 1080);
    assert.equal(layout.documentWidth, 1920);
    assert.equal(layout.background, 'rgb(255, 255, 255)');
    const repoLink = site.page.locator('#repoLink');
    assert.equal(await repoLink.textContent(), 'repo');
    assert.equal(await repoLink.getAttribute('href'), 'https://github.com/blobbyofficial/fartclock');
    assert.equal(await repoLink.getAttribute('target'), '_blank');
    assert.equal(await repoLink.getAttribute('rel'), 'noopener noreferrer');
    const repoStyle = await repoLink.evaluate((element) => {
      const rect = element.getBoundingClientRect();
      const style = getComputedStyle(element);
      return {
        top: rect.top,
        right: rect.right,
        position: getComputedStyle(element.closest('nav')).position,
        fontFamily: style.fontFamily,
        fontSize: style.fontSize
      };
    });
    assert.equal(repoStyle.position, 'fixed');
    assert.ok(repoStyle.top >= 0 && repoStyle.top < 20);
    assert.ok(repoStyle.right <= 1920 - 12);
    assert.match(repoStyle.fontFamily, /Arial Narrow/);
    assert.equal(repoStyle.fontSize, '26px');
    assert.equal(layout.heading.fontSize, '100px');
    assert.equal(layout.heading.fontWeight, '400');
    assert.equal(layout.heading.centerY, 540, 'The headline must be centred vertically in the full viewport.');
    assert.equal(layout.heading.mainHeight, 1080, 'The main area must occupy the full viewport height.');
    assert.match(layout.heading.fontFamily, /Arial/);
    assert.equal(layout.victim.fontSize, '120px');
    assert.equal(layout.villain.fontSize, '120px');
    assert.equal(layout.victim.color, 'rgb(255, 0, 0)');
    assert.equal(layout.villain.color, 'rgb(255, 0, 0)');
    assert.equal(layout.footer.top, 1042);
    assert.equal(layout.footer.height, 38);
    assert.equal(layout.footer.fontSize, '30px');
    assert.equal(layout.footer.lineHeight, '36px');
    assert.match(layout.footer.fontFamily, /Arial Narrow/);
  } finally {
    await closeSite(site);
  }
  console.log('PASS: 1920×1080 reference size, Arial weights, red download text and narrow footer.');
}

async function testResponsiveLayouts(browser, baseUrl) {
  for (const viewport of [
    { width: 320, height: 800 },
    { width: 390, height: 844 },
    { width: 768, height: 900 },
    { width: 1280, height: 900 },
    { width: 1648, height: 928 }
  ]) {
    const site = await openSite(browser, baseUrl, [makeRelease('v0.2.0-alpha.1', true)], { viewport });
    try {
      const measurements = await site.page.evaluate(() => {
        const heading = document.querySelector('#heroText').getBoundingClientRect();
        const repo = document.querySelector('#repoLink').getBoundingClientRect();
        const help = document.querySelector('#helpLink').getBoundingClientRect();
        const noticeElement = document.querySelector('#previewNotice');
        const notice = noticeElement.getBoundingClientRect();
        const footer = document.querySelector('.site-footer').getBoundingClientRect();
        return {
          repoLeft: repo.left,
          repoRight: repo.right,
          helpLeft: help.left,
          helpRight: help.right,
          viewportWidth: innerWidth,
          documentWidth: document.documentElement.scrollWidth,
          bodyWidth: document.body.scrollWidth,
          headingLeft: heading.left,
          headingRight: heading.right,
          headingTop: heading.top,
          headingHeight: heading.height,
          viewportHeight: innerHeight,
          previewNoticeVisible: !noticeElement.hidden,
          noticeBottom: notice.bottom,
          footerTop: footer.top
        };
      });
      assert.ok(measurements.repoLeft >= 0 && measurements.repoRight <= viewport.width,
        viewport.width + 'px repository link must remain fully visible.');
      assert.ok(measurements.helpLeft >= 0 && measurements.helpRight <= viewport.width,
        viewport.width + 'px help link must remain fully visible.');
      assert.ok(measurements.helpRight + 12 < measurements.repoLeft,
        viewport.width + 'px help and repository links must not overlap.');
      assert.ok(measurements.documentWidth <= viewport.width,
        viewport.width + 'px page has horizontal document overflow: ' + JSON.stringify(measurements));
      assert.ok(measurements.bodyWidth <= viewport.width,
        viewport.width + 'px page has horizontal body overflow: ' + JSON.stringify(measurements));
      assert.ok(measurements.headingLeft >= -1 && measurements.headingRight <= viewport.width + 1,
        viewport.width + 'px heading must fit the viewport: ' + JSON.stringify(measurements));
      assert.ok(Math.abs((measurements.headingTop + measurements.headingHeight / 2) - viewport.height / 2) < 2,
        viewport.width + 'px main sentence must remain vertically centred.');
      assert.equal(measurements.previewNoticeVisible, true,
        viewport.width + 'px experimental preview must retain its QA notice.');
      assert.ok(measurements.noticeBottom <= measurements.footerTop - 4,
        viewport.width + 'px preview QA notice must clear the footer: ' + JSON.stringify(measurements));
    } finally {
      await closeSite(site);
    }
  }
  console.log('PASS: responsive sentence remains centred without horizontal overflow.');
}

async function testCharacterHover(browser, baseUrl) {
  const site = await openSite(browser, baseUrl, [], { viewport: { width: 1920, height: 1080 } });
  try {
    const page = site.page;
    const ordinaryCharacters = page.locator('#heroText > .character');
    const first = ordinaryCharacters.first();
    const firstBoundsBefore = await first.boundingBox();
    const secondBoundsBefore = await ordinaryCharacters.nth(1).boundingBox();
    assert.ok(firstBoundsBefore && secondBoundsBefore, 'Ordinary headline text must be hoverable.');

    await page.mouse.move(firstBoundsBefore.x + firstBoundsBefore.width / 2,
      firstBoundsBefore.y + firstBoundsBefore.height / 2);

    const ordinaryState = await page.evaluate(() => {
      const characters = [...document.querySelectorAll('#heroText > .character')];
      return {
        weights: [0, 1, 2, 3, 4, 5, 6].map((index) => getComputedStyle(characters[index], '::after').fontWeight),
        opacities: [0, 1, 2, 3, 4, 5, 6].map((index) => getComputedStyle(characters[index], '::after').opacity),
        layoutWeights: [0, 1, 2, 3, 4, 5, 6].map((index) => getComputedStyle(characters[index]).fontWeight)
      };
    });
    assert.deepEqual(ordinaryState.weights, ['700', '600', '600', '400', '500', '500', '400'],
      'Hover must use a three-step font-weight falloff, with spaces remaining visually normal.');
    assert.deepEqual(ordinaryState.opacities, ['1', '0.72', '0.72', '1', '0.45', '0.45', '1'],
      'Surrounding emphasis must fade progressively away from the cursor.');
    assert.deepEqual(ordinaryState.layoutWeights, ['400', '400', '400', '400', '400', '400', '400'],
      'The normal-weight layout boxes must stay fixed while the bold glyphs are overlaid.');

    await page.mouse.move(10, 10);
    const firstSpace = page.locator('#heroText > .character-space').first();
    const spaceBounds = await firstSpace.boundingBox();
    assert.ok(spaceBounds && spaceBounds.width > 0,
      'Space characters must be represented by hoverable inline spans.');
    await page.mouse.move(spaceBounds.x + spaceBounds.width / 2,
      spaceBounds.y + spaceBounds.height / 2);

    const spaceState = await firstSpace.evaluate((space) => {
      // Use the selected span itself rather than reconstructing its position in
      // a direct-child-only list. Character spans inside the download anchors
      // are descendants too, so the full descendant order is the stable index.
      const characters = [...document.querySelectorAll('#heroText .character')];
      const index = characters.indexOf(space);
      const weightAt = (offset) => getComputedStyle(characters[index + offset], '::after').fontWeight;
      const opacityAt = (offset) => getComputedStyle(characters[index + offset], '::after').opacity;
      return {
        className: space.className,
        spaceWeight: getComputedStyle(space, '::after').fontWeight,
        spaceOpacity: getComputedStyle(space, '::after').opacity,
        layoutWeight: getComputedStyle(space).fontWeight,
        neighbours: [-2, -1, 1, 2].map(weightAt),
        neighbourOpacities: [-2, -1, 1, 2].map(opacityAt),
        outerCharacters: [-3, 3, 5].map(weightAt),
        outerOpacities: [-3, 3, 5].map(opacityAt)
      };
    });
    assert.equal(spaceState.spaceWeight, '400',
      'The space under the cursor must remain at normal font weight.');
    assert.equal(spaceState.spaceOpacity, '1',
      'The space under the cursor must remain fully visible.');
    assert.equal(spaceState.layoutWeight, '400',
      'The space layout box must remain normal.');
    assert.deepEqual(spaceState.neighbours, ['600', '600', '600', '600'],
      'The two neighbouring characters on each side must still receive level-two emphasis.');
    assert.deepEqual(spaceState.neighbourOpacities, ['0.72', '0.72', '0.72', '0.72'],
      'The level-two characters around a space must use the medium fade.');
    assert.deepEqual(spaceState.outerCharacters, ['500', '500', '500'],
      'The next three characters must still receive level-one emphasis.');
    assert.deepEqual(spaceState.outerOpacities, ['0.45', '0.45', '0.45'],
      'The level-one characters around a space must use the lighter fade.');

    const firstBoundsAfter = await first.boundingBox();
    const secondBoundsAfter = await ordinaryCharacters.nth(1).boundingBox();
    assert.equal(firstBoundsAfter.x, firstBoundsBefore.x);
    assert.equal(firstBoundsAfter.width, firstBoundsBefore.width);
    assert.equal(secondBoundsAfter.x, secondBoundsBefore.x);
    assert.equal(secondBoundsAfter.width, secondBoundsBefore.width);

    await page.mouse.move(10, 10);
    const victimWord = page.locator('#installerDownload .character').first();
    const victimBounds = await victimWord.boundingBox();
    assert.ok(victimBounds, 'The red victim label must remain visible without a release.');
    await page.mouse.move(victimBounds.x + victimBounds.width / 2,
      victimBounds.y + victimBounds.height / 2);

    const wordState = await page.evaluate(() => {
      const word = document.querySelector('#installerDownload');
      const wordCharacters = [...word.querySelectorAll('.character')];
      const previous = word.previousElementSibling;
      const next = word.nextElementSibling;
      return {
        active: word.classList.contains('word-hovered'),
        weights: wordCharacters.map((character) => getComputedStyle(character, '::after').fontWeight),
        opacities: wordCharacters.map((character) => getComputedStyle(character, '::after').opacity),
        previousWeight: getComputedStyle(previous, '::after').fontWeight,
        nextWeight: getComputedStyle(next, '::after').fontWeight
      };
    });
    assert.equal(wordState.active, true, 'Hovering the red word must activate whole-word emphasis.');
    assert.ok(wordState.weights.every((weight) => weight === '700'),
      'Every character in the red word must become bold together.');
    assert.ok(wordState.opacities.every((opacity) => opacity === '1'),
      'Whole-word download emphasis must remain fully bold rather than faded.');
    assert.equal(wordState.previousWeight, '400', 'Text before the red word must not receive neighbour emphasis.');
    assert.equal(wordState.nextWeight, '400', 'Text after the red word must not receive neighbour emphasis.');

    await page.mouse.move(10, 10);
    const villainWord = page.locator('#finderDownload .character').first();
    const villainBounds = await villainWord.boundingBox();
    await page.mouse.move(villainBounds.x + villainBounds.width / 2,
      villainBounds.y + villainBounds.height / 2);
    assert.equal(await page.locator('#finderDownload').evaluate((element) =>
      element.classList.contains('word-hovered')), true,
      'The villain label must use the same whole-word emphasis.');

    await page.mouse.move(10, 10);
    const footerCharacter = page.locator('#footerText .character').first();
    const footerBounds = await footerCharacter.boundingBox();
    await page.mouse.move(footerBounds.x + footerBounds.width / 2,
      footerBounds.y + footerBounds.height / 2);
    const footerWeight = await footerCharacter.evaluate((element) =>
      getComputedStyle(element, '::after').fontWeight);
    const footerOpacity = await footerCharacter.evaluate((element) =>
      getComputedStyle(element, '::after').opacity);
    assert.equal(footerWeight, '700', 'Footer characters must use the original bold hover effect.');
    assert.equal(footerOpacity, '1', 'The exact hovered footer character must remain fully bold.');

    await page.mouse.move(10, 10);
    const resetWeight = await first.evaluate((element) =>
      getComputedStyle(element, '::after').fontWeight);
    assert.equal(resetWeight, '400', 'Emphasis must reset when the pointer leaves the text.');
  } finally {
    await closeSite(site);
  }
  console.log('PASS: original font-weight hover, space-centred emphasis, whole-word red-label hover and vertically centred layout.');
}

async function testRepositoryNavigation(browser, baseUrl) {
  const site = await openSite(browser, baseUrl, [], { viewport: { width: 1280, height: 900 } });
  try {
    const page = site.page;
    const link = page.locator('#repoLink');
    assert.equal(await link.isVisible(), true);
    assert.equal(await link.textContent(), 'repo');
    assert.equal(await link.getAttribute('href'), 'https://github.com/blobbyofficial/fartclock');
    assert.equal(await link.getAttribute('target'), '_blank');
    assert.equal(await link.getAttribute('rel'), 'noopener noreferrer');
    assert.equal(await page.locator('#repoLink .character:not(.character-space)').count(), 4,
      'The repo label must receive the shared per-character wrapping.');
    assert.equal(await page.locator('#helpLink .character:not(.character-space)').count(), 4,
      'The help label must receive the shared per-character wrapping.');

    const linkBox = await link.boundingBox();
    assert.ok(linkBox);
    assert.ok(linkBox.x >= 0 && linkBox.y >= 0);
    assert.ok(linkBox.x + linkBox.width <= 1280);
    const font = await link.evaluate((element) => getComputedStyle(element).fontFamily);
    assert.match(font, /Arial Narrow/);

    const hoverTarget = page.locator('#repoLink .character').nth(1);
    const hoverBox = await hoverTarget.boundingBox();
    assert.ok(hoverBox);
    await page.mouse.move(hoverBox.x + hoverBox.width / 2, hoverBox.y + hoverBox.height / 2);
    const hoverWeight = await hoverTarget.evaluate((element) =>
      getComputedStyle(element, '::after').fontWeight);
    assert.equal(hoverWeight, '700',
      'The repo text must use the same character hover interaction as the rest of the page.');

    await page.keyboard.press('Tab');
    assert.equal(await page.evaluate(() => document.activeElement.id), 'helpLink',
      'The help link must be the first keyboard navigation item.');
    await page.keyboard.press('Tab');
    assert.equal(await page.evaluate(() => document.activeElement.id), 'repoLink',
      'The repository link must follow the help link in keyboard order.');
    const keyboardWeight = await page.locator('#repoLink .character').first().evaluate((element) =>
      getComputedStyle(element, '::after').fontWeight);
    assert.equal(keyboardWeight, '700',
      'Keyboard focus must activate the same character emphasis.');
  } finally {
    await closeSite(site);
  }
  console.log('PASS: repo link destination, safe new-tab attributes, top-right placement and hover/focus support.');
}

async function testKeyboardAndAccessibility(browser, baseUrl) {
  const site = await openSite(browser, baseUrl, []);
  try {
    const page = site.page;
    for (const id of ['installerDownload', 'finderDownload']) {
      const link = page.locator('#' + id);
      assert.equal(await link.getAttribute('aria-disabled'), 'true');
      assert.equal(await link.getAttribute('href'), null);
      assert.equal(await link.evaluate((element) => element.tabIndex), -1);
      assert.equal(await link.getAttribute('data-release-status'), null);
    }
    assert.equal(await page.locator('#releaseDetails').isVisible(), false);
    assert.equal(await page.locator('#checksumsDownload').isVisible(), false);

    await page.keyboard.press('Tab');
    const focusedId = await page.evaluate(() => document.activeElement.id);
    assert.equal(focusedId, 'helpLink', 'The help link must be the first keyboard navigation item.');
    await page.keyboard.press('Tab');
    assert.equal(await page.evaluate(() => document.activeElement.id), 'repoLink',
      'The repo link must follow Help in the keyboard order.');
    assert.notEqual(focusedId, 'installerDownload');
    assert.notEqual(focusedId, 'finderDownload');
  } finally {
    await closeSite(site);
  }
  console.log('PASS: unavailable download labels remain visible, inert and out of the keyboard tab order.');
}

async function testHelpAndFAQ(browser, baseUrl) {
  const site = await openSite(browser, baseUrl, [], {viewport:{width:1280,height:900}});
  try {
    const page = site.page;
    await page.goto(new URL('help.html', baseUrl).toString(), {waitUntil:'load'});
    assert.equal(await page.title(), 'FartClock Help & FAQ');
    assert.equal(await page.locator('h1').textContent(), 'FartClock help & FAQ');
    assert.equal(await page.locator('meta[property="og:title"]').getAttribute('content'), 'FartClock Help & FAQ');
    assert.ok((await page.locator('meta[property="og:description"]').getAttribute('content')).includes('local-network troubleshooting'));
    assert.equal(await page.locator('link[rel="canonical"]').getAttribute('href'),
      'https://blobbyofficial.github.io/fartclock/help.html');
    assert.equal(await page.locator('details').count() >= 10, true,
      'the help page should expose a useful FAQ rather than a token placeholder');
    assert.equal(await page.locator('#how-it-works').textContent(), 'How it works');
    assert.equal(await page.locator('.how-it-works-list li').count(), 4,
      'the help page should explain the host-to-controller flow in four steps');
    assert.match(await page.locator('.how-it-works-list').innerText(), /same trusted local network/i);
    assert.match(await page.locator('.how-it-works-list').innerText(), /secure pairing code/i);
    assert.match(await page.locator('.how-it-works-note').textContent(), /not available in the published/i);
    assert.match(await page.locator('#release-scope').locator('..').innerText(), /v0\.1\.0-alpha\.1 release is host-only/i);

    const windowsQuestion = page.getByText('Which versions of Windows and devices are supported?', {exact:true});
    const windowsDetails = windowsQuestion.locator('xpath=..');
    assert.equal(await windowsDetails.evaluate(el => el.open), false,
      'FAQ answers should start collapsed to keep the page scannable');
    await windowsQuestion.click();
    assert.equal(await windowsDetails.evaluate(el => el.open), true,
      'FAQ answers should open from their summary');
    assert.match(await windowsDetails.innerText(), /Windows 11 x64/);
    assert.match(await windowsDetails.innerText(), /ARM64/);
    assert.match(await windowsDetails.innerText(), /Android, iPhone, iPad and browser-only phone control are not currently supported/i);

    const offlineQuestion = page.getByText('What if a saved host is offline?', {exact:true});
    const offlineDetails = offlineQuestion.locator('xpath=..');
    await offlineQuestion.click();
    assert.match(await offlineDetails.innerText(), /Villain keeps a saved pairing/i);
    assert.match(await offlineDetails.innerText(), /disabled remote control/i);

    const localActionsQuestion = page.getByText('Which actions stay on the Victim computer?', {exact:true});
    const localActionsDetails = localActionsQuestion.locator('xpath=..');
    await localActionsQuestion.click();
    assert.match(await localActionsDetails.innerText(), /Audio playback, sound-device access, scheduled playback/i);
    assert.match(await localActionsDetails.innerText(), /host-owner trust actions remain on Victim/i);

    const networkQuestion = page.getByText('What network should the two computers use?', {exact:true});
    const networkDetails = networkQuestion.locator('xpath=..');
    await networkQuestion.click();
    assert.match(await networkDetails.innerText(), /Do not turn the firewall off/i);
    assert.match(await networkDetails.innerText(), /router port forwarding/i);

    const uninstallQuestion = page.getByText('What happens to my settings and sounds when I uninstall?', {exact:true});
    const uninstallDetails = uninstallQuestion.locator('xpath=..');
    await uninstallQuestion.click();
    assert.match(await uninstallDetails.innerText(), /normal uninstall preserves the user.s settings and uploaded sounds/i);
    assert.match(await uninstallDetails.innerText(), /No is the default/i);
    assert.match(await uninstallDetails.innerText(), /silent uninstall also preserves data/i);
    assert.match(await uninstallDetails.innerText(), /PURGEUSERDATA/);
    assert.match(await uninstallDetails.innerText(), /%APPDATA%\\FartClock/);

    const supportQuestion = page.getByText('Where can I report a problem?', {exact:true});
    const supportDetails = supportQuestion.locator('xpath=..');
    await supportQuestion.click();
    assert.equal(await supportDetails.locator('a[href="https://github.com/blobbyofficial/fartclock/issues"]').isVisible(), true,
      'the expanded support answer should expose the official issue tracker');

    const externalLinks = await page.locator('a[href^="https://"]').evaluateAll(links => links.map(link => ({
      href: link.href,
      target: link.target,
      rel: link.rel
    })));
    assert.ok(externalLinks.length >= 3, 'FAQ should link to official support and reference pages');
    for (const link of externalLinks) {
      assert.equal(link.target, '_blank', 'external help links should open in a new tab');
      assert.match(link.rel, /noopener/);
      assert.match(link.rel, /noreferrer/);
    }

    for (const viewport of [
      {width:320,height:740},
      {width:390,height:844},
      {width:768,height:1024},
      {width:1280,height:900}
    ]) {
      await page.setViewportSize(viewport);
      const layout = await page.evaluate(() => ({
        viewport: innerWidth,
        document: document.documentElement.scrollWidth,
        body: document.body.scrollWidth,
        main: document.querySelector('.help-main')?.getBoundingClientRect().toJSON(),
        heading: document.querySelector('h1')?.getBoundingClientRect().toJSON()
      }));
      assert.ok(layout.document <= layout.viewport,
        'FAQ must not have horizontal document overflow at ' + viewport.width + 'px: ' + JSON.stringify(layout));
      assert.ok(layout.body <= layout.viewport,
        'FAQ must not have horizontal body overflow at ' + viewport.width + 'px: ' + JSON.stringify(layout));
      assert.ok(layout.main.left >= 0 && layout.main.right <= layout.viewport,
        'FAQ content must stay inside the viewport at ' + viewport.width + 'px.');
      assert.ok(layout.heading.right <= layout.viewport,
        'FAQ title must stay inside the viewport at ' + viewport.width + 'px.');
    }
    await page.reload({waitUntil:'load'});
    await page.keyboard.press('Tab');
    assert.equal(await page.evaluate(() => document.activeElement.className), 'help-home',
      'FAQ keyboard navigation should begin at the download/home link');
    checkDiagnostics(site.diagnostics, 'Help and FAQ');
  } finally {
    await closeSite(site);
  }
  console.log('PASS: Help/FAQ release scope, network/security guidance, privacy, keyboard access and mobile layouts.');
}

async function testReducedMotion(browser, baseUrl) {
  const site = await openSite(browser, baseUrl, [], { reducedMotion: 'reduce' });
  try {
    const behavior = await site.page.evaluate(() => getComputedStyle(document.documentElement).scrollBehavior);
    assert.equal(behavior, 'auto');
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
  await testReferenceLayout(browser, baseUrl);
  await testResponsiveLayouts(browser, baseUrl);
  await testCharacterHover(browser, baseUrl);
  await testRepositoryNavigation(browser, baseUrl);
  await testKeyboardAndAccessibility(browser, baseUrl);
  await testHelpAndFAQ(browser, baseUrl);
  await testReducedMotion(browser, baseUrl);
  console.log('All real-browser website regression checks passed.');
} finally {
  if (browser) await browser.close();
  await new Promise((resolve, reject) => server.close((error) => error ? reject(error) : resolve()));
}
