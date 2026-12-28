import assert from 'node:assert/strict';
import { createReadStream } from 'node:fs';
import { stat } from 'node:fs/promises';
import { createServer } from 'node:http';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { chromium } from 'playwright';

const scriptDirectory = path.dirname(fileURLToPath(import.meta.url));
const repositoryDirectory = path.resolve(scriptDirectory, '../..');
const uiDirectory = path.join(repositoryDirectory, 'internal', 'controller', 'ui');
const staticFailures = [];
const apiRequests = [];
let villainStartupEnabled = false;
let failNextVillainStartupRead = false;
let failNextVillainStartupWrite = false;
let mockPaired = true;
let mockConnection = {
  connected: true,
  remoteControlDisabled: false,
  heartbeatFailures: 0,
  lastAttemptAt: new Date().toISOString(),
  lastSuccessAt: new Date().toISOString()
};
let mockDiscoveryFailure = false;
let mockSavedHostPresent = true;
let mockSecondSavedHostPresent = false;
let mockDiscoveredHosts = [];
let mockSelectedHost = {id: 'test-host', name: 'Test host', address: '127.0.0.1', httpsPort: 47823};
let mockLogoutRequests = 0;
let rejectNextSettingsSave = false;
const mimeTypes = {
  '.html': 'text/html; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.js': 'text/javascript; charset=utf-8',
  '.svg': 'image/svg+xml',
  '.ico': 'image/x-icon'
};

const settings = {
  enabled: true,
  keyboardEnabled: false,
  keyboardKey: 'F8',
  mouseEnabled: false,
  mouseButton: 'left',
  eventTriggers: {
    keyboard: {enabled: false, sound: 'saved-key.wav', cooldownSeconds: 12},
    mouse: {enabled: false, sound: '', cooldownSeconds: 0},
    windowsStartup: {enabled: false, sound: '', cooldownSeconds: 0},
    manualLaunch: {enabled: true, sound: 'saved-manual.wav', cooldownSeconds: 20},
    userSignIn: {enabled: false, sound: '', cooldownSeconds: 0},
    sessionLock: {enabled: false, sound: '', cooldownSeconds: 0},
    sessionUnlock: {enabled: false, sound: '', cooldownSeconds: 0},
    sessionEnding: {enabled: false, sound: '', cooldownSeconds: 0},
    idle: {enabled: false, sound: '', cooldownSeconds: 0, thresholdSeconds: 300},
    activityResumed: {enabled: false, sound: '', cooldownSeconds: 0},
    applicationStart: {enabled: false, sound: '', cooldownSeconds: 0},
    applicationExit: {enabled: false, sound: '', cooldownSeconds: 0}
  },
  triggerScope: 'global',
  allowedApps: ['notepad.exe'],
  excludedApps: [],
  applicationTriggerApps: ['notepad.exe'],
  applicationTriggerExcludedApps: ['blocked.exe'],
  hourlyEnabled: true,
  intervalMilliseconds: 3600000,
  randomInterval: false,
  intervalMinMilliseconds: 1200000,
  intervalMaxMilliseconds: 3600000,
  maxPerHour: 8,
  cooldownSeconds: 30,
  quietHoursEnabled: false,
  quietStart: '22:00',
  quietEnd: '08:00',
  currentSound: 'default.wav',
  volumeProtection: true,
  tintEnabled: false,
  tintColour: '#5b321d',
  tintOpacity: 9,
  tintFadeInMs: 100,
  tintFadeOutMs: 1200,
  tintMonitor: 'all',
  updateMode: 'manual',
  updateChannel: 'stable'
};

const state = {
  version: '0.2.0-dev',
  enabled: true,
  playing: false,
  totalFarts: 42,
  fartsThisHour: 2,
  currentSound: 'default.wav',
  nextFart: null,
  settings,
  sounds: [
    {name: 'default.wav', size: 1024, durationMs: 1200},
    {name: 'remote.wav', size: 2048, durationMs: 900},
    {name: 'user.wav', size: 3072, durationMs: 1400}
  ],
  events: []
};

const mockSettingsByHost = new Map([['test-host', settings]]);

const server = createServer(async (request, response) => {
  if (request.method !== 'GET' && request.method !== 'HEAD') {
    response.writeHead(405, {Allow: 'GET, HEAD'}).end();
    return;
  }

  let pathname;
  try {
    pathname = decodeURIComponent(new URL(request.url ?? '/', 'http://127.0.0.1').pathname);
  } catch {
    response.writeHead(400).end('Bad request');
    return;
  }

  let relativePath;
  if (pathname === '/') relativePath = 'index.html';
  else if (pathname.startsWith('/assets/')) {
    const asset = pathname.slice('/assets/'.length);
    relativePath = ['dashboard.js', 'dashboard.css'].includes(asset)
      ? asset
      : path.join('assets', asset);
  } else {
    response.writeHead(404).end('Not found');
    return;
  }

  const filename = path.resolve(uiDirectory, relativePath);
  const relative = path.relative(uiDirectory, filename);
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
  } catch (error) {
    staticFailures.push({filename, code: error?.code || 'unknown', message: error?.message || String(error)});
    response.writeHead(404).end('Not found');
  }
});

await new Promise((resolve, reject) => {
  server.once('error', reject);
  server.listen(0, '127.0.0.1', resolve);
});

const address = server.address();
if (!address || typeof address === 'string') throw new Error('Could not determine the test server address.');
const baseURL = 'http://127.0.0.1:' + address.port;

const browser = await chromium.launch({headless: true});
try {
  const context = await browser.newContext({isMobile:true,hasTouch:true});
  const page = await context.newPage();
  page.on('pageerror', error => { staticFailures.push({pageError: error.message}); });
  await context.route('**/api/**', async route => {
    const request = route.request();
    const url = new URL(request.url());
    const method = request.method();
    const pageFixture = new URL(request.frame().url()).searchParams.get('fixture') || '';
    const hostStatesFixture = pageFixture === 'host-states';
    const gateFixture = pageFixture === 'gate';
    apiRequests.push({path: url.pathname, method});
    const json = body => route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify(body)
    });

    if (url.pathname === '/api/local/startup' && method === 'GET') {
      if (failNextVillainStartupRead) {
        failNextVillainStartupRead = false;
        await route.fulfill({
          status: 500,
          contentType: 'application/json',
          body: JSON.stringify({error: 'Simulated Villain startup preference read failure.'})
        });
        return;
      }
      await json({enabled: villainStartupEnabled});
      return;
    }
    if (url.pathname === '/api/local/startup' && method === 'POST') {
      const requestBody = request.postDataJSON();
      assert.equal(typeof requestBody.enabled, 'boolean', 'Villain startup API must receive an explicit boolean');
      apiRequests[apiRequests.length - 1].enabled = requestBody.enabled;
      if (failNextVillainStartupWrite) {
        failNextVillainStartupWrite = false;
        await route.fulfill({
          status: 500,
          contentType: 'application/json',
          body: JSON.stringify({error: 'Simulated Villain startup preference write failure.'})
        });
        return;
      }
      villainStartupEnabled = requestBody.enabled;
      await json({enabled: villainStartupEnabled});
      return;
    }
    if (url.pathname === '/api/local/status') {
      const paired = hostStatesFixture || gateFixture ? mockPaired : true;
      const selectedHost = hostStatesFixture || gateFixture
        ? {...mockSelectedHost}
        : {id: 'test-host', name: 'Test host', address: '127.0.0.1', httpsPort: 47823};
      await json({
        selectedHost: paired ? selectedHost : null,
        villainVersion: '0.4.2-test',
        paired,
        connection: {...mockConnection}
      });
      return;
    }
    if (url.pathname === '/api/logout' && method === 'POST') {
      mockLogoutRequests += 1;
      await route.fulfill({
        status: 502,
        contentType: 'application/json',
        body: JSON.stringify({error: 'Victim did not confirm logout. Villain has kept the saved pairing and local credential; the host-side approval status is unknown until it can be checked again.'})
      });
      return;
    }
    if (url.pathname === '/api/local/forget' && method === 'POST') {
      const requestBody = request.postDataJSON();
      assert.equal(requestBody.id, 'test-host');
      mockSavedHostPresent = false;
      mockPaired = false;
      await json({ok: true});
      return;
    }
    if (url.pathname === '/api/local/scan' && method === 'POST') {
      await json({
        hosts: mockDiscoveredHosts,
        savedHosts: [
          ...(mockSavedHostPresent ? [{
            id: 'test-host', name: 'Test host', address: '127.0.0.1',
            version: '0.2.0-dev', httpsPort: 47823,
            tlsName: 'fartclock-testhost.local', tlsFingerprint: 'a'.repeat(64),
            paired: true
          }] : []),
          ...(mockSecondSavedHostPresent ? [{
            id: 'second-host', name: 'Kitchen PC', address: '192.168.1.21',
            version: '0.2.0-dev', httpsPort: 47823,
            tlsName: 'fartclock-secondhost.local', tlsFingerprint: 'e'.repeat(64),
            paired: true
          }] : [])
        ],
        error: mockDiscoveryFailure ? (typeof mockDiscoveryFailure === 'string' ? mockDiscoveryFailure : 'Simulated discovery service unavailable.') : ''
      });
      return;
    }
    if (url.pathname === '/api/local/select' && method === 'POST') {
      const requestBody = request.postDataJSON();
      apiRequests[apiRequests.length - 1].hostID = requestBody.id;
      const selectedHost = mockDiscoveredHosts.find(host => host.id === requestBody.id);
      assert.ok(selectedHost, 'Villain may only select a host from the current discovery list');
      const paired = (requestBody.id === 'test-host' && mockSavedHostPresent) ||
        (requestBody.id === 'second-host' && mockSecondSavedHostPresent);
      mockPaired = paired;
      mockSelectedHost = {
        id: selectedHost.id,
        name: selectedHost.name,
        address: selectedHost.address || selectedHost.host,
        httpsPort: selectedHost.httpsPort
      };
      await json({
        paired,
        host: {
          name: selectedHost.name,
          address: selectedHost.address || selectedHost.host,
          httpsPort: selectedHost.httpsPort
        }
      });
      return;
    }
    if (url.pathname === '/api/local/disconnect' && method === 'POST') {
      mockPaired = false;
      await json({ok: true});
      return;
    }
    if (url.pathname === '/api/state' && method === 'GET') {
      const selectedHostID = hostStatesFixture ? mockSelectedHost.id : 'test-host';
      const hostSettings = mockSettingsByHost.get(selectedHostID) || settings;
      await json({...state, currentSound: hostSettings.currentSound, settings: hostSettings});
      return;
    }
    if (url.pathname === '/api/connect' && method === 'GET') {
      await json({url: 'https://test-host.local:47823', hostname: 'Test host'});
      return;
    }
    if (url.pathname === '/api/update/status' && method === 'GET') {
      await json({checked: true, result: {available: false, current: state.version}});
      return;
    }
    if (url.pathname === '/api/settings' && method === 'POST') {
      const requestBody = request.postDataJSON();
      apiRequests[apiRequests.length - 1].settings = requestBody.settings;
      if (rejectNextSettingsSave) {
        rejectNextSettingsSave = false;
        await route.fulfill({
          status: 500,
          contentType: 'application/json',
          body: JSON.stringify({error: 'Simulated remote settings save failure.'})
        });
        return;
      }
      if (requestBody.settings.intervalMinMilliseconds > requestBody.settings.intervalMaxMilliseconds) {
        await route.fulfill({
          status: 400,
          contentType: 'application/json',
          body: JSON.stringify({error: 'random interval must be between 1 millisecond and the maximum supported timer duration, with maximum greater than or equal to minimum'})
        });
        return;
      }
      const selectedHostID = hostStatesFixture ? mockSelectedHost.id : 'test-host';
      const hostSettings = mockSettingsByHost.get(selectedHostID) || settings;
      Object.assign(hostSettings, requestBody.settings);
      state.settings = hostSettings;
      state.currentSound = hostSettings.currentSound;
      await json({settings: hostSettings});
      return;
    }
    if (url.pathname === '/api/local/heartbeat' && method === 'POST') {
      if (!mockConnection.connected || mockConnection.remoteControlDisabled) {
        await route.fulfill({
          status: 502,
          contentType: 'application/json',
          body: JSON.stringify({error: mockConnection.remoteControlDisabled
            ? 'The host owner has disabled remote control.'
            : 'The paired host could not be reached.'})
        });
        return;
      }
      await json({ok: true});
      return;
    }
    await route.fulfill({status: 404, contentType: 'application/json', body: JSON.stringify({error: 'Unexpected test API route'})});
  });

  await page.goto(baseURL, {waitUntil: 'domcontentloaded'});
  const touchEnvironment = await page.evaluate(() => ({
    coarsePointer: matchMedia('(pointer:coarse)').matches,
    maxTouchPoints: navigator.maxTouchPoints
  }));
  assert.equal(touchEnvironment.coarsePointer, true,
    'Villain dashboard tests must exercise coarse-pointer CSS rules');
  assert.ok(touchEnvironment.maxTouchPoints > 0,
    'Villain dashboard tests must expose touch input');
  await page.locator('#appShell:not([hidden])').waitFor({state: 'visible', timeout: 10000});
  await page.waitForFunction(() => document.querySelector('#versionText')?.textContent === 'Villain v0.4.2-test');

  const scopeCopy = await page.locator('#controllerSettingsScopeNotice').innerText();
  assert.match(scopeCopy, /Controlling the selected Victim host/i);
  assert.match(scopeCopy, /Schedule, Triggers, Sound Library and Screen & audio changes are applied there/i);
  assert.match(scopeCopy, /This Startup setting and your saved-host list belong to Villain on this computer/i);
  assert.match(scopeCopy, /Pairing approval and trusted-device management stay on Victim/i);
  assert.equal(await page.locator('#installedVersionLabel').innerText(), 'HOST VERSION',
    'Villain updates must identify the remote host version rather than its own executable version');
  assert.match(await page.locator('#view-updates').innerText(),
    /These controls check and install updates for the selected FartClock Victim computer/i);
  assert.match(await page.locator('#view-updates').innerText(),
    /They do not update FartClock Villain on this computer/i);
  assert.match(await page.locator('#villainSelfUpdateNote').innerText(),
    /Download the latest FartClock-Villain\.zip.*verify its SHA-256 checksum.*exit Villain.*replace the files in the same/i);
  assert.match(await page.locator('#villainSelfUpdateNote').innerText(),
    /saved hosts, protected credentials and local logs are stored separately/i);
  assert.equal(await page.locator('#villainReleasesLink').getAttribute('href'),
    'https://github.com/blobbyofficial/fartclock/releases');
  assert.equal(await page.locator('#installedVersion').innerText(), 'Host v0.2.0-dev');
  const startupNavigation = page.locator('#startupNav');
  await startupNavigation.waitFor({state: 'visible'});
  failNextVillainStartupRead = true;
  await startupNavigation.click();
  const startupPanel = page.locator('#view-startup');
  await startupPanel.waitFor({state: 'visible'});
  const startupSwitch = page.locator('#startupEnabled');
  await startupSwitch.waitFor({state: 'attached'});
  await page.waitForFunction(() =>
    document.querySelector('#startupStatus')?.textContent.includes('Startup preference could not be read: Simulated Villain startup preference read failure.')
  );
  assert.equal(await startupSwitch.isDisabled(), true,
    'Villain startup control must be disabled while its actual Windows state is unknown');
  const retryStartupRead = page.locator('#retryStartupRead');
  assert.equal(await retryStartupRead.isVisible(), true,
    'an unreadable Villain startup preference should expose a direct Retry check action');
  await retryStartupRead.click();
  await page.waitForFunction(() =>
    !document.querySelector('#startupEnabled')?.disabled &&
    document.querySelector('#retryStartupRead')?.hidden === true
  );
  assert.equal(await startupSwitch.isChecked(), false, 'Villain automatic startup must default off');
  assert.equal(await page.locator('#startupAppTitle').innerText(), 'Start Villain with Windows');
  const setStartup = async checked => startupSwitch.evaluate((input, value) => {
    input.checked = value;
    input.dispatchEvent(new Event('change', {bubbles: true}));
  }, checked);
  failNextVillainStartupWrite = true;
  await setStartup(true);
  await page.waitForFunction(() => document.querySelector('#startupEnabled')?.checked === false &&
    document.querySelector('#startupStatus')?.textContent.includes('Could not change startup preference: Simulated Villain startup preference write failure.'));
  assert.equal(villainStartupEnabled, false,
    'a failed Villain startup write must leave the stored preference unchanged');
  assert.equal(await startupSwitch.isDisabled(), false,
    'a failed Villain startup write must leave the setting available for retry');
  await setStartup(true);
  await page.waitForFunction(() => document.querySelector('#startupEnabled')?.checked === true &&
    document.querySelector('#startupStatus')?.textContent.includes('without opening a browser'));
  assert.equal(villainStartupEnabled, true, 'Villain startup setting should be enabled independently');
  await setStartup(false);
  await page.waitForFunction(() => document.querySelector('#startupEnabled')?.checked === false &&
    document.querySelector('#startupStatus')?.textContent.includes('will only start when you launch it yourself'));
  assert.equal(villainStartupEnabled, false, 'Villain startup setting should be disabled again');
  const startupWrites = apiRequests.filter(item => item.path === '/api/local/startup' && item.method === 'POST');
  assert.deepEqual(startupWrites.map(item => item.enabled), [true, true, false],
    'Villain startup page must send the failed enable attempt, successful retry and explicit disable in order');
  assert.equal(apiRequests.some(item => item.path === '/api/host/startup'), false,
    'Villain must never change the Victim startup preference');

  await page.locator('.nav-item[data-view="triggers"]').click();
  await page.locator('[data-event-trigger-enabled="windowsStartup"]').waitFor({state: 'attached'});
  const sessionEndingHelp = await page.locator('[data-event-trigger-row="sessionEnding"]').innerText();
  assert.match(sessionEndingHelp, /best-effort attempt/i);
  assert.match(sessionEndingHelp, /Windows may stop FartClock or audio before it finishes/i);
  assert.match(sessionEndingHelp, /never delays shutdown/i);
  const setCheckbox = async (selector, checked = true) => page.locator(selector).evaluate((input, value) => {
    if (input.disabled) throw new Error('Cannot change disabled checkbox: ' + input.dataset.eventTriggerEnabled);
    input.checked = value;
    input.dispatchEvent(new Event('change', {bubbles: true}));
  }, checked);

  assert.equal(await page.locator('[data-event-trigger-enabled="windowsStartup"]').isChecked(), false);
  const manualLaunch = page.locator('[data-event-trigger-enabled="manualLaunch"]');
  assert.equal(await manualLaunch.isChecked(), true, 'saved manual-launch preference should remain visible');
  assert.equal(await manualLaunch.isDisabled(), true, 'manual launch must depend on Windows startup');
  assert.equal(await page.locator('[data-trigger-override="userSignIn"] select').isDisabled(), true);

  await setCheckbox('[data-event-trigger-enabled="windowsStartup"]');
  assert.equal(await manualLaunch.isDisabled(), false, 'manual-launch preference should unlock with Windows startup');
  await setCheckbox('[data-event-trigger-enabled="userSignIn"]');
  await setCheckbox('[data-event-trigger-enabled="idle"]');
  await setCheckbox('[data-event-trigger-enabled="applicationStart"]');
  await setCheckbox('[data-event-trigger-enabled="applicationExit"]');
  await page.locator('#idleAfterSeconds').fill('900');
  await page.locator('#applicationTriggerApps').fill('notepad.exe\ncalc.exe');
  await page.locator('#applicationTriggerExcludedApps').fill('blocked.exe\nprivate.exe');
  assert.equal(await page.locator('#idleAfterSeconds').isDisabled(), false);
  assert.equal(await page.locator('#applicationTriggerApps').isDisabled(), false);

  await setCheckbox('#keyboardEnabled');
  await page.locator('#keyboardKey').selectOption('F9');
  await page.locator('.trigger-overrides-details > summary').click();
  const keyboardOverride = page.locator('[data-trigger-override="keyboard"]');
  assert.equal(await keyboardOverride.locator('select').isDisabled(), false);
  await keyboardOverride.locator('[data-trigger-sound]').selectOption('user.wav');
  await keyboardOverride.locator('[data-trigger-cooldown]').fill('27');
  const startupOverride = page.locator('[data-trigger-override="windowsStartup"]');
  await startupOverride.locator('[data-trigger-sound]').selectOption('remote.wav');
  await startupOverride.locator('[data-trigger-cooldown]').fill('45');

  await page.locator('#saveTriggers').click();
  await page.getByText('Settings saved on this computer.').waitFor({state: 'visible'});
  const saved = apiRequests.find(item => item.path === '/api/settings' && item.method === 'POST')?.settings;
  assert.ok(saved, 'Villain should send trigger settings to the paired Victim');
  assert.equal(saved.keyboardEnabled, true);
  assert.equal(saved.keyboardKey, 'F9');
  assert.equal(saved.eventTriggers.keyboard.enabled, true);
  assert.equal(saved.eventTriggers.keyboard.sound, 'user.wav');
  assert.equal(saved.eventTriggers.keyboard.cooldownSeconds, 27);
  assert.equal(saved.eventTriggers.windowsStartup.enabled, true);
  assert.equal(saved.eventTriggers.windowsStartup.sound, 'remote.wav');
  assert.equal(saved.eventTriggers.windowsStartup.cooldownSeconds, 45);
  assert.equal(saved.eventTriggers.manualLaunch.enabled, true);
  assert.equal(saved.eventTriggers.userSignIn.enabled, true);
  assert.equal(saved.eventTriggers.idle.enabled, true);
  assert.equal(saved.eventTriggers.idle.thresholdSeconds, 900);
  assert.equal(saved.eventTriggers.applicationStart.enabled, true);
  assert.equal(saved.eventTriggers.applicationExit.enabled, true);
  assert.deepEqual(saved.applicationTriggerApps, ['notepad.exe', 'calc.exe']);
  assert.deepEqual(saved.applicationTriggerExcludedApps, ['blocked.exe', 'private.exe']);
  assert.equal(saved.eventTriggers.mouse.sound, '');
  assert.equal(saved.eventTriggers.sessionLock.enabled, false);

  await page.locator('.nav-item[data-view="schedule"]').click();
  const limitCopy = await page.locator('#view-schedule').innerText();
  assert.match(limitCopy, /global cooldown and hourly cap apply to manual playback/i);
  assert.match(limitCopy, /per-trigger cooldown adds extra spacing/i);
  assert.match(limitCopy, /do not clamp the timed scheduler/i);

  // Verify every visible Villain section at phone, tablet and landscape sizes.
  // The navigation strip may scroll horizontally; the document and page
  // controls themselves must remain within the viewport.
  const availableViews = await page.locator('.nav-item:not([hidden])').evaluateAll(items =>
    items.map(item => item.dataset.view)
  );
  const responsiveViewports = [
    {label:'phone portrait 320px', width:320, height:740},
    {label:'phone portrait 360px', width:360, height:800},
    {label:'phone portrait 390px', width:390, height:844},
    {label:'phone landscape', width:844, height:390},
    {label:'tablet portrait', width:768, height:1024},
    {label:'tablet landscape', width:1024, height:768},
    {label:'desktop standard', width:1280, height:900},
    {label:'desktop wide', width:1920, height:1080}
  ];
  for (const viewport of responsiveViewports) {
    await page.setViewportSize({width:viewport.width,height:viewport.height});
    const orientation = await page.evaluate(() => matchMedia('(orientation: landscape)').matches);
    assert.equal(orientation, viewport.width > viewport.height,
      viewport.label + ' must use the matching CSS orientation');
    for (const view of availableViews) {
      await page.locator('.nav-item[data-view="' + view + '"]').click();
      await page.waitForFunction(name =>
        document.querySelector('#view-' + name)?.classList.contains('active') &&
        document.querySelector('.nav-item[data-view="' + name + '"]')?.getAttribute('aria-current') === 'page',
      view);
      const layout = await page.evaluate(() => {
        const activeView = document.querySelector('.view.active');
        const controls = [...(activeView?.querySelectorAll('button,input,select,textarea') || [])]
          .filter(element => element.getClientRects().length && getComputedStyle(element).visibility !== 'hidden')
          .map(element => {
            const rect = element.getBoundingClientRect();
            return {
              tag: element.tagName.toLowerCase(),
              id: element.id,
              label: element.getAttribute('aria-label') || element.textContent.trim().slice(0,35),
              left: Math.round(rect.left * 100) / 100,
              right: Math.round(rect.right * 100) / 100
            };
          });
        const tapTargets = [...document.querySelectorAll('button,select,input:not([type=checkbox]):not([type=radio]):not([type=file]):not([type=hidden]),textarea,label.switch')]
          .filter(element => element.getClientRects().length &&
            !element.closest('[hidden]') && getComputedStyle(element).visibility !== 'hidden')
          .map(element => {
            const rect = element.getBoundingClientRect();
            return {
              tag: element.tagName.toLowerCase(),
              id: element.id,
              label: element.getAttribute('aria-label') || element.textContent.trim().slice(0,35),
              width: Math.round(rect.width * 100) / 100,
              height: Math.round(rect.height * 100) / 100
            };
          });
        return {
          viewport: innerWidth,
          viewportHeight: innerHeight,
          documentWidth: document.documentElement.scrollWidth,
          bodyWidth: document.body.scrollWidth,
          activeView: activeView?.id,
          outOfBoundsControls: controls.filter(item => item.left < -1 || item.right > innerWidth + 1),
          tapTargets
        };
      });
      assert.ok(layout.documentWidth <= viewport.width,
        view + ' view overflows the ' + viewport.label + ' viewport: ' + JSON.stringify(layout));
      assert.ok(layout.bodyWidth <= viewport.width,
        view + ' view makes the body wider than ' + viewport.label + ': ' + JSON.stringify(layout));
      assert.deepEqual(layout.outOfBoundsControls, [],
        view + ' view has controls outside ' + viewport.label + ': ' + JSON.stringify(layout.outOfBoundsControls));
      for (const target of layout.tapTargets) {
        assert.ok(target.height >= 44,
          view + ' has a tap target below 44px at ' + viewport.label + ': ' + JSON.stringify(target));
        assert.ok(target.width >= 40,
          view + ' has a tap target narrower than 40px at ' + viewport.label + ': ' + JSON.stringify(target));
      }
    }

    const navigationTargets = await page.locator('.nav-item:not([hidden])').evaluateAll(items =>
      items.map(item => ({
        view: item.dataset.view,
        height: item.getBoundingClientRect().height
      }))
    );
    for (const target of navigationTargets) {
      assert.ok(target.height >= 44,
        target.view + ' navigation target is only ' + target.height + 'px high in ' + viewport.label);
    }
  }

  // Keep the notice in its actual Overview view while exercising the
  // changing connection state; the other views intentionally hide it.
  await page.locator('.nav-item[data-view="overview"]').click();

  // Prolonged host outage: keep the saved pairing and give the user a
  // clear offline state plus an explicit retry action.
  mockConnection = {
    connected: false, remoteControlDisabled: false, heartbeatFailures: 4,
    lastAttemptAt: new Date().toISOString(), lastSuccessAt: new Date(Date.now() - 90000).toISOString()
  };
  await page.waitForFunction(() => {
    const notice = document.querySelector('#controllerConnectionNotice');
    return notice && !notice.hidden && notice.getClientRects().length > 0 &&
      document.querySelector('#controllerConnectionNoticeTitle')?.textContent === 'Host is unreachable';
  }, null, {timeout: 20000});
  assert.match(await page.locator('#controllerConnectionNoticeText').innerText(),
    /host is running and both devices can reach each other/i);
  const reconnectHelp = page.locator('#controllerReconnectHelp');
  assert.equal(await reconnectHelp.isVisible(), true,
    'the connected controller should expose extra troubleshooting after a sustained outage');
  assert.equal(await reconnectHelp.getAttribute('open'), '',
    'the detailed network help should expand automatically on the transition to offline');
  const reconnectHelpText = await reconnectHelp.innerText();
  assert.match(reconnectHelpText, /same trusted home or private network/i);
  assert.match(reconnectHelpText, /Guest Wi-Fi, client isolation and some VPNs/i);
  assert.match(reconnectHelpText, /allow FartClock through Windows Firewall on private networks/i);
  assert.match(reconnectHelpText, /Do not turn the firewall off/i);
  assert.match(reconnectHelpText, /Do not expose FartClock through router port forwarding/i);
  await reconnectHelp.locator('summary').click();
  assert.equal(await reconnectHelp.getAttribute('open'), null,
    'users must be able to collapse the troubleshooting guidance while offline');
  assert.equal(await page.locator('#logoutButton').isHidden(), false,
    'an offline host must not silently erase the controller session or hide its logout action');
  await page.locator('#logoutButton').click();
  await page.waitForFunction(() =>
    document.querySelector('#toast')?.textContent.includes('Victim did not confirm logout')
  );
  assert.equal(mockLogoutRequests, 1, 'offline logout should make one remote revocation attempt');
  assert.equal(mockPaired, true, 'an unconfirmed logout must retain the local paired session');
  assert.equal(await page.locator('#statusPill').textContent().then(s => s.includes('Host offline')), true,
    'failed logout must leave the host visibly offline rather than pretend it was revoked');
  await page.locator('#retryControllerConnection').click();
  await page.waitForFunction(() =>
    document.querySelector('#controllerConnectionNoticeTitle')?.textContent === 'Host is unreachable' &&
    document.querySelector('#retryControllerConnection')?.disabled === false
  );

  // A host-side 403 is a policy state, not a network outage. Pairing is kept
  // and the UI explains that the host owner must re-enable remote control.
  mockConnection.remoteControlDisabled = true;
  await page.locator('#retryControllerConnection').click();
  await page.waitForFunction(() =>
    document.querySelector('#controllerConnectionNoticeTitle')?.textContent === 'Remote control is disabled on the host' &&
    document.querySelector('#retryControllerConnection')?.disabled === false
  );
  assert.match(await page.locator('#controllerConnectionNoticeText').innerText(),
    /host owner has turned remote control off/i);
  assert.match(await page.locator('#controllerConnectionNoticeText').innerText(),
    /saved pairing remains on this computer/i);
  assert.equal(await reconnectHelp.isHidden(), true,
    'network troubleshooting should not be presented as the fix when remote control is deliberately disabled');

  // Re-enabling remote access restores the existing pairing without requiring
  // another pairing flow or discarding saved-host data.
  mockConnection.connected = true;
  mockConnection.remoteControlDisabled = false;
  mockConnection.heartbeatFailures = 0;
  mockConnection.lastAttemptAt = new Date().toISOString();
  mockConnection.lastSuccessAt = new Date().toISOString();
  await page.locator('#retryControllerConnection').click();
  try {
    await page.waitForFunction(() =>
      document.querySelector('#statusPill')?.textContent.includes('Host connected') &&
      document.querySelector('#controllerConnectionNotice')?.hidden === true &&
      document.querySelector('#controllerReconnectHelp')?.hidden === true,
      null, {timeout: 10000}
    );
  } catch (error) {
    const uiState = await page.evaluate(() => ({
      appShellHidden: document.querySelector('#appShell')?.hidden,
      activeView: document.querySelector('.view.active')?.id,
      statusText: document.querySelector('#statusPill')?.textContent,
      statusClasses: document.querySelector('#statusPill')?.className,
      noticeHidden: document.querySelector('#controllerConnectionNotice')?.hidden,
      noticeTitle: document.querySelector('#controllerConnectionNoticeTitle')?.textContent,
      noticeText: document.querySelector('#controllerConnectionNoticeText')?.textContent,
      retryDisabled: document.querySelector('#retryControllerConnection')?.disabled
    }));
    throw new Error('Villain did not render the recovered host state. Mock connection=' +
      JSON.stringify(mockConnection) + ' UI=' + JSON.stringify(uiState) + ' ' + error.message);
  }
  assert.equal(mockPaired, true, 'recovery must retain the original paired session');

  // Discovery failure must not erase the saved-host list. A saved but
  // undiscovered secure host remains visible and can be retried later.
  mockPaired = false;
  mockDiscoveryFailure = true;
  const discoveryPage = await context.newPage();
  discoveryPage.on('pageerror', error => staticFailures.push('discovery pageerror: ' + error.message));
  await discoveryPage.goto(baseURL + '?fixture=gate', {waitUntil: 'domcontentloaded'});
  await discoveryPage.waitForFunction(() =>
    document.querySelector('#controllerStatus')?.textContent.includes('Simulated discovery service unavailable.')
  );
  assert.equal(await discoveryPage.locator('#controllerGate').isHidden(), false,
    'an unpaired controller should remain on its host-selection gate when discovery fails');
  assert.equal(await discoveryPage.locator('#controllerNetworkHelp').getAttribute('open'), '',
    'local-network troubleshooting should expand automatically when discovery reports an error');
  assert.match(await discoveryPage.locator('#controllerHostList').innerText(),
    /Saved, paired host · not discovered in this scan/i);
  assert.equal(await discoveryPage.locator('[data-controller-select="test-host"]').isDisabled(), false,
    'saved secure host must remain selectable after a failed discovery scan');
  assert.equal(await discoveryPage.locator('#controllerScan').isDisabled(), false,
    'discovery scan control must recover after a failed scan');
  await discoveryPage.locator('#controllerScan').click();
  await discoveryPage.waitForFunction(() =>
    document.querySelector('#controllerStatus')?.textContent.includes('Simulated discovery service unavailable.')
  );
  assert.match(await discoveryPage.locator('#controllerHostList').innerText(),
    /Saved, paired host · not discovered in this scan/i);
  discoveryPage.once('dialog', dialog => {
    assert.equal(dialog.type(), 'confirm');
    assert.match(dialog.message(), /does not revoke this controller on the Victim host/i);
    dialog.accept();
  });
  await discoveryPage.locator('[data-controller-forget="test-host"]').click();
  await discoveryPage.waitForFunction(() =>
    !document.querySelector('#controllerHostList')?.textContent.includes('Test host')
  );
  assert.equal(mockLogoutRequests, 1,
    'Forgetting an offline saved host must not be reported as a remote logout or revocation');
  assert.equal(await discoveryPage.locator('#controllerScan').isDisabled(), false);
  await discoveryPage.close();

  // An empty but successful scan should also reveal the network guidance.
  mockSavedHostPresent = false;
  mockDiscoveryFailure = false;
  mockDiscoveredHosts = [];
  const emptyDiscoveryPage = await context.newPage();
  emptyDiscoveryPage.on('pageerror', error => staticFailures.push('empty-discovery pageerror: ' + error.message));
  await emptyDiscoveryPage.goto(baseURL + '?fixture=gate', {waitUntil: 'domcontentloaded'});
  await emptyDiscoveryPage.waitForFunction(() =>
    document.querySelector('#controllerStatus')?.textContent.includes('No hosts found.')
  );
  assert.equal(await emptyDiscoveryPage.locator('#controllerNetworkHelp').getAttribute('open'), '',
    'an empty successful scan should reveal local-network troubleshooting automatically');
  assert.match(await emptyDiscoveryPage.locator('#controllerNetworkHelp').innerText(), /same trusted home or private network/i);
  assert.match(await emptyDiscoveryPage.locator('#controllerHostList').innerText(), /No FartClock hosts were found/i);
  await emptyDiscoveryPage.close();
  mockSavedHostPresent = true;

  // Discovery records are labels, not trusted identities. The picker must
  // distinguish a saved paired host, a first-time host and malformed identity
  // data, and must not enable selection for an invalid HTTPS identity.
  mockSavedHostPresent = true;
  mockSecondSavedHostPresent = true;
  mockDiscoveryFailure = false;
  mockDiscoveredHosts = [
    {
      id: 'test-host', name: 'Test host', address: '127.0.0.1',
      version: '0.2.0-dev', httpPort: 47821, httpsPort: 47823,
      tlsName: 'fartclock-testhost.local', tlsFingerprint: 'a'.repeat(64)
    },
    {
      id: 'second-host', name: 'Kitchen PC', address: '192.168.1.21',
      version: '0.2.0-dev', httpPort: 47821, httpsPort: 47823,
      tlsName: 'fartclock-secondhost.local', tlsFingerprint: 'e'.repeat(64)
    },
    {
      id: 'new-host', name: 'New host', address: '192.168.1.20',
      version: '0.2.0-dev', httpPort: 47821, httpsPort: 47823,
      tlsName: 'fartclock-newhost.local', tlsFingerprint: 'b'.repeat(64)
    },
    {
      id: 'untrusted-host', name: 'Untrusted host', address: '192.168.1.99',
      version: '0.2.0-dev', httpPort: 47821, httpsPort: 47823,
      tlsName: 'fartclock-untrustedhost.local', tlsFingerprint: 'not-a-certificate-fingerprint'
    },
    {
      id: 'wrong-identity', name: 'Wrong identity host', address: '192.168.1.98',
      version: '0.2.0-dev', httpPort: 47821, httpsPort: 47823,
      tlsName: 'attacker.invalid', tlsFingerprint: 'c'.repeat(64)
    },
    {
      id: 'case-mismatch', name: 'Case mismatch host', address: '192.168.1.97',
      version: '0.2.0-dev', httpPort: 47821, httpsPort: 47823,
      tlsName: 'FARTCLOCK-CASEMISMATCH.local', tlsFingerprint: 'd'.repeat(64)
    },
    {
      id: 'long-host-123',
      name: 'FartClockLongHost' + 'namewithoutspaces'.repeat(8),
      address: '192.168.' + '1234567890'.repeat(12),
      version: '0.2.0-' + 'developmentbuild'.repeat(5),
      httpPort: 47821,
      httpsPort: 47823,
      tlsName: 'fartclock-longhost123.local',
      tlsFingerprint: 'f'.repeat(64)
    }
  ];
  const secondHostSettings = JSON.parse(JSON.stringify(settings));
  secondHostSettings.tintEnabled = true;
  secondHostSettings.currentSound = 'remote.wav';
  mockSettingsByHost.set('second-host', secondHostSettings);
  const hostStatesPage = await context.newPage();
  hostStatesPage.on('pageerror', error => staticFailures.push('host-state pageerror: ' + error.message));
  await hostStatesPage.goto(baseURL + '?fixture=host-states', {waitUntil: 'domcontentloaded'});
  await hostStatesPage.waitForFunction(() =>
    document.querySelector('#controllerHostList')?.textContent.includes('Case mismatch host')
  );
  const hostText = await hostStatesPage.locator('#controllerHostList').innerText();
  const networkHelp = hostStatesPage.locator('#controllerNetworkHelp');
  assert.equal(await networkHelp.locator('summary').textContent(), "Can't find your host? Check the local network");
  assert.equal(await networkHelp.getAttribute('open'), null,
    'network help should remain collapsed while valid live hosts are available');
  await networkHelp.locator('summary').click();
  const networkHelpText = await networkHelp.innerText();
  assert.match(networkHelpText, /same trusted home or private network/i);
  assert.match(networkHelpText, /Guest Wi-Fi, client isolation, some VPNs/i);
  assert.match(networkHelpText, /allow FartClock through Windows Firewall on private networks/i);
  assert.match(networkHelpText, /Do not turn the firewall off/i);
  assert.match(networkHelpText, /does not need public internet access or router port forwarding/i);
  assert.match(networkHelpText, /does not prove which of these conditions is responsible/i);
  assert.equal(await networkHelp.locator('ul li').count(), 4,
    'network troubleshooting should show four short, actionable checks');
  assert.match(hostText, /Saved, paired host · rediscovered; certificate pin checked on connect/i);
  assert.equal(await hostStatesPage.locator('.controller-host[data-host-state="saved-paired"]').count(), 2,
    'both saved paired hosts must be listed as distinct rediscovered devices');
  assert.match(hostText, /Discovered host · not yet paired; TLS identity and certificate pin checked on connect/i);
  assert.match(hostText, /Untrusted discovery record · invalid or incomplete HTTPS identity; cannot connect/i);
  const originalHostStatesViewport = hostStatesPage.viewportSize();
  const longHostRow = hostStatesPage.locator('.controller-host').filter({
    has: hostStatesPage.locator('[data-controller-select="long-host-123"]')
  });
  assert.equal(await longHostRow.count(), 1,
    'the host picker should retain a host with unusually long name/address/version fields');
  assert.match(await longHostRow.innerText(), /FartClockLongHost/);
  for (const viewport of [{width:320,height:740},{width:390,height:844}]) {
    await hostStatesPage.setViewportSize(viewport);
    const layout = await hostStatesPage.evaluate(() => ({
      viewport: innerWidth,
      document: document.documentElement.scrollWidth,
      body: document.body.scrollWidth,
      row: document.querySelector('[data-controller-select="long-host-123"]')?.closest('.controller-host')?.getBoundingClientRect().toJSON()
    }));
    assert.ok(layout.document <= layout.viewport,
      'long host data must not overflow the document at ' + viewport.width + 'px: ' + JSON.stringify(layout));
    assert.ok(layout.body <= layout.viewport,
      'long host data must not overflow the body at ' + viewport.width + 'px: ' + JSON.stringify(layout));
    assert.ok(layout.row && layout.row.left >= 0 && layout.row.right <= layout.viewport,
      'long host card must stay inside the viewport at ' + viewport.width + 'px: ' + JSON.stringify(layout));
  }
  const longDiscoveryError = 'Discovery failed: ' + 'network-diagnostic-without-spaces-'.repeat(12);
  mockDiscoveryFailure = longDiscoveryError;
  await hostStatesPage.locator('#controllerScan').click();
  await hostStatesPage.waitForFunction(expected =>
    document.querySelector('#controllerStatus')?.textContent === expected,
    longDiscoveryError
  );
  for (const viewport of [{width:320,height:740},{width:390,height:844}]) {
    await hostStatesPage.setViewportSize(viewport);
    const statusLayout = await hostStatesPage.evaluate(() => ({
      viewport: innerWidth,
      document: document.documentElement.scrollWidth,
      body: document.body.scrollWidth,
      status: document.querySelector('#controllerStatus')?.getBoundingClientRect().toJSON()
    }));
    assert.ok(statusLayout.document <= statusLayout.viewport,
      'long discovery errors must not overflow the document at ' + viewport.width + 'px');
    assert.ok(statusLayout.body <= statusLayout.viewport,
      'long discovery errors must not overflow the body at ' + viewport.width + 'px');
    assert.ok(statusLayout.status && statusLayout.status.right <= statusLayout.viewport,
      'long discovery errors must stay within the viewport at ' + viewport.width + 'px');
  }
  mockDiscoveryFailure = false;
  await hostStatesPage.locator('#controllerScan').click();
  await hostStatesPage.waitForFunction(() =>
    document.querySelector('#controllerStatus')?.textContent.includes('Found 7 host(s).')
  );
  if (originalHostStatesViewport) await hostStatesPage.setViewportSize(originalHostStatesViewport);
  assert.equal(await hostStatesPage.locator('[data-controller-select="new-host"]').isDisabled(), false,
    'a new host with a complete expected HTTPS identity should be selectable for a pinned TLS handshake');
  assert.equal(await hostStatesPage.locator('[data-controller-select="untrusted-host"]').isDisabled(), true,
    'a malformed certificate fingerprint must disable host selection');
  assert.equal(await hostStatesPage.locator('[data-controller-select="wrong-identity"]').isDisabled(), true,
    'a TLS name that does not match the stable host identity must disable host selection');
  assert.equal(await hostStatesPage.locator('[data-controller-select="case-mismatch"]').isDisabled(), true,
    'a case-mismatched TLS hostname must not be normalised into a trusted identity');
  assert.match(await hostStatesPage.locator('.controller-card').innerText(), /Discovery is not proof of identity/i);
  await hostStatesPage.locator('[data-controller-select="test-host"]').click();
  await hostStatesPage.waitForFunction(() => !document.querySelector('#appShell').hidden);
  assert.equal(await hostStatesPage.locator('#appShell').isHidden(), false,
    'a saved paired host should connect directly rather than show the pairing step');
  await hostStatesPage.locator('.nav-item[data-view="effects"]').click();
  const firstHostTint = hostStatesPage.locator('#tintEnabled');
  assert.equal(await firstHostTint.isChecked(), false,
    'the first saved host should load its own initial Effects setting');
  await firstHostTint.evaluate(input => {
    input.checked = true;
    input.dispatchEvent(new Event('change', {bubbles: true}));
  });
  await hostStatesPage.locator('#saveEffects').click();
  await hostStatesPage.getByText('Settings saved on this computer.').waitFor({state: 'visible'});
  assert.equal(mockSettingsByHost.get('test-host').tintEnabled, true,
    'saving on the first host should update only that host setting object');
  assert.equal(mockSettingsByHost.get('second-host').tintEnabled, true,
    'saving on the first host must not mutate the second host settings');

  await hostStatesPage.locator('#disconnectButton').click();
  await hostStatesPage.waitForFunction(() => !document.querySelector('#controllerGate').hidden);
  await hostStatesPage.locator('[data-controller-select="second-host"]').click();
  await hostStatesPage.waitForFunction(() => !document.querySelector('#appShell').hidden);
  await hostStatesPage.locator('.nav-item[data-view="effects"]').click();
  const secondHostTint = hostStatesPage.locator('#tintEnabled');
  assert.equal(await secondHostTint.isChecked(), true,
    'the second saved host should load its distinct Effects setting, not the first host value');
  await secondHostTint.evaluate(input => {
    input.checked = false;
    input.dispatchEvent(new Event('change', {bubbles: true}));
  });
  await hostStatesPage.locator('#saveEffects').click();
  await hostStatesPage.getByText('Settings saved on this computer.').waitFor({state: 'visible'});
  assert.equal(mockSettingsByHost.get('second-host').tintEnabled, false,
    'saving on the second host should update that host setting');
  assert.equal(mockSettingsByHost.get('test-host').tintEnabled, true,
    'saving on the second host must not overwrite the first host setting');

  await hostStatesPage.locator('#disconnectButton').click();
  await hostStatesPage.waitForFunction(() => !document.querySelector('#controllerGate').hidden);
  await hostStatesPage.locator('[data-controller-select="test-host"]').click();
  await hostStatesPage.waitForFunction(() => !document.querySelector('#appShell').hidden);
  await hostStatesPage.locator('.nav-item[data-view="effects"]').click();
  const restoredFirstHostTint = hostStatesPage.locator('#tintEnabled');
  assert.equal(await restoredFirstHostTint.isChecked(), true,
    'reconnecting to the first host should restore its own saved Effects setting');
  // Restore the first fixture to its original default so later settings tests
  // continue from the same baseline rather than inheriting this scenario.
  await restoredFirstHostTint.evaluate(input => {
    input.checked = false;
    input.dispatchEvent(new Event('change', {bubbles: true}));
  });
  await hostStatesPage.locator('#saveEffects').click();
  await hostStatesPage.getByText('Settings saved on this computer.').waitFor({state: 'visible'});
  assert.equal(mockSettingsByHost.get('test-host').tintEnabled, false);
  await hostStatesPage.locator('#disconnectButton').click();
  await hostStatesPage.waitForFunction(() => !document.querySelector('#controllerGate').hidden);
  await hostStatesPage.locator('[data-controller-select="new-host"]').click();
  await hostStatesPage.waitForFunction(() =>
    document.querySelector('#controllerSelectedName')?.textContent === 'New host'
  );
  assert.match(await hostStatesPage.locator('#controllerStatus').textContent(), /host is selected/i);
  const selectionIDs = apiRequests.filter(request => request.path === '/api/local/select').map(request => request.hostID);
  assert.deepEqual(selectionIDs.slice(-4), ['test-host', 'second-host', 'test-host', 'new-host'],
    'switching between saved hosts and a new host must preserve each selected identity');
  await hostStatesPage.close();
  mockSecondSavedHostPresent = false;
  // Restore the original page's paired-host fixture; it remains open and
  // continues exercising controller settings below.
  mockPaired = true;
  mockSelectedHost = {id: 'test-host', name: 'Test host', address: '127.0.0.1', httpsPort: 47823};

  // Remote settings save failure must preserve the editable draft and
  // make retry possible without changing the host's saved settings.
  await page.locator('.nav-item[data-view="effects"]').click();
  const tintEnabled = page.locator('#tintEnabled');
  assert.equal(await tintEnabled.isChecked(), false, 'the remote settings fixture starts with tint disabled');
  await tintEnabled.evaluate(input => {
    input.checked = true;
    input.dispatchEvent(new Event('change', {bubbles: true}));
  });
  rejectNextSettingsSave = true;
  await page.locator('#saveEffects').click();
  await page.waitForFunction(() =>
    document.querySelector('#toast')?.textContent.includes('Settings were not saved') &&
    document.querySelector('#toast')?.textContent.includes('Simulated remote settings save failure.')
  );
  assert.equal(await tintEnabled.isChecked(), true,
    "failed remote save should retain the user's edited effect setting in the form");
  assert.equal(settings.tintEnabled, false,
    'failed remote save must not mutate the Victim host saved settings');
  assert.equal(await page.locator('#saveEffects').isDisabled(), false,
    'remote settings save must remain available for retry');

  await page.locator('#saveEffects').click();
  await page.waitForFunction(() => document.querySelector('#toast')?.textContent.includes('Settings saved on this computer.'));
  assert.equal(settings.tintEnabled, true,
    'retrying the remote settings save should persist the retained draft');
  await tintEnabled.evaluate(input => {
    input.checked = false;
    input.dispatchEvent(new Event('change', {bubbles: true}));
  });
  const restoreEffectsResponse = page.waitForResponse(response =>
    new URL(response.url()).pathname === '/api/settings' && response.status() === 200
  );
  await page.locator('#saveEffects').click();
  await restoreEffectsResponse;
  assert.equal(settings.tintEnabled, false,
    'the browser fixture should restore the original effect setting after the retry test');

  // The remote controller must protect the user from silently losing an
  // unsaved draft when moving to another settings section.
  await tintEnabled.evaluate(input => {
    input.checked = true;
    input.dispatchEvent(new Event('change', {bubbles: true}));
  });
  page.once('dialog', dialog => {
    assert.equal(dialog.type(), 'confirm');
    assert.match(dialog.message(), /unsaved changes.*discard them/i);
    dialog.dismiss();
  });
  await page.locator('.nav-item[data-view="triggers"]').click();
  assert.equal(await page.locator('#view-effects').evaluate(el => el.classList.contains('active')), true,
    'cancelling the discard prompt must keep Villain on the edited section');
  assert.equal(await tintEnabled.isChecked(), true,
    'cancelling navigation must retain the remote settings draft');

  page.once('dialog', dialog => {
    assert.equal(dialog.type(), 'confirm');
    dialog.accept();
  });
  await page.locator('.nav-item[data-view="triggers"]').click();
  await page.waitForFunction(() => document.querySelector('#view-triggers')?.classList.contains('active'));
  assert.equal(settings.tintEnabled, false,
    'discarding a remote draft must not change the selected Victim host settings');
  await page.locator('.nav-item[data-view="effects"]').click();
  assert.equal(await tintEnabled.isChecked(), false,
    'confirmed discard must restore the last host-saved effect setting');

  // Logout and disconnect must not bypass the unsaved-draft confirmation.
  await tintEnabled.evaluate(input => {
    input.checked = true;
    input.dispatchEvent(new Event('change', {bubbles: true}));
  });
  const logoutCountBeforeDraftGuard = mockLogoutRequests;
  page.once('dialog', dialog => {
    assert.equal(dialog.type(), 'confirm');
    assert.match(dialog.message(), /unsaved changes.*discard them/i);
    dialog.dismiss();
  });
  await page.locator('#logoutButton').click();
  assert.equal(mockLogoutRequests, logoutCountBeforeDraftGuard,
    'cancelling an unsaved-draft logout must not send the logout request');
  assert.equal(await page.locator('#appShell').isHidden(), false,
    'cancelling logout must keep the controller connected');
  assert.equal(await tintEnabled.isChecked(), true,
    'cancelling logout must preserve the unsaved effect draft');

  page.once('dialog', dialog => {
    assert.equal(dialog.type(), 'confirm');
    dialog.accept();
  });
  await page.locator('#logoutButton').click();
  await page.waitForFunction(() =>
    document.querySelector('#toast')?.textContent.includes('Victim did not confirm logout')
  );
  assert.equal(mockLogoutRequests, logoutCountBeforeDraftGuard + 1,
    'confirmed logout should make exactly one host revocation request');
  assert.equal(await tintEnabled.isChecked(), false,
    'confirming logout should discard the local unsaved draft even if the host is offline');

  await tintEnabled.evaluate(input => {
    input.checked = true;
    input.dispatchEvent(new Event('change', {bubbles: true}));
  });
  page.once('dialog', dialog => {
    assert.equal(dialog.type(), 'confirm');
    assert.match(dialog.message(), /unsaved changes.*discard them/i);
    dialog.dismiss();
  });
  await page.locator('#disconnectButton').click();
  assert.equal(await page.locator('#appShell').isHidden(), false,
    'cancelling disconnect must keep the selected Victim host open');
  assert.equal(await tintEnabled.isChecked(), true,
    'cancelling disconnect must preserve the unsaved form draft');

  page.once('dialog', dialog => {
    assert.equal(dialog.type(), 'confirm');
    dialog.accept();
  });
  await page.locator('#disconnectButton').click();
  await page.waitForFunction(() => !document.querySelector('#controllerGate').hidden);
  assert.equal(settings.tintEnabled, false,
    'discarding a draft before disconnect must not save it to the Victim host');
  await page.locator('[data-controller-select="test-host"]').click();
  await page.waitForFunction(() => !document.querySelector('#appShell').hidden);
  await page.locator('.nav-item[data-view="effects"]').click();
  assert.equal(await tintEnabled.isChecked(), false,
    'reconnecting must reload the last saved host setting after confirmed discard');

  // Remote schedule validation must reject invalid timer durations before
  // sending them to the Victim host and keep the editable value visible.
  await page.locator('.nav-item[data-view="schedule"]').click();
  const intervalValue = page.locator('#intervalValue');
  const intervalUnit = page.locator('#intervalUnit');
  const originalIntervalValue = await intervalValue.inputValue();
  const originalIntervalUnit = await intervalUnit.inputValue();
  const savedIntervalBeforeInvalid = settings.intervalMilliseconds;
  const settingsWritesBeforeInvalidDuration = apiRequests.filter(item =>
    item.path === '/api/settings' && item.method === 'POST'
  ).length;
  await intervalValue.fill('0');
  await page.locator('#saveSchedule').click();
  await page.waitForFunction(() =>
    document.querySelector('#toast')?.textContent.includes('Enter a valid interval of at least 1 millisecond.')
  );
  assert.equal(apiRequests.filter(item => item.path === '/api/settings' && item.method === 'POST').length,
    settingsWritesBeforeInvalidDuration,
    'invalid schedule input must not be sent to the Victim host');
  assert.equal(await intervalValue.inputValue(), '0',
    'invalid remote duration draft must remain visible for correction');
  assert.equal(settings.intervalMilliseconds, savedIntervalBeforeInvalid,
    'invalid remote duration input must not change the Victim settings');

  await intervalValue.fill(originalIntervalValue);
  await intervalUnit.selectOption(originalIntervalUnit);
  const restoredScheduleResponse = page.waitForResponse(response =>
    new URL(response.url()).pathname === '/api/settings' && response.status() === 200
  );
  await page.locator('#saveSchedule').click();
  await restoredScheduleResponse;
  assert.equal(settings.intervalMilliseconds, savedIntervalBeforeInvalid,
    'correcting the duration should restore the prior saved interval');

  const randomIntervalToggle = page.locator('#randomInterval');
  const minValue = page.locator('#intervalMinValue');
  const minUnit = page.locator('#intervalMinUnit');
  const maxValue = page.locator('#intervalMaxValue');
  const maxUnit = page.locator('#intervalMaxUnit');
  const savedRandomInterval = settings.randomInterval;
  const savedMin = settings.intervalMinMilliseconds;
  const savedMax = settings.intervalMaxMilliseconds;
  const originalMinValue = await minValue.inputValue();
  const originalMinUnit = await minUnit.inputValue();
  const originalMaxValue = await maxValue.inputValue();
  const originalMaxUnit = await maxUnit.inputValue();
  await randomIntervalToggle.evaluate(input => {
    input.checked = true;
    input.dispatchEvent(new Event('change', {bubbles: true}));
  });
  await minUnit.selectOption('ms');
  await maxUnit.selectOption('ms');
  await minValue.fill('2');
  await maxValue.fill('1');
  const settingsWritesBeforeInvalidRange = apiRequests.filter(item =>
    item.path === '/api/settings' && item.method === 'POST'
  ).length;
  await page.locator('#saveSchedule').click();
  await page.waitForFunction(() =>
    document.querySelector('#toast')?.textContent.includes('maximum greater than or equal to minimum')
  );
  assert.equal(apiRequests.filter(item => item.path === '/api/settings' && item.method === 'POST').length,
    settingsWritesBeforeInvalidRange + 1,
    'reversed remote random interval bounds should reach server validation');
  assert.equal(settings.intervalMinMilliseconds, savedMin,
    'rejected remote minimum must not change persisted host settings');
  assert.equal(settings.intervalMaxMilliseconds, savedMax,
    'rejected remote maximum must not change persisted host settings');
  assert.equal(await minValue.inputValue(), '2');
  assert.equal(await maxValue.inputValue(), '1',
    'reversed remote bounds should remain visible for correction');

  await randomIntervalToggle.evaluate((input, value) => {
    input.checked = value;
    input.dispatchEvent(new Event('change', {bubbles: true}));
  }, savedRandomInterval);
  await minValue.fill(originalMinValue);
  await minUnit.selectOption(originalMinUnit);
  await maxValue.fill(originalMaxValue);
  await maxUnit.selectOption(originalMaxUnit);
  const restoredRandomResponse = page.waitForResponse(response =>
    new URL(response.url()).pathname === '/api/settings' && response.status() === 200
  );
  await page.locator('#saveSchedule').click();
  await restoredRandomResponse;
  assert.equal(settings.intervalMinMilliseconds, savedMin);
  assert.equal(settings.intervalMaxMilliseconds, savedMax);
  assert.equal(settings.randomInterval, savedRandomInterval);

  assert.equal(apiRequests.some(item => item.path.startsWith('/api/host/')), false,
    'Villain must not call Victim host-local management APIs');
  assert.deepEqual(staticFailures, [], 'Villain dashboard must load without browser errors or missing assets');
  console.log('PASS: Villain layouts remain usable without horizontal overflow at phone, tablet and landscape viewports.');
  console.log('Villain controller trigger settings, inheritance, cooldowns and remote persistence passed.');
} finally {
  await browser.close();
  server.close();
}
