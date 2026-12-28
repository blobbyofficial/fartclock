import assert from 'node:assert/strict';
import { createReadStream } from 'node:fs';
import { stat } from 'node:fs/promises';
import { createServer } from 'node:http';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { chromium } from 'playwright';

const scriptDirectory = path.dirname(fileURLToPath(import.meta.url));
const repositoryDirectory = path.resolve(scriptDirectory, '../..');
const dashboardDirectory = path.join(repositoryDirectory, 'internal', 'server', 'web');
const staticFailures = [];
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

  const relativePath = pathname === '/' ? 'index.html' : pathname.slice(1);
  const filename = path.resolve(dashboardDirectory, relativePath);
  const relative = path.relative(dashboardDirectory, filename);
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
    staticFailures.push({ filename, code: error?.code || 'unknown', message: error?.message || String(error) });
    response.writeHead(404).end('Not found');
  }
});

const settings = {
  onboardingCompleted: false,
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
  allowedApps: [],
  excludedApps: [],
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
  tintEnabled: true,
  tintColour: '#5b321d',
  tintOpacity: 9,
  tintFadeInMs: 100,
  tintFadeOutMs: 1200,
  tintMonitor: 'all',
  volumeProtection: true,
  updateMode: 'manual',
  updateChannel: 'stable',
  currentSound: 'default.wav'
};
const state = {
  version: '0.1.0',
  enabled: true,
  playing: false,
  totalFarts: 0,
  fartsThisHour: 0,
  currentSound: 'default.wav',
  nextFart: null,
  pauseUntil: null,
  settings,
  sounds: [{ name: 'default.wav', size: 46, durationMs: 2500 }],
  events: []
};

let playRequests = 0;
let settingsWriteRequests = 0;
let rejectNextSettingsSave = false;
let expectingSettingsSaveFailure = false;
let expectedSettingsSaveResponses = 0;
let expectedSettingsSaveConsoleErrors = 0;
let expectingSettingsValidationFailure = false;
let expectedSettingsValidationResponses = 0;
let expectedSettingsValidationConsoleErrors = 0;
let startupEnabled = false;
let failNextStartupRead = false;
let failNextStartupWrite = false;
let expectingStartupFailure = false;
let expectedStartupFailureResponses = 0;
let expectedStartupFailureConsoleErrors = 0;
let diagnosticsExportRequests = 0;
let holdInitialConnect = true;
let releaseInitialConnect = null;
let failNextConnect = false;
let activityClearRequests = 0;
let rejectNextActivityClear = false;
let expectingActivityClearFailure = false;
let expectedActivityClearResponses = 0;
let expectedActivityClearConsoleErrors = 0;
let hostDeviceRequests = 0;
let revokeAllRequests = 0;
let revokeSingleRequests = 0;
let trustStoreNeedsReset = false;
let trustStoreResetRequests = 0;
let soundUploadRequests = 0;
let soundDeleteRequests = 0;
let rejectNextSoundDelete = false;
let expectingSoundDeleteFailure = false;
let expectedSoundDeleteResponses = 0;
let expectedSoundDeleteConsoleErrors = 0;
let controllerRenameRequests = 0;
let mockControllerName = 'Office laptop';
let mockControllers = [
  { id: '0123456789abcdef0123456789abcdef', createdAt: '2026-12-01T10:00:00.000Z', lastSeenAt: new Date(Date.now() - 30_000).toISOString(), expiresAt: '2027-01-01T10:00:00.000Z' },
  { id: 'abcdef0123456789abcdef0123456789', createdAt: '2026-12-02T10:00:00.000Z', lastSeenAt: new Date(Date.now() - 4 * 60_000).toISOString(), expiresAt: '2027-01-02T10:00:00.000Z', name: 'Office desktop' }
];
const mockControllerId = '0123456789abcdef0123456789abcdef';
const secondMockControllerId = 'abcdef0123456789abcdef0123456789';
let rejectNextPlay = false;
let mockUpdateStatus = { checked: false, checking: false, installing: false, launched: false, error: '' };
let mockUpdateInstallMode = 'cancel';
let mockUpdateInstallStarted = false;
let releaseMockUpdateInstall = null;
let playbackCompletionTimer = null;
const diagnostics = [];
const networkTrace = [];
let expectingSimulatedPlayFailure = false;
let expectedPlayFailureResponses = 0;
let expectedPlayFailureConsoleErrors = 0;
let expectingInvalidSoundUpload = false;
let expectedInvalidSoundResponses = 0;
let expectedInvalidSoundConsoleErrors = 0;
let expectingSimulatedUpdateFailure = false;
let expectedUpdateFailureResponses = 0;
let expectedUpdateFailureConsoleErrors = 0;
let expectingUpdateRequestAbort = false;
let expectedUpdateRequestAborts = 0;
let browser;

async function main() {
  await new Promise((resolve, reject) => {
    server.once('error', reject);
    server.listen(0, '127.0.0.1', resolve);
  });
  const address = server.address();
  if (!address || typeof address === 'string') throw new Error('Dashboard test server did not bind.');

  const baseUrl = 'http://127.0.0.1:' + address.port + '/';
  browser = await chromium.launch({ headless: true, args: ['--host-resolver-rules=MAP fartclock-remote.test 127.0.0.1'] });
  // Emulate a real touch browser so pointer:coarse rules are exercised
  // as well as the responsive viewport breakpoints.
  const context = await browser.newContext({isMobile:true,hasTouch:true});
  const page = await context.newPage();
  page.on('request', request => {
    const url = new URL(request.url());
    if (request.method() === 'POST' && url.pathname === '/api/settings') settingsWriteRequests += 1;
  });
  page.on('pageerror', error => diagnostics.push('pageerror: ' + error.message));
  page.on('console', message => {
    if (message.type() !== 'error') return;
    const text = message.text();
    // Chromium reports an HTTP 500 as a console resource error even though
    // this test deliberately simulates and handles one rejected playback.
    if (expectingSimulatedPlayFailure && text.includes('status of 500 (Internal Server Error)')) {
      expectedPlayFailureConsoleErrors += 1;
      return;
    }
    if (expectingInvalidSoundUpload && text.includes('status of 400 (Bad Request)')) {
      expectedInvalidSoundConsoleErrors += 1;
      return;
    }
    if (expectingSettingsSaveFailure && text.includes('status of 500 (Internal Server Error)')) {
      expectedSettingsSaveConsoleErrors += 1;
      return;
    }
    if (expectingSettingsValidationFailure && text.includes('status of 400 (Bad Request)')) {
      expectedSettingsValidationConsoleErrors += 1;
      return;
    }
    if ((expectingActivityClearFailure || expectingSoundDeleteFailure) &&
        text.includes('status of 500 (Internal Server Error)')) {
      if (expectingActivityClearFailure) expectedActivityClearConsoleErrors += 1;
      if (expectingSoundDeleteFailure) expectedSoundDeleteConsoleErrors += 1;
      return;
    }
    if (expectingSimulatedUpdateFailure && text.includes('status of 500 (Internal Server Error)')) {
      expectedUpdateFailureConsoleErrors += 1;
      return;
    }
    if (expectingStartupFailure && text.includes('status of 500 (Internal Server Error)')) {
      expectedStartupFailureConsoleErrors += 1;
      return;
    }
    diagnostics.push('console.error: ' + text);
  });
  page.on('requestfailed', request => {
    const url = new URL(request.url());
    if (expectingUpdateRequestAbort && request.method() === 'POST' &&
        url.pathname === '/api/update/install') {
      expectedUpdateRequestAborts += 1;
      return;
    }
    diagnostics.push('requestfailed: ' + request.method() + ' ' + request.url() + ' — ' + (request.failure()?.errorText || 'unknown'));
  });
  page.on('response', response => {
    if (response.url().includes('/api/')) networkTrace.push('api: ' + response.status() + ' ' + response.url());
    const url = new URL(response.url());
    if (expectingInvalidSoundUpload && response.status() === 400 &&
        url.pathname === '/api/sounds' && response.request().method() === 'POST') {
      expectedInvalidSoundResponses += 1;
      return;
    }
    if (expectingSettingsSaveFailure && response.status() === 500 &&
        url.pathname === '/api/settings' && response.request().method() === 'POST') {
      expectedSettingsSaveResponses += 1;
      return;
    }
    if (expectingSettingsValidationFailure && response.status() === 400 &&
        url.pathname === '/api/settings' && response.request().method() === 'POST') {
      expectedSettingsValidationResponses += 1;
      return;
    }
    if (expectingActivityClearFailure && response.status() === 500 &&
        url.pathname === '/api/host/activity/clear' && response.request().method() === 'POST') {
      expectedActivityClearResponses += 1;
      return;
    }
    if (expectingSoundDeleteFailure && response.status() === 500 &&
        url.pathname.startsWith('/api/sounds/') && response.request().method() === 'DELETE') {
      expectedSoundDeleteResponses += 1;
      return;
    }
    if (expectingStartupFailure && response.status() === 500 &&
        url.pathname === '/api/host/startup' &&
        (response.request().method() === 'GET' || response.request().method() === 'POST')) {
      expectedStartupFailureResponses += 1;
      return;
    }
    if (response.status() >= 500) {
      if (expectingSimulatedPlayFailure && response.status() === 500 &&
          url.pathname === '/api/command' && response.request().method() === 'POST') {
        expectedPlayFailureResponses += 1;
      } else if (expectingSimulatedUpdateFailure && response.status() === 500 &&
          url.pathname === '/api/update/install' && response.request().method() === 'POST') {
        expectedUpdateFailureResponses += 1;
      } else {
        diagnostics.push('unexpected HTTP ' + response.status() + ' ' + response.url());
      }
    }
  });

  await context.route('**/api/**', async route => {
    const request = route.request();
    const pathname = new URL(request.url()).pathname;
    const method = request.method();
    let status = 200;
    let payload;

    if (method === 'POST' && pathname === '/api/settings') {
      const body = request.postDataJSON();
      if (rejectNextSettingsSave) {
        rejectNextSettingsSave = false;
        status = 500;
        payload = {error: 'Simulated settings save failure.'};
      } else if ((body.settings?.intervalMinMilliseconds ?? 0) > (body.settings?.intervalMaxMilliseconds ?? Number.MAX_SAFE_INTEGER)) {
        status = 400;
        payload = {error: 'random interval must be between 1 millisecond and the maximum supported timer duration, with maximum greater than or equal to minimum'};
      } else {
        Object.assign(settings, body.settings || {});
        state.settings = settings;
        // The real host settings handler invalidates any pending update
        // manifest whenever settings change, even when the channel itself
        // remains the same.
        mockUpdateStatus = {checked: false, checking: false, installing: false, launched: false, error: ''};
        payload = {settings};
      }
    } else if (method === 'GET' && pathname === '/api/state') {
      payload = state;
    } else if (method === 'GET' && pathname === '/api/connect') {
      if (holdInitialConnect) {
        holdInitialConnect = false;
        await new Promise(resolve => { releaseInitialConnect = resolve; });
      }
      if (failNextConnect) {
        failNextConnect = false;
        status = 503;
        payload = { error: 'Simulated session classification failure.' };
      } else {
        payload = { hostname: 'fartclock-test.local', deviceName: 'Office desktop', hostSession: !new URL(request.url()).hostname.includes('fartclock-remote.test'), url: baseUrl };
      }
    } else if (method === 'GET' && pathname === '/api/host/startup') {
      if (failNextStartupRead) {
        failNextStartupRead = false;
        status = 500;
        payload = {error: 'Simulated Windows startup preference read failure.'};
      } else {
        payload = { enabled: startupEnabled };
      }
    } else if (method === 'POST' && pathname === '/api/host/startup') {
      const body = request.postDataJSON();
      if (failNextStartupWrite) {
        failNextStartupWrite = false;
        status = 500;
        payload = {error: 'Simulated Windows startup preference write failure.'};
      } else if (typeof body.enabled !== 'boolean') {
        status = 400;
        payload = { error: 'enabled must be true or false' };
      } else {
        startupEnabled = body.enabled;
        payload = { ok: true, enabled: startupEnabled };
      }
    } else if (method === 'GET' && pathname === '/api/host/devices') {
      hostDeviceRequests += 1;
      payload = {
        remoteControlAvailable: false,
        remoteControlEnabled: false,
        pending: [],
        controllers: mockControllers.map(item => ({ ...item, name: item.id === mockControllerId ? mockControllerName : item.name })),
        storageError: trustStoreNeedsReset
          ? 'The local controller trust data cannot be read. Resetting removes all paired controllers and pending requests and disables remote control.'
          : '',
        storageWarning: ''
      };
    } else if (method === 'POST' && pathname === '/api/host/reset') {
      trustStoreResetRequests += 1;
      trustStoreNeedsReset = false;
      mockControllers = [];
      payload = {ok: true};
    } else if (method === 'POST' && pathname === '/api/host/devices/revoke') {
      revokeSingleRequests += 1;
      const body = request.postDataJSON();
      const originalCount = mockControllers.length;
      mockControllers = mockControllers.filter(item => item.id !== body.controllerId);
      if (mockControllers.length === originalCount) {
        status = 404;
        payload = { error: 'Controller not found.' };
      } else {
        payload = { ok: true };
      }
    } else if (method === 'POST' && pathname === '/api/host/devices/revoke-all') {
      revokeAllRequests += 1;
      mockControllers = [];
      payload = { ok: true };
    } else if (method === 'POST' && pathname === '/api/host/devices/rename') {
      controllerRenameRequests += 1;
      const body = request.postDataJSON();
      if (body.controllerId !== mockControllerId || typeof body.name !== 'string' || !body.name.trim()) {
        status = 400;
        payload = { error: 'Invalid controller rename.' };
      } else {
        mockControllerName = body.name;
        payload = { ok: true, name: mockControllerName };
      }
    } else if (method === 'POST' && pathname === '/api/sounds') {
      soundUploadRequests += 1;
      const multipartBody = request.postDataBuffer()?.toString('latin1') || '';
      await new Promise(resolve => setTimeout(resolve, 150));
      if (multipartBody.includes('invalid-format.wav')) {
        status = 400;
        payload = { error: 'Only uncompressed PCM WAV files are supported.' };
      } else {
        if (!state.sounds.some(sound => sound.name === 'progress-test.wav')) {
          state.sounds.push({ name: 'progress-test.wav', size: 64, durationMs: 1200 });
        }
        status = 201;
        payload = { name: 'progress-test.wav' };
      }
    } else if (method === 'DELETE' && pathname.startsWith('/api/sounds/')) {
      soundDeleteRequests += 1;
      const name = decodeURIComponent(pathname.slice('/api/sounds/'.length));
      if (rejectNextSoundDelete) {
        rejectNextSoundDelete = false;
        status = 500;
        payload = { error: 'Simulated sound deletion failure.' };
      } else if (name.toLowerCase() === 'default.wav' || name === state.currentSound) {
        status = 400;
        payload = { error: 'The built-in or selected sound cannot be deleted.' };
      } else if (!state.sounds.some(sound => sound.name === name)) {
        status = 404;
        payload = { error: 'Sound not found.' };
      } else {
        state.sounds = state.sounds.filter(sound => sound.name !== name);
        payload = { ok: true, state };
      }
    } else if (method === 'POST' && pathname === '/api/host/activity/clear') {
      activityClearRequests += 1;
      if (rejectNextActivityClear) {
        rejectNextActivityClear = false;
        status = 500;
        payload = { error: 'Simulated Activity clear failure.' };
      } else {
        state.events = [];
        payload = { ok: true };
      }
    } else if (method === 'GET' && pathname === '/api/host/diagnostics') {
      diagnosticsExportRequests += 1;
      payload = {
        schemaVersion: 1,
        application: { version: state.version, enabled: state.enabled, playing: state.playing },
        platform: { os: 'test', architecture: 'test' },
        host: { hostname: 'FartClock-Test', remoteControlEnabled: false, trustedDeviceCount: 0 },
        configuration: { scheduleEnabled: false, keyboardTriggerEnabled: false, mouseTriggerEnabled: false },
        activity: { retainedEventCount: 0, warningCount: 0, errorCount: 0 }
      };
    } else if (method === 'GET' && pathname === '/api/update/status') {
      payload = mockUpdateStatus;
    } else if (method === 'POST' && pathname === '/api/update/check') {
      mockUpdateStatus = {
        checked: true, checking: false, installing: false, launched: false,
        result: { available: true, feedPublished: true, channel: 'stable', current: '0.1.0', latest: '0.1.1', notes: 'Updater cancellation test' },
        error: ''
      };
      payload = mockUpdateStatus.result;
    } else if (method === 'POST' && pathname === '/api/update/install') {
      if (mockUpdateInstallMode === 'cancel') {
        mockUpdateStatus = { checked: true, checking: false, installing: true, launched: false, error: '' };
        mockUpdateInstallStarted = true;
        await new Promise(resolve => { releaseMockUpdateInstall = resolve; });
        mockUpdateStatus = {
          checked: true, checking: false, installing: false, launched: false,
          error: 'Update download was cancelled. The installer was not launched; your current installation was left unchanged.'
        };
        releaseMockUpdateInstall = null;
        try { await route.abort('aborted'); } catch { /* the page may already have aborted its fetch */ }
        return;
      }
      if (mockUpdateInstallMode === 'fail') {
        mockUpdateStatus = {
          checked: true, checking: false, installing: false, launched: false,
          error: 'The verified update installer could not be prepared or started. The current installation was left unchanged. Details: launch verified installer: access is denied'
        };
        status = 500;
        payload = { error: mockUpdateStatus.error };
      } else {
        mockUpdateStatus = { checked: true, checking: false, installing: true, launched: true, error: '' };
        payload = { ok: true, message: 'Verified installer launched. FartClock will close for the upgrade.' };
      }
    } else if (method === 'POST' && pathname === '/api/command') {
      const body = request.postDataJSON();
      if (body.action !== 'play') {
        status = 400;
        payload = { error: 'Unexpected dashboard action in this test.' };
      } else {
        playRequests += 1;
        if (rejectNextPlay) {
          rejectNextPlay = false;
          status = 500;
          payload = { error: 'simulated-audio-device-failure-cannot-be-reached-' + 'device-unavailable-'.repeat(12) };
        } else if (state.playing) {
          status = 400;
          payload = { error: 'a sound is already playing; this request was not started' };
        } else {
          state.playing = true;
          playbackCompletionTimer = setTimeout(() => {
            state.playing = false;
            state.totalFarts += 1;
          }, 1400);
          payload = { ok: true, state };
        }
      }
    } else {
      status = 404;
      payload = { error: 'Unexpected API request: ' + method + ' ' + pathname };
    }

    await route.fulfill({
      status,
      contentType: 'application/json; charset=utf-8',
      body: JSON.stringify(payload)
    });
  });

  const initialStateResponse = page.waitForResponse(response => {
    const url = new URL(response.url());
    return url.pathname === '/api/state' && response.request().method() === 'GET';
  });
  const initialConnectionResponse = page.waitForResponse(response => {
    const url = new URL(response.url());
    return url.pathname === '/api/connect' && response.request().method() === 'GET';
  });
  await page.goto(baseUrl, { waitUntil: 'load' });
  const touchEnvironment = await page.evaluate(() => ({
    coarsePointer: matchMedia('(pointer:coarse)').matches,
    maxTouchPoints: navigator.maxTouchPoints
  }));
  assert.equal(touchEnvironment.coarsePointer, true,
    'Victim dashboard tests must exercise coarse-pointer CSS rules');
  assert.ok(touchEnvironment.maxTouchPoints > 0,
    'Victim dashboard tests must expose touch input');
  for (let attempt = 0; attempt < 40 && !releaseInitialConnect; attempt += 1) {
    await new Promise(resolve => setTimeout(resolve, 25));
  }
  assert.equal(typeof releaseInitialConnect, 'function',
    'the initial /api/connect request should be held until session controls are checked');
  assert.equal(await page.locator('#sessionRole').textContent(), 'Checking session…',
    'the dashboard must not guess local or remote role from the URL');
  assert.equal(await page.locator('#devicesNav').isHidden(), true,
    'host-only device controls must stay hidden until the server classifies the session');
  assert.equal(await page.locator('#startupNav').isHidden(), true,
    'host-only startup controls must stay hidden until the server classifies the session');
  assert.equal(await page.locator('#logoutButton').isHidden(), true,
    'logout must stay hidden until an authenticated remote session is confirmed');
  releaseInitialConnect();
  const initialState = await (await initialStateResponse).json();
  const initialConnection = await (await initialConnectionResponse).json();
  assert.equal(initialState.settings.onboardingCompleted, false,
    'the dashboard browser fixture must represent an account that has not completed onboarding');
  assert.equal(initialConnection.hostSession, true,
    'the first-run browser must be recognised as a local Victim host session');

  const hostScopeCopy = await page.locator('#hostSettingsScopeNotice').innerText();
  assert.match(hostScopeCopy, /Settings here apply to this Victim host/i);
  assert.match(hostScopeCopy, /trusted Villain controller can also change remote-enabled settings/i);
  assert.match(hostScopeCopy, /Pairing approval and trusted-device management stay on this host/i);

  try {
    await page.waitForFunction(() => {
      const card = document.querySelector('#onboardingCard');
      return card && !card.hidden;
    }, null, {timeout: 10000});
  assert.equal(await page.locator('#view-overview').evaluate(element => element.classList.contains('active')), true,
    'the normal host dashboard URL should open Overview rather than Devices');

  } catch (error) {
    const debug = await page.evaluate(() => ({
      onboardingHidden: document.querySelector('#onboardingCard')?.hidden,
      sessionRole: document.querySelector('#sessionRole')?.textContent,
      statusText: document.querySelector('#statusPill')?.textContent,
      hostName: document.querySelector('#overviewHostName')?.textContent,
      pageTitle: document.title
    }));
    throw new Error('First-run onboarding did not become visible: ' + JSON.stringify(debug) + '; ' + error.message);
  }
  const onboardingGuide = page.locator('.onboarding-event-guide');
  const onboardingSummary = onboardingGuide.locator(':scope > summary');
  assert.match(await onboardingSummary.innerText(), /Windows and application triggers/i);
  assert.equal(await onboardingGuide.evaluate(element => element.open), false,
    'detailed event help should start collapsed inside onboarding');
  await onboardingSummary.click();
  assert.equal(await onboardingGuide.evaluate(element => element.open), true,
    'the first-run event help should expand from its visible summary');
  const onboardingHelp = await onboardingGuide.innerText();
  await page.waitForFunction(() => document.querySelector('#onboardingDefaultStartup')?.textContent.includes('Off'));
  assert.equal(await page.locator('#onboardingDefaultPlayback').innerText(), 'Enabled');
  assert.equal(await page.locator('#onboardingDefaultSchedule').innerText(), 'On — every 1 hour');
  assert.equal(await page.locator('#onboardingDefaultSound').innerText(), 'default.wav');
  assert.equal(await page.locator('#onboardingDefaultStartup').innerText(), 'Off — manual launch only');
  assert.equal(await page.locator('#onboardingDefaultTriggers').innerText(), 'None enabled — all 12 are off');
  assert.match(await page.locator('#onboardingDefaultLimits').innerText(), /up to 8 per hour/i);
  assert.match(await page.locator('#onboardingDefaultLimits').innerText(), /30-second global cooldown/i);
  assert.equal(await page.locator('#onboardingDefaultQuietHours').innerText(), 'Off — no quiet-hours suppression');
  assert.match(await page.locator('#onboardingDefaultEffects').innerText(), /screen tint on \(9% opacity during playback\)/i);
  assert.match(await page.locator('#onboardingDefaultEffects').innerText(), /volume protection on/i);

  // Review actions navigate to their existing settings views without changing
  // the settings or dismissing the first-run card.
  const settingsWritesBeforeReview = settingsWriteRequests;
  for (const view of ['schedule', 'sounds', 'triggers', 'startup', 'effects']) {
    await page.locator('[data-onboarding-review="' + view + '"]').click();
    assert.equal(await page.locator('#view-' + view).evaluate(element => element.classList.contains('active')), true);
    await page.locator('.nav-item[data-view="overview"]').click();
    assert.equal(await page.locator('#onboardingCard').isVisible(), true);
  }
  assert.equal(settingsWriteRequests, settingsWritesBeforeReview,
    'opening a review page must not silently save or change settings');
  assert.match(await page.locator('#finishOnboarding').innerText(), /keep these settings/i);
  assert.match(await page.locator('#skipOnboarding').innerText(), /keep current settings/i);
  assert.match(onboardingHelp, /Start with Windows/i);
  assert.match(onboardingHelp, /The Grand Entrance/i);
  assert.match(onboardingHelp, /The Main Character Arrives/i);
  assert.match(onboardingHelp, /same launch/i);
  assert.match(onboardingHelp, /session changes between locked and unlocked/i);
  assert.match(onboardingHelp, /five minutes by default/i);
  assert.match(onboardingHelp, /aggregate last-input time/i);
  assert.match(onboardingHelp, /executable names/i);
  assert.match(onboardingHelp, /best-effort playback attempt/i);
  assert.match(onboardingHelp, /never delays sign-out or shutdown/i);
  console.log('PASS: first-run onboarding explains Windows/app event semantics and best-effort shutdown.');

  const triggerGrouping = await page.evaluate(() => {
    const section = document.querySelector('#view-triggers');
    const labels = [...section.querySelectorAll('.trigger-category-heading')]
      .map(element => element.textContent.trim());
    const sessionEndingCard = document.querySelector('#sessionEndingTriggerEnabled')?.closest('article');
    const systemHeading = [...section.querySelectorAll('.trigger-category-heading')]
      .find(element => element.textContent.includes('SYSTEM STATE'));
    const idleCard = document.querySelector('#idleTriggerEnabled')?.closest('article');
    const resumedCard = document.querySelector('#activityResumedTriggerEnabled')?.closest('article');
    return {
      labels,
      headingsAreSemantic: [...section.querySelectorAll('.trigger-category-heading')]
        .every(element => element.getAttribute('role') === 'heading' && element.getAttribute('aria-level') === '3'),
      sessionEndingCardContainsSystemHeading: Boolean(sessionEndingCard?.contains(systemHeading)),
      sessionEndingCopy: sessionEndingCard?.textContent.replace(/\s+/g, ' ').trim() ?? '',
      idleCardIsDirectGridItem: idleCard?.parentElement?.classList.contains('settings-grid') ?? false,
      resumedCardIsDirectGridItem: resumedCard?.parentElement?.classList.contains('settings-grid') ?? false,
      globalRateLimitHelp: document.querySelector('#maxPerHour')?.closest('article')?.querySelector('.hint')?.textContent.trim() ?? ''
    };
  });
  assert.deepEqual(triggerGrouping.labels, [
    'INPUT EVENTS',
    'APPLICATION EVENTS & FILTERS',
    'WINDOWS SESSION',
    'SYSTEM STATE'
  ], 'trigger controls should be grouped by their purpose');
  assert.equal(triggerGrouping.headingsAreSemantic, true,
    'trigger category labels should be exposed as accessible headings');
  assert.equal(triggerGrouping.sessionEndingCardContainsSystemHeading, false,
    'the Windows session-ending card must end before the System State heading');
  assert.match(triggerGrouping.sessionEndingCopy, /best-effort attempt/i);
  assert.match(triggerGrouping.sessionEndingCopy, /Windows may terminate FartClock or its audio output before the sound finishes/i);
  assert.match(triggerGrouping.sessionEndingCopy, /never delays sign-out or shutdown/i);
  assert.equal(triggerGrouping.idleCardIsDirectGridItem, true,
    'the idle trigger card must be a direct child of the trigger grid');
  assert.equal(triggerGrouping.resumedCardIsDirectGridItem, true,
    'the activity-resumed card must be a direct child of the trigger grid');
  assert.ok(triggerGrouping.globalRateLimitHelp.includes('manual, keyboard/mouse, Windows and application event triggers'),
    'global cooldown and hourly cap scope should include OS/application trigger events');
  assert.ok(triggerGrouping.globalRateLimitHelp.includes('do not clamp timed playback'),
    'global manual/event limits must be clearly distinguished from the timed scheduler');
  assert.ok(triggerGrouping.globalRateLimitHelp.includes('Per-trigger cooldowns can add extra spacing'),
    'the UI should explain that per-trigger cooldowns are additional to global limits');

  await page.locator('.nav-item[data-view="overview"]').click();
  try {
    await page.waitForFunction(() => {
      const button = document.querySelector('#playButton');
      const label = document.querySelector('#playButtonLabel');
      const toast = document.querySelector('#toast');
      return button && label && toast &&
        button.getClientRects().length > 0 &&
        !button.disabled &&
        label.textContent === 'PLAY FART' &&
        document.querySelector('#heroStatus')?.textContent === 'Farting enabled';
    }, null, { timeout: 10000 });
  } catch (error) {
    const debug = await page.evaluate(() => ({
      readyState: document.readyState,
      title: document.title,
      buttonExists: !!document.querySelector('#playButton'),
      buttonDisabled: document.querySelector('#playButton')?.disabled ?? null,
      buttonLabel: document.querySelector('#playButtonLabel')?.textContent ?? null,
      heroStatus: document.querySelector('#heroStatus')?.textContent ?? null,
      statusPill: document.querySelector('#statusPill')?.textContent ?? null,
      bodyText: document.body.innerText.slice(0, 1000)
    }));
    throw new Error('Dashboard did not initialise: ' + JSON.stringify(debug) +
      '\\nDashboard directory: ' + dashboardDirectory + '\\nStatic failures: ' + JSON.stringify(staticFailures) +
      '\\nBrowser diagnostics: ' + diagnostics.join(' | ') + '\\nNetwork trace: ' + networkTrace.join(' | ') + '\\n' + error.message);
  }

  await page.waitForFunction(() =>
    document.querySelector('#overviewTrustedDevices')?.textContent === '2'
  );
  assert.equal(await page.locator('#sessionRole').textContent(), 'Local host session',
    'the dashboard should explicitly identify a local host session');
  assert.equal(await page.locator('#devicesNav').isHidden(), false,
    'the server-confirmed local host session should expose trusted-device controls');
  assert.equal(await page.locator('#startupNav').isHidden(), false,
    'the server-confirmed local host session should expose startup settings');
  assert.equal(await page.locator('#logoutButton').isHidden(), true,
    'a local host session should not show the remote controller logout button');
  assert.equal(await page.locator('#sessionRole').getAttribute('role'), 'status',
    'session classification should be exposed as a live status');
  assert.equal(await page.locator('#sessionRole').getAttribute('aria-live'), 'polite',
    'session classification changes should be announced politely');
  assert.equal(await page.locator('#overviewHostName').textContent(), 'Office desktop',
    'the Overview should show the Windows computer name rather than only the mDNS host');
  assert.equal(await page.locator('#overviewRemoteControl').textContent(), 'Disabled',
    'the Overview should show the actual remote-control setting');
  assert.equal(await page.locator('#overviewTrustedDevices').textContent(), '2',
    'the Overview should show the number of approved controllers');

  await page.locator('.nav-item[data-view="updates"]').click();
  await page.locator('#checkUpdates').click();
  await page.waitForFunction(() => document.querySelector('#installUpdate')?.disabled === false);

  // A pending offer can also be invalidated by another session. A fresh
  // unchecked status must clear the old Install action on the next refresh.
  mockUpdateStatus = {checked:false, checking:false, installing:false, launched:false, error:''};
  await page.locator('#refreshBtn').click();
  await page.waitForFunction(() =>
    document.querySelector('#updateStatus')?.textContent.includes('Check for updates to see whether a newer version is available')
  );
  assert.equal(await page.locator('#installUpdate').isDisabled(), true,
    'an unchecked server status must invalidate an old pending install offer');
  await page.locator('#checkUpdates').click();
  await page.waitForFunction(() => document.querySelector('#installUpdate')?.disabled === false,
    null, {timeout:5000});

  // Any successful settings write invalidates the server's pending manifest.
  // The dashboard must not leave a stale Install button enabled.
  await page.locator('.nav-item[data-view="triggers"]').click();
  const saveTriggersAfterUpdateCheck = page.waitForResponse(response =>
    new URL(response.url()).pathname === '/api/settings' && response.request().method() === 'POST' && response.status() === 200
  );
  await page.locator('#saveTriggers').click();
  await saveTriggersAfterUpdateCheck;
  await page.waitForFunction(() =>
    document.querySelector('#updateStatus')?.textContent.includes('Check for updates again before installing')
  );
  assert.equal(await page.locator('#checkUpdates').isDisabled(), false,
    'saving settings should leave manual update checks available');
  assert.equal(await page.locator('#installUpdate').isDisabled(), true,
    'saving any settings must disable a stale pending update offer');
  await page.locator('.nav-item[data-view="updates"]').click();
  assert.equal(await page.locator('#installUpdate').isDisabled(), true,
    'returning to Updates must not resurrect an invalidated install offer');
  await page.locator('#checkUpdates').click();
  await page.waitForFunction(() => document.querySelector('#installUpdate')?.disabled === false,
    null, {timeout:5000});
  page.once('dialog', dialog => dialog.accept());
  await page.locator('#installUpdate').click();
  await page.waitForFunction(() => document.querySelector('#cancelUpdateInstall')?.hidden === false);
  for (let attempt = 0; attempt < 40 && !mockUpdateInstallStarted; attempt += 1) {
    await new Promise(resolve => setTimeout(resolve, 50));
  }
  assert.equal(mockUpdateInstallStarted, true, 'the install request should reach the mock host');
  expectingUpdateRequestAbort = true;
  await page.locator('#cancelUpdateInstall').click();
  assert.equal(await page.locator('#cancelUpdateInstall').textContent(), 'Cancelling…',
    'the cancel control should acknowledge the request immediately');
  if (releaseMockUpdateInstall) releaseMockUpdateInstall();
  await page.waitForFunction(() =>
    document.querySelector('#updateStatus')?.textContent.includes('installer was not launched'),
    null, { timeout: 10000 }
  );
  for (let attempt = 0; attempt < 120 && expectedUpdateRequestAborts === 0; attempt += 1) {
    await new Promise(resolve => setTimeout(resolve, 25));
  }
  expectingUpdateRequestAbort = false;
  assert.equal(expectedUpdateRequestAborts, 1,
    'only the one deliberately aborted update request should be ignored by the request-failure diagnostics');
  assert.equal(await page.locator('#cancelUpdateInstall').isHidden(), true,
    'the cancel control should disappear after cancellation is confirmed');
  assert.equal(await page.locator('#checkUpdates').isDisabled(), false,
    'a confirmed cancellation should allow another update check');
  assert.equal(mockUpdateStatus.launched, false,
    'a cancelled download must never be represented as a launched installer');

  expectingSimulatedUpdateFailure = true;
  mockUpdateInstallMode = 'fail';
  await page.locator('#checkUpdates').click();
  await page.waitForFunction(() => document.querySelector('#installUpdate')?.disabled === false);
  page.once('dialog', dialog => dialog.accept());
  await page.locator('#installUpdate').click();
  await page.waitForFunction(() =>
    document.querySelector('#updateStatus')?.textContent.includes('current installation was left unchanged'),
    null, { timeout: 5000 }
  );
  assert.equal(mockUpdateStatus.launched, false,
    'a failed installer start must never be reported as launched');
  assert.equal(await page.locator('#checkUpdates').isDisabled(), false,
    'the user should be able to re-check after a failed installer start');
  assert.equal(await page.locator('#cancelUpdateInstall').isHidden(), true,
    'the cancel control should be hidden after the failed attempt');
  expectingSimulatedUpdateFailure = false;
  assert.equal(expectedUpdateFailureResponses, 1,
    'the simulated installer launch failure should be the only expected update HTTP 500');
  assert.ok(expectedUpdateFailureConsoleErrors <= 1,
    'the simulated update failure may produce at most one expected Chromium console message');

  mockUpdateInstallMode = 'launch';
  await page.locator('#checkUpdates').click();
  await page.waitForFunction(() => document.querySelector('#installUpdate')?.disabled === false);
  page.once('dialog', dialog => dialog.accept());
  await page.locator('#installUpdate').click();
  await page.waitForFunction(() =>
    document.querySelector('#updateStatus')?.textContent.includes('Verified installer launched'),
    null, { timeout: 5000 }
  );
  assert.equal(mockUpdateStatus.launched, true,
    'successful installation request should only be shown as launched after host confirmation');
  assert.equal(await page.locator('#cancelUpdateInstall').isHidden(), true,
    'cancellation must not be offered after Setup has launched');

  await page.locator('.nav-item[data-view="triggers"]').click();
  const keyboardToggle = page.locator('label.switch:has(#keyboardEnabled)');
  const mouseToggle = page.locator('label.switch:has(#mouseEnabled)');
  const keyboardKey = page.locator('#keyboardKey');
  const mouseButton = page.locator('#mouseButton');
  assert.equal(await keyboardKey.isDisabled(), true,
    'the keyboard key selector should be disabled while the keyboard trigger is off');
  assert.equal(await mouseButton.isDisabled(), true,
    'the mouse button selector should be disabled while the mouse trigger is off');
  await keyboardToggle.click();
  assert.equal(await keyboardKey.isDisabled(), false,
    'enabling the keyboard trigger should enable its key selector immediately');
  assert.equal(await mouseButton.isDisabled(), true,
    'enabling the keyboard trigger must not enable the separate mouse selector');
  await mouseToggle.click();
  assert.equal(await mouseButton.isDisabled(), false,
    'enabling the mouse trigger should enable its button selector immediately');

  const keyboardOverride = page.locator('[data-trigger-override="keyboard"]');
  const keyboardOverrideSound = keyboardOverride.locator('[data-trigger-sound]');
  const keyboardOverrideCooldown = keyboardOverride.locator('[data-trigger-cooldown]');
  assert.equal(await keyboardOverrideSound.isDisabled(), false,
    'keyboard sound override should enable when its trigger is enabled');
  assert.equal(await keyboardOverrideSound.inputValue(), 'saved-key.wav',
    'enabling a trigger must preserve its saved sound override');
  await keyboardToggle.click();
  assert.equal(await keyboardOverrideSound.isDisabled(), true,
    'keyboard sound override should disable when its trigger is disabled');
  assert.equal(await keyboardOverrideCooldown.isDisabled(), true,
    'keyboard cooldown override should disable when its trigger is disabled');
  assert.equal(await keyboardOverrideSound.inputValue(), 'saved-key.wav',
    'disabling a trigger must not erase its saved sound override');

  const manualOverride = page.locator('[data-trigger-override="manualLaunch"]');
  assert.equal(await manualOverride.locator('[data-trigger-sound]').isDisabled(), true,
    'manual-launch overrides must remain disabled while the parent Windows startup trigger is off');
  assert.equal(await manualOverride.locator('[data-trigger-sound]').inputValue(), 'saved-manual.wav',
    'disabled manual-launch preferences must remain saved');
  await mouseToggle.click();
  assert.equal(await keyboardKey.isDisabled(), true,
    'disabling the keyboard trigger should disable its key selector again');
  assert.equal(await mouseButton.isDisabled(), true,
    'disabling the mouse trigger should disable its button selector again');

  // The fixture intentionally changed trigger controls without saving; accept
  // the new discard prompt before moving to the next settings section.
  page.once('dialog', dialog => {
    assert.equal(dialog.type(), 'confirm');
    assert.match(dialog.message(), /unsaved changes.*discard them/i);
    dialog.accept();
  });
  await page.locator('.nav-item[data-view="schedule"]').click();
  const scheduleAccuracyNote = page.locator('#scheduleAccuracyNote');
  await scheduleAccuracyNote.waitFor({ state: 'visible' });
  const timingDisclosure = await scheduleAccuracyNote.textContent();
  assert.match(timingDisclosure, /best-effort, not real-time/i,
    'the Schedule page must not imply exact timer deadlines');
  assert.match(timingDisclosure, /sleep\/resume/i,
    'the Schedule page must explain that Windows power transitions can delay a sound');
  assert.match(timingDisclosure, /1 ms.*requested timer cadence/i,
    'the Schedule page must explain that 1 ms is a requested cadence, not an audible guarantee');

  failNextStartupRead = true;
  expectingStartupFailure = true;
  await page.locator('.nav-item[data-view="startup"]').click();
  const startupToggle = page.locator('#startupEnabled');
  const startupSwitch = page.locator('label.switch:has(#startupEnabled)');
  await page.waitForFunction(() =>
    document.querySelector('#startupStatus')?.textContent.includes('Startup preference could not be read: Simulated Windows startup preference read failure.')
  );
  assert.equal(await startupToggle.isDisabled(), true,
    'the startup control must be disabled when Windows does not provide a trustworthy current value');
  const retryStartupRead = page.locator('#retryStartupRead');
  assert.equal(await retryStartupRead.isVisible(), true,
    'an unreadable Windows startup preference should expose a direct Retry check action');
  assert.equal(expectedStartupFailureResponses, 1,
    'the startup read failure should be the only expected failed startup request');
  await retryStartupRead.click();
  await page.waitForFunction(() => !document.querySelector('#startupEnabled')?.disabled &&
    document.querySelector('#startupStatus')?.textContent.includes('Disabled') &&
    document.querySelector('#retryStartupRead')?.hidden === true);
  await startupSwitch.waitFor({ state: 'visible' });
  assert.equal(await startupToggle.isChecked(), false, 'fresh-install fixture must default to no automatic Windows launch');
  failNextStartupWrite = true;
  await startupSwitch.click();
  await page.waitForFunction(() => document.querySelector('#startupEnabled')?.checked === false &&
    document.querySelector('#startupStatus')?.textContent.includes('Could not change startup preference: Simulated Windows startup preference write failure.'));
  assert.equal(startupEnabled, false,
    'a failed Windows startup write must leave the stored preference unchanged');
  assert.equal(await startupToggle.isDisabled(), false,
    'a failed startup write must leave the control available for an explicit retry');
  assert.equal(expectedStartupFailureResponses, 2,
    'startup read and write failures should be the only expected failed startup requests');
  assert.ok(expectedStartupFailureConsoleErrors <= 2,
    'startup failures may produce only the two expected handled Chromium console messages');
  expectingStartupFailure = false;
  await startupSwitch.click();
  await page.waitForFunction(() => document.querySelector('#startupEnabled')?.checked === true &&
    document.querySelector('#startupStatus')?.textContent.includes('Enabled'));
  assert.equal(startupEnabled, true, 'dashboard must persist enabling automatic startup');
  await page.locator('.nav-item[data-view="overview"]').click();
  assert.equal(await page.locator('#onboardingDefaultStartup').innerText(), 'On — launches at sign-in',
    'the first-run summary must reflect an explicitly enabled startup preference');
  await page.locator('.nav-item[data-view="startup"]').click();
  await startupSwitch.click();
  await page.waitForFunction(() => document.querySelector('#startupEnabled')?.checked === false &&
    document.querySelector('#startupStatus')?.textContent.includes('Disabled'));
  assert.equal(startupEnabled, false, 'dashboard must persist disabling automatic startup');
  await page.locator('.nav-item[data-view="overview"]').click();
  assert.equal(await page.locator('#onboardingDefaultStartup').innerText(), 'Off — manual launch only',
    'the first-run summary must reflect a disabled startup preference');

  const playButton = page.locator('#playButton');
  const playLabel = page.locator('#playButtonLabel');
  await playButton.click();

  try {
    await page.waitForFunction(() => {
      const button = document.querySelector('#playButton');
      return button?.disabled && document.querySelector('#playButtonLabel')?.textContent === 'PLAYING…';
    }, null, { timeout: 3000 });
  } catch (error) {
    const debug = await page.evaluate(() => ({
      buttonExists: !!document.querySelector('#playButton'),
      buttonDisabled: document.querySelector('#playButton')?.disabled ?? null,
      buttonLabel: document.querySelector('#playButtonLabel')?.textContent ?? null,
      buttonAriaLabel: document.querySelector('#playButton')?.getAttribute('aria-label') ?? null,
      heroStatus: document.querySelector('#heroStatus')?.textContent ?? null,
      toast: document.querySelector('#toast')?.textContent ?? null,
      toastVisible: document.querySelector('#toast')?.classList.contains('show') ?? null
    }));
    throw new Error('Playback did not enter PLAYING state: ' + JSON.stringify({
      ...debug,
      playRequests,
      hostStatePlaying: state.playing,
      networkTrace,
      diagnostics,
      timeout: error.message
    }));
  }

  assert.equal(await playButton.getAttribute('aria-label'), 'Sound playback in progress');
  assert.equal(await page.locator('#heroStatus').textContent(), 'Sound playing');

  // Simulate a second click dispatched by stale UI code or an automation bug.
  // The handler must still guard the request, not merely rely on the disabled
  // attribute preventing ordinary pointer clicks.
  await playButton.evaluate(element => {
    element.dispatchEvent(new MouseEvent('click', { bubbles: true, cancelable: true }));
  });

  assert.equal(playRequests, 1, 'a second click must not send another play request');
  assert.equal(await playButton.isDisabled(), true, 'the button stays disabled during playback');

  await page.waitForFunction(() => {
    const button = document.querySelector('#playButton');
    return button && !button.disabled &&
      document.querySelector('#playButtonLabel')?.textContent === 'PLAY FART' &&
      document.querySelector('#heroStatus')?.textContent === 'Farting enabled';
  }, null, { timeout: 5000 });

  assert.equal(playRequests, 1, 'playback completion must not trigger another command');
  assert.equal(state.totalFarts, 1, 'only one completed playback should be counted');

  // A real audio failure must release the pending UI reservation and surface
  // the host error rather than leaving the dashboard stuck in "Starting".
  expectingSimulatedPlayFailure = true;
  rejectNextPlay = true;
  await playButton.click();
  await page.waitForFunction(() => {
    const button = document.querySelector('#playButton');
    const toast = document.querySelector('#toast');
    return button && !button.disabled &&
      document.querySelector('#playButtonLabel')?.textContent === 'PLAY FART' &&
      toast?.textContent.includes('simulated-audio-device-failure');
  }, null, { timeout: 3000 });
  expectingSimulatedPlayFailure = false;
  assert.equal(expectedPlayFailureResponses, 1,
    'the simulated audio failure must be the only HTTP 500 and must come from POST /api/command');
  assert.ok(expectedPlayFailureConsoleErrors <= 1,
    'the simulated HTTP 500 may produce at most one expected Chromium console message');
  assert.equal(playRequests, 2, 'the simulated failed attempt should reach the API exactly once');
  assert.equal(await page.locator('#heroStatus').textContent(), 'Farting enabled',
    'a failed play request must reconcile the UI with the host state');
  assert.equal(state.totalFarts, 1, 'a failed play request must not count as completed playback');

  // Long intervals and future scheduled dates must render without integer/date
  // overflow, while exceptionally long names and messages must wrap on mobile.
  const longSoundName = 'custom-' + 'very-long-sound-name-'.repeat(8) + '.wav';
  const longActivityMessage = 'scheduled-playback-skipped-' + 'because-a-sound-is-still-playing-'.repeat(8);
  state.settings.hourlyEnabled = true;
  state.settings.intervalMilliseconds = 292 * 365 * 24 * 60 * 60 * 1000;
  state.nextFart = '2318-12-12T15:30:00.000Z';
  state.sounds = [{ name: longSoundName, size: 46, durationMs: 2500 }];
  state.settings.currentSound = longSoundName;
  state.events = [{ at: '2318-12-12T15:30:00.000Z', kind: 'scheduled', message: longActivityMessage }];
  await page.locator('#refreshBtn').click();
  await page.waitForFunction(() => document.querySelector('#summarySchedule')?.textContent === 'Every 292 years');
  assert.match(await page.locator('#nextFart').textContent(), /^Next scheduled sound /,
    'a valid far-future timestamp must not be rendered as an invalid date');

  await page.setViewportSize({ width: 320, height: 740 });
  await page.locator('#refreshBtn').click();
  const overviewLayout = await page.evaluate(() => {
    const offenders = [...document.querySelectorAll('body *')].map(element => {
      const rect = element.getBoundingClientRect();
      const style = getComputedStyle(element);
      return {
        tag: element.tagName.toLowerCase(),
        id: element.id,
        className: typeof element.className === 'string' ? element.className : '',
        left: Math.round(rect.left * 100) / 100,
        right: Math.round(rect.right * 100) / 100,
        width: Math.round(rect.width * 100) / 100,
        clientWidth: element.clientWidth,
        scrollWidth: element.scrollWidth,
        display: style.display,
        overflowX: style.overflowX,
        minWidth: style.minWidth,
        gridTemplateColumns: style.gridTemplateColumns
      };
    }).filter(item => item.right > innerWidth + 1 || item.left < -1)
      .sort((a, b) => b.right - a.right)
      .slice(0, 20);
    return {
      viewport: innerWidth,
      scrollX,
      documentWidth: document.documentElement.scrollWidth,
      bodyWidth: document.body.scrollWidth,
      activity: document.querySelector('#recentEvents .event-message')?.getBoundingClientRect().toJSON(),
      offenders
    };
  });
  assert.ok(overviewLayout.documentWidth <= overviewLayout.viewport,
    'long activity messages must not create horizontal page overflow at 320px: ' + JSON.stringify(overviewLayout));
  assert.ok(overviewLayout.activity && overviewLayout.activity.right <= overviewLayout.viewport + 1,
    'long activity messages must stay inside the mobile viewport');

  await page.locator('.nav-item[data-view="sounds"]').click();
  const soundLayout = await page.locator('#soundList .sound-meta b').evaluate(element => ({
    viewport: innerWidth,
    documentWidth: document.documentElement.scrollWidth,
    clientWidth: element.clientWidth,
    scrollWidth: element.scrollWidth,
    right: element.getBoundingClientRect().right
  }));
  assert.ok(soundLayout.documentWidth <= soundLayout.viewport,
    'long sound filenames must not create horizontal page overflow at 320px');
  assert.ok(soundLayout.scrollWidth <= soundLayout.clientWidth + 1,
    'long sound filenames must wrap within their grid column');
  assert.ok(soundLayout.right <= soundLayout.viewport + 1,
    'long sound filename must stay inside the mobile viewport');

  // Exercise every dashboard section across phone, tablet and landscape
  // viewports. A horizontally scrollable navigation strip is acceptable; the
  // page and active content must never gain horizontal overflow.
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
    await page.setViewportSize({ width: viewport.width, height: viewport.height });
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
              label: element.getAttribute('aria-label') || element.textContent.trim().slice(0, 35),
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
          pageTitle: document.querySelector('#pageTitle')?.textContent,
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

    const touchTargets = await page.locator('.nav-item:not([hidden])').evaluateAll(items =>
      items.map(item => ({
        view: item.dataset.view,
        height: item.getBoundingClientRect().height
      }))
    );
    for (const target of touchTargets) {
      assert.ok(target.height >= 44,
        target.view + ' navigation target is only ' + target.height + 'px high in ' + viewport.label);
    }
  }

  // Keyboard navigation must move through the sidebar in document order,
  // expose the focus ring and activate the selected view with Enter.
  await page.setViewportSize({ width: 1280, height: 900 });
  await page.locator('.nav-item[data-view="overview"]').focus();
  await page.keyboard.press('Tab');
  const keyboardFocus = await page.evaluate(() => ({
    view: document.activeElement?.dataset?.view || '',
    outlineStyle: getComputedStyle(document.activeElement).outlineStyle,
    outlineWidth: getComputedStyle(document.activeElement).outlineWidth
  }));
  assert.equal(keyboardFocus.view, 'triggers',
    'Tab from Overview should move to the next dashboard section');
  assert.equal(keyboardFocus.outlineStyle, 'solid',
    'keyboard-focused navigation must show a visible outline');
  assert.ok(parseFloat(keyboardFocus.outlineWidth) >= 2,
    'keyboard focus outline must be at least 2px wide');
  await page.keyboard.press('Enter');
  await page.waitForFunction(() =>
    document.querySelector('#view-triggers')?.classList.contains('active') &&
    document.querySelector('.nav-item[data-view="triggers"]')?.getAttribute('aria-current') === 'page'
  );
  assert.equal(await page.locator('#pageTitle').textContent(), 'Triggers',
    'keyboard activation must update the page title');

  // Every control in the active views must expose a programmatic name, and
  // form fields must have a label association or explicit accessible name.
  for (const view of availableViews) {
    await page.locator('.nav-item[data-view="' + view + '"]').click();
    const audit = await page.evaluate(() => {
      const active = document.querySelector('.view.active');
      const visible = element => {
        const style = getComputedStyle(element);
        return style.display !== 'none' && style.visibility !== 'hidden' &&
          !element.closest('[hidden]');
      };
      const text = value => (value || '').replace(/\s+/g, ' ').trim();
      const labelledBy = element => {
        const ids = (element.getAttribute('aria-labelledby') || '').split(/\s+/).filter(Boolean);
        return ids.map(id => document.getElementById(id)?.textContent || '').join(' ');
      };
      const controls = [...(active?.querySelectorAll('button,a,input,select,textarea') || [])]
        .filter(visible)
        .map(element => {
          const labels = [...(element.labels || [])].map(label => label.textContent).join(' ');
          const name = text(element.getAttribute('aria-label') || labelledBy(element) ||
            labels || element.getAttribute('title') || element.innerText ||
            (element.tagName === 'IMG' ? element.alt : ''));
          return {
            tag: element.tagName.toLowerCase(),
            id: element.id,
            type: element.getAttribute('type') || '',
            name
          };
        });
      return {
        unnamedButtons: controls.filter(item => item.tag === 'button' && !item.name),
        unnamedLinks: controls.filter(item => item.tag === 'a' && !item.name),
        unnamedFields: controls.filter(item =>
          ['input', 'select', 'textarea'].includes(item.tag) &&
          item.type !== 'hidden' && !item.name
        )
      };
    });
    assert.deepEqual(audit.unnamedButtons, [],
      view + ' view has buttons without accessible names: ' + JSON.stringify(audit.unnamedButtons));
    assert.deepEqual(audit.unnamedLinks, [],
      view + ' view has links without accessible names: ' + JSON.stringify(audit.unnamedLinks));
    assert.deepEqual(audit.unnamedFields, [],
      view + ' view has form fields without accessible names: ' + JSON.stringify(audit.unnamedFields));
  }

  // Host device management labels the scope of each action before it is used.
  await page.locator('.nav-item[data-view="devices"]').click();
  const actionGuide = await page.locator('#deviceActionGuide').innerText();
  assert.match(actionGuide, /Rename changes only the label/i);
  assert.match(actionGuide, /Revoke removes one controller's approval/i);
  assert.match(actionGuide, /Revoke all removes every controller approval and cancels all pending pairing requests/i);
  assert.match(actionGuide, /Reset trust store is a recovery action/i);
  assert.match(actionGuide, /disables remote control and requires every controller to pair again/i);
  assert.match(actionGuide, /cannot be undone/i);

  // Host device management supports renaming without revoking or re-pairing.
  const renameDeviceButton = page.locator('[data-rename-controller="' + mockControllerId + '"]');
  assert.equal(await renameDeviceButton.count(), 1,
    'host Devices page should provide a rename action for each trusted controller');
  page.once('dialog', dialog => {
    assert.equal(dialog.type(), 'prompt');
    assert.match(dialog.message(), /Rename "Office laptop"\?/);
    assert.match(dialog.message(), /changes only the display label/i);
    assert.match(dialog.message(), /device ID and credentials stay the same/i);
    dialog.dismiss();
  });
  await renameDeviceButton.click();
  assert.equal(controllerRenameRequests, 0,
    'cancelling rename must not change the trusted-device label');
  assert.match(await page.locator('#controllerList').textContent(), /Office laptop/);
  page.once('dialog', dialog => {
    assert.equal(dialog.type(), 'prompt');
    dialog.accept('Kitchen tablet');
  });
  await renameDeviceButton.click();
  await page.waitForFunction(() =>
    document.querySelector('#controllerList')?.textContent.includes('Kitchen tablet')
  );
  assert.equal(controllerRenameRequests, 1,
    'renaming a trusted device should send exactly one host-only request');
  assert.match(await page.locator('#controllerList').textContent(), /Seen \d+ seconds ago|Seen just now/,
    'device presence should be described as recent authenticated activity, not a guaranteed live connection');
  // Extremely long controller labels must wrap inside the paired-device row
  // instead of forcing the host dashboard wider than a phone viewport.
  const originalDevicesViewport = page.viewportSize() || {width:1280,height:720};
  const longDeviceName = 'FartClockController' + 'verylongdevicewithoutspaces'.repeat(8);
  mockControllerName = longDeviceName;
  await page.locator('#refreshDevices').click();
  await page.waitForFunction(name =>
    document.querySelector('#controllerList')?.textContent.includes(name),
    longDeviceName
  );
  for (const viewport of [{width:320,height:740},{width:390,height:844}]) {
    await page.setViewportSize(viewport);
    const deviceLayout = await page.evaluate(id => {
      const button = document.querySelector('[data-rename-controller="' + id + '"]');
      const row = button?.closest('.device-row');
      return {
        viewport: innerWidth,
        document: document.documentElement.scrollWidth,
        body: document.body.scrollWidth,
        row: row?.getBoundingClientRect().toJSON(),
        name: row?.querySelector('.device-copy b')?.getBoundingClientRect().toJSON()
      };
    }, mockControllerId);
    assert.ok(deviceLayout.document <= deviceLayout.viewport,
      'long trusted-device names must not overflow the document at ' + viewport.width + 'px: ' + JSON.stringify(deviceLayout));
    assert.ok(deviceLayout.body <= deviceLayout.viewport,
      'long trusted-device names must not overflow the body at ' + viewport.width + 'px: ' + JSON.stringify(deviceLayout));
    assert.ok(deviceLayout.row && deviceLayout.row.right <= viewport.width,
      'trusted-device row must stay within the viewport at ' + viewport.width + 'px');
    assert.ok(deviceLayout.name && deviceLayout.name.right <= viewport.width,
      'trusted-device name must wrap inside the row at ' + viewport.width + 'px');
  }
  mockControllerName = 'Kitchen tablet';
  await page.setViewportSize(originalDevicesViewport);
  await page.locator('#refreshDevices').click();
  await page.waitForFunction(() =>
    document.querySelector('#controllerList')?.textContent.includes('Kitchen tablet')
  );

  const revokeSingleButton = page.locator('[data-revoke-controller="' + secondMockControllerId + '"]');
  page.once('dialog', dialog => {
    assert.equal(dialog.type(), 'confirm');
    assert.match(dialog.message(), /Revoke access for "Office desktop"\?/);
    assert.match(dialog.message(), /ends its current remote session immediately/i);
    assert.match(dialog.message(), /new pairing request and be approved again/i);
    dialog.dismiss();
  });
  await revokeSingleButton.click();
  assert.equal(revokeSingleRequests, 0,
    'cancelling single-device revocation must leave its approval intact');
  page.once('dialog', dialog => {
    assert.equal(dialog.type(), 'confirm');
    dialog.accept();
  });
  await revokeSingleButton.click();
  await page.waitForFunction(() =>
    !document.querySelector('#controllerList')?.textContent.includes('Office desktop')
  );
  assert.equal(revokeSingleRequests, 1,
    'revoking one device should send exactly one host-only request');
  assert.equal(await page.locator('#controllerList [data-revoke-controller]').count(), 1,
    'revoking one controller should retain the other trusted device');


  const revokeAllButton = page.locator('#revokeAllDevices');
  assert.equal(await revokeAllButton.isEnabled(), true,
    'Revoke all should be available while a trusted device exists');
  page.once('dialog', dialog => {
    assert.equal(dialog.type(), 'confirm');
    assert.match(dialog.message(), /Revoke all 1 paired device\(s\)\?/);
    assert.match(dialog.message(), /Any pending pairing requests will also be cancelled/i);
    assert.match(dialog.message(), /This cannot be undone/i);
    dialog.dismiss();
  });
  await revokeAllButton.click();
  assert.equal(revokeAllRequests, 0,
    'cancelling the revoke-all confirmation must not send a request');
  assert.equal(await revokeAllButton.isEnabled(), true,
    'cancelling revoke-all must leave the trusted devices unchanged');

  page.once('dialog', dialog => {
    assert.equal(dialog.type(), 'confirm');
    dialog.accept();
  });
  await revokeAllButton.click();
  await page.waitForFunction(() =>
    document.querySelector('#controllerList')?.textContent.includes('No paired devices.')
  );
  assert.equal(revokeAllRequests, 1,
    'confirming revoke-all should send exactly one host-only request');
  assert.equal(await revokeAllButton.isEnabled(), false,
    'Revoke all must be disabled once there are no trusted devices');

  // A corrupt/unreadable trust store exposes a recovery-only reset action.
  trustStoreNeedsReset = true;
  await page.locator('#refreshDevices').click();
  const resetTrustStoreButton = page.locator('#resetTrustStore');
  await resetTrustStoreButton.waitFor({state: 'visible'});
  const trustWarning = await page.locator('#trustStoreWarning').innerText();
  assert.match(trustWarning, /cannot be read/i);
  assert.match(trustWarning, /removes all paired controllers and pending requests/i);
  assert.equal(trustStoreResetRequests, 0);

  page.once('dialog', dialog => {
    assert.equal(dialog.type(), 'confirm');
    assert.match(dialog.message(), /permanently removes every paired controller and pending pairing request/i);
    assert.match(dialog.message(), /disables remote control/i);
    assert.match(dialog.message(), /requires every controller to pair and be approved again/i);
    assert.match(dialog.message(), /cannot be undone/i);
    dialog.dismiss();
  });
  await resetTrustStoreButton.click();
  assert.equal(trustStoreResetRequests, 0,
    'cancelling trust-store recovery must not issue a reset request');
  assert.equal(await resetTrustStoreButton.isVisible(), true,
    'cancelling trust-store recovery must leave the recovery action available');

  page.once('dialog', dialog => {
    assert.equal(dialog.type(), 'confirm');
    dialog.accept();
  });
  await resetTrustStoreButton.click();
  await page.waitForFunction(() =>
    document.querySelector('#trustStoreWarning')?.hidden === true &&
    document.querySelector('#resetTrustStore')?.hidden === true &&
    document.querySelector('#controllerList')?.textContent.includes('No paired devices.')
  );
  assert.equal(trustStoreResetRequests, 1,
    'confirming trust-store recovery should send exactly one host-only reset request');
  assert.match(await page.locator('#toast').innerText(), /remote control is disabled/i);

  // Sound uploads use the progress-aware request path and retain a useful
  // completion message after the library refresh has finished.
  await page.locator('.nav-item[data-view="sounds"]').click();
  state.sounds.push({ name: 'default.wav', size: 85070, durationMs: 2500 });
  await page.locator('#refreshBtn').click();
  const uploadLimits = await page.locator('.upload-panel > p').textContent();
  assert.ok(uploadLimits.includes('10 MB per sound') && uploadLimits.includes('64 sounds') && uploadLimits.includes('100 MB total'),
    'the Sound Library should explain the per-file, file-count and total-storage limits');
  const previewExplanation = await page.locator('.sound-preview-help').textContent();
  assert.ok(previewExplanation.includes('once') &&
    previewExplanation.includes('selected sound') &&
    previewExplanation.includes('playback totals'),
    'sound library should explain that previews are one-off and do not affect the selected sound or playback totals');
  assert.equal(
    await page.locator('[data-preview-sound="' + longSoundName + '"]').textContent(),
    'Preview',
    'sound preview control should use an explicit action label rather than a play glyph'
  );
  const displayedSoundMetadata = await page.locator('#soundList').textContent();
  assert.equal(await page.locator('[data-select-sound="default.wav"]').textContent(), 'Restore default',
    'the built-in sound must provide a clear restore-default action');
  assert.ok(displayedSoundMetadata.includes('WAV') && displayedSoundMetadata.includes('00:02'),
    'sound library should display the WAV format and parsed duration when available; rendered text: ' + JSON.stringify(displayedSoundMetadata));
  assert.equal(await page.locator('#uploadProgress').isHidden(), true,
    'upload progress should be hidden before a file is selected');
  await page.locator('#soundUpload').setInputFiles({
    name: 'progress-test.wav',
    mimeType: 'audio/wav',
    buffer: Buffer.from('RIFF0000WAVEfmt ')
  });
  await page.waitForFunction(() =>
    document.querySelector('#uploadStatus')?.textContent.includes('Select the new sound in the library.') &&
    document.querySelector('#uploadProgress')?.hidden === true
  );
  assert.equal(soundUploadRequests, 1,
    'selecting a WAV should submit exactly one upload request');
  assert.equal(await page.locator('#uploadProgress').isHidden(), true,
    'upload progress should be hidden once the request completes');
  assert.equal(await page.locator('[data-delete-sound="progress-test.wav"]').count(), 1,
    'a successful upload should make the new sound available for deletion');

  // Cancelling a destructive action must not send a request or alter the library.
  page.once('dialog', dialog => {
    assert.equal(dialog.type(), 'confirm');
    dialog.dismiss();
  });
  await page.locator('[data-delete-sound="progress-test.wav"]').click();
  assert.equal(soundDeleteRequests, 0, 'cancelled sound deletion must not reach the host');
  assert.equal(await page.locator('[data-delete-sound="progress-test.wav"]').count(), 1,
    'cancelling deletion must retain the sound');

  // A failed deletion must leave the row in place and report that outcome.
  rejectNextSoundDelete = true;
  expectingSoundDeleteFailure = true;
  page.once('dialog', dialog => dialog.accept());
  await page.locator('[data-delete-sound="progress-test.wav"]').click();
  await page.waitForFunction(() => document.querySelector('#toast')?.textContent.includes('Simulated sound deletion failure.'));
  expectingSoundDeleteFailure = false;
  assert.equal(soundDeleteRequests, 1);
  assert.equal(expectedSoundDeleteResponses, 1);
  assert.ok(expectedSoundDeleteConsoleErrors <= 1);
  assert.equal(await page.locator('[data-delete-sound="progress-test.wav"]').count(), 1,
    'failed deletion must keep the sound available');

  // A confirmed successful deletion removes the user sound from the host library.
  page.once('dialog', dialog => dialog.accept());
  await page.locator('[data-delete-sound="progress-test.wav"]').click();
  await page.locator('[data-delete-sound="progress-test.wav"]').waitFor({state: 'detached'});
  assert.equal(soundDeleteRequests, 2, 'one failed and one successful delete should be sent');
  assert.equal(state.sounds.some(sound => sound.name === 'progress-test.wav'), false,
    'successful deletion should remove only the requested user sound');
  assert.equal(await page.locator('[data-delete-sound="default.wav"]').count(), 0,
    'the built-in default sound must never expose a delete button');

  expectingInvalidSoundUpload = true;
  await page.locator('#soundUpload').setInputFiles({
    name: 'invalid-format.wav',
    mimeType: 'audio/wav',
    buffer: Buffer.from('not a supported WAV')
  });
  await page.waitForFunction(() =>
    document.querySelector('#uploadStatus')?.textContent.includes('Only uncompressed PCM WAV files are supported.') &&
    document.querySelector('#uploadProgress')?.hidden === true
  );
  expectingInvalidSoundUpload = false;
  assert.equal(soundUploadRequests, 2,
    'server-side WAV validation should be displayed after the second upload request');
  assert.equal(expectedInvalidSoundResponses, 1,
    'the intentionally rejected WAV upload should be the only expected HTTP 400');
  assert.ok(expectedInvalidSoundConsoleErrors <= 1,
    'the intentionally rejected WAV upload may produce at most one expected Chromium console message');
  assert.equal(await page.locator('#uploadProgress').isHidden(), true,
    'upload progress should be hidden after a rejected upload');

  await page.locator('#soundUpload').setInputFiles({
    name: 'oversized.wav',
    mimeType: 'audio/wav',
    buffer: Buffer.alloc(10 * 1024 * 1024 + 1)
  });
  await page.waitForFunction(() =>
    document.querySelector('#uploadStatus')?.textContent.includes('larger than the 10 MB per-sound limit.')
  );
  assert.equal(soundUploadRequests, 2,
    'oversized files must be rejected before an upload request is sent');
  assert.equal(await page.locator('#uploadProgress').isHidden(), true,
    'oversized files must not display an active upload progress bar');

  // Structured Activity entries show the source, trigger, sound, controller
  // and outcome while legacy free-text system events remain readable.
  state.events = [
    {
      at: '2026-12-14T12:33:00.000Z',
      kind: 'play',
      message: 'Playback accepted',
      source: 'tray',
      trigger: 'Tray double-click',
      sound: 'default.wav',
      result: 'accepted'
    },
    {
      at: '2026-12-14T12:32:00.000Z',
      kind: 'play',
      message: 'Playback started',
      source: 'tray',
      trigger: 'Tray double-click',
      sound: 'default.wav',
      result: 'started'
    },
    {
      at: '2026-12-14T12:30:00.000Z',
      kind: 'play',
      message: 'Playback completed',
      source: 'remote',
      trigger: 'Remote play',
      sound: 'default.wav',
      result: 'completed',
      controllerName: 'Kitchen tablet'
    },
    {
      at: '2026-12-14T12:29:00.000Z',
      kind: 'blocked',
      message: 'Playback blocked',
      source: 'keyboard',
      trigger: 'Keyboard · F8',
      sound: 'default.wav',
      result: 'blocked',
      reason: 'Quiet hours are active'
    },
    {
      at: '2026-12-14T12:28:00.000Z',
      kind: 'blocked',
      message: 'Scheduled playback skipped',
      source: 'schedule',
      trigger: 'Schedule',
      sound: 'default.wav',
      result: 'skipped',
      reason: 'Another sound was already playing'
    },
    {
      at: '2026-12-14T12:27:00.000Z',
      kind: 'error',
      message: 'Audio playback failed',
      source: 'keyboard',
      trigger: 'Keyboard · F8',
      sound: 'default.wav',
      result: 'failed',
      reason: 'The audio device is unavailable'
    },
    {
      at: '2026-12-14T12:26:00.000Z',
      kind: 'system',
      message: 'FartClock started'
    }
  ];
  await page.locator('.nav-item[data-view="activity"]').click();
  await page.locator('#refreshActivity').click();
  await page.waitForFunction(() =>
    document.querySelector('#allEvents')?.textContent.includes('Kitchen tablet')
  );
  const activityText = await page.locator('#allEvents').textContent();
  for (const expected of [
    'Remote controller', 'Remote play', 'Sound · default.wav',
    'Device · Kitchen tablet', 'Accepted', 'Started', 'Completed',
    'Keyboard', 'Keyboard · F8', 'Blocked', 'Skipped', 'Failed',
    'Quiet hours are active', 'Another sound was already playing',
    'The audio device is unavailable', 'FartClock started'
  ]) {
    assert.ok(activityText.includes(expected),
      'Activity view should display structured or legacy detail: missing ' + expected +
      '; rendered Activity text: ' + JSON.stringify(activityText));
  }
  const activityResultClasses = await page.locator('#allEvents .event-result').evaluateAll(elements =>
    elements.map(element => Array.from(element.classList).find(name => name.startsWith('event-result-'))).sort()
  );
  assert.deepEqual(activityResultClasses, [
    'event-result-accepted', 'event-result-blocked', 'event-result-completed',
    'event-result-failed', 'event-result-skipped', 'event-result-started'
  ], 'Activity must render six distinct playback outcomes');

  assert.equal(await page.locator('#clearActivity').isVisible(), true,
    'host dashboard should show the clear Activity action');

  // Cancellation must leave the Activity history and all other host state alone.
  const historyBeforeCancel = state.events.length;
  page.once('dialog', dialog => {
    assert.equal(dialog.type(), 'confirm');
    dialog.dismiss();
  });
  await page.locator('#clearActivity').click();
  assert.equal(activityClearRequests, 0, 'cancelled Activity clear must not call the host');
  assert.equal(state.events.length, historyBeforeCancel, 'cancelled Activity clear must retain history');

  // Failure feedback must not make the UI pretend that history was removed.
  rejectNextActivityClear = true;
  expectingActivityClearFailure = true;
  page.once('dialog', dialog => dialog.accept());
  await page.locator('#clearActivity').click();
  await page.waitForFunction(() => document.querySelector('#toast')?.textContent.includes('Simulated Activity clear failure.'));
  expectingActivityClearFailure = false;
  assert.equal(activityClearRequests, 1);
  assert.equal(expectedActivityClearResponses, 1);
  assert.ok(expectedActivityClearConsoleErrors <= 1);
  assert.equal(state.events.length, historyBeforeCancel, 'failed Activity clear must leave host history intact');
  assert.equal(await page.locator('#clearActivity').isDisabled(), false,
    'Activity clear button must recover after a failed request');

  // Successful clearing changes only the in-memory event list.
  const enabledBeforeClear = state.enabled;
  const totalBeforeClear = state.totalFarts;
  const soundBeforeClear = state.currentSound;
  page.once('dialog', dialog => dialog.accept());
  await page.locator('#clearActivity').click();
  await page.waitForFunction(() =>
    document.querySelector('#allEvents')?.textContent.includes('Nothing has happened yet.')
  );
  assert.equal(activityClearRequests, 2, 'one failed and one successful Activity clear should be sent');
  assert.equal(state.events.length, 0, 'the in-memory Activity list should be cleared');
  assert.equal(state.enabled, enabledBeforeClear, 'Activity clear must not alter master enablement');
  assert.equal(state.totalFarts, totalBeforeClear, 'Activity clear must not alter playback totals');
  assert.equal(state.currentSound, soundBeforeClear, 'Activity clear must not change the selected sound');
  assert.equal(state.sounds.some(sound => sound.name === 'default.wav'), true,
    'Activity clear must leave the sound library untouched');

  assert.equal(await page.locator('#exportDiagnostics').isVisible(), true,
    'host dashboard should show the diagnostics export action');
  const diagnosticsDownloadPromise = page.waitForEvent('download');
  await page.locator('#exportDiagnostics').click();
  const diagnosticsDownload = await diagnosticsDownloadPromise;
  assert.equal(diagnosticsDownload.suggestedFilename(), 'fartclock-diagnostics.json');
  assert.equal(diagnosticsExportRequests, 1,
    'export action should request the host diagnostics endpoint exactly once');

  // The dashboard's documented reduced-motion mode must suppress meaningful
  // animation/transition timing, while small helper text keeps its contrast.
  await page.emulateMedia({ reducedMotion: 'reduce' });
  const accessibilityStyles = await page.evaluate(() => {
    const seconds = value => {
      const number = parseFloat(value) || 0;
      return value.trim().endsWith('ms') ? number / 1000 : number;
    };
    const motion = getComputedStyle(document.querySelector('.switch span'));
    const luminance = value => {
      const [r, g, b] = value.match(/[\d.]+/g).slice(0, 3).map(Number).map(c => {
        c /= 255;
        return c <= 0.04045 ? c / 12.92 : Math.pow((c + 0.055) / 1.055, 2.4);
      });
      return 0.2126 * r + 0.7152 * g + 0.0722 * b;
    };
    const ratio = (a, b) => {
      const first = luminance(a);
      const second = luminance(b);
      return (Math.max(first, second) + 0.05) / (Math.min(first, second) + 0.05);
    };
    const dim = getComputedStyle(document.querySelector('.hint')).color;
    const panel = getComputedStyle(document.querySelector('.panel')).backgroundColor;
    const background = getComputedStyle(document.body).backgroundColor;
    return {
      transition: seconds(motion.transitionDuration),
      animation: seconds(motion.animationDuration),
      dimOnPanel: ratio(dim, panel),
      dimOnBackground: ratio(dim, background)
    };
  });
  assert.ok(accessibilityStyles.transition <= 0.001,
    'reduced-motion mode must suppress control transitions: ' + JSON.stringify(accessibilityStyles));
  assert.ok(accessibilityStyles.animation <= 0.001,
    'reduced-motion mode must suppress control animations: ' + JSON.stringify(accessibilityStyles));
  assert.ok(accessibilityStyles.dimOnPanel >= 4.5,
    'helper text must meet normal-text contrast on dashboard panels: ' + JSON.stringify(accessibilityStyles));
  assert.ok(accessibilityStyles.dimOnBackground >= 4.5,
    'muted text token must meet normal-text contrast on the page: ' + JSON.stringify(accessibilityStyles));
  await page.emulateMedia({ reducedMotion: 'no-preference' });

  // A paired controller uses a different hostname and must never call the
  // host-only device-management API, even though the host metadata is visible.
  const devicesPage = await context.newPage();
  await devicesPage.goto(baseUrl + '?view=devices', {waitUntil: 'load'});
  await devicesPage.waitForFunction(() =>
    document.querySelector('.nav-item[data-view="devices"]')?.classList.contains('active')
  );
  assert.equal(await devicesPage.locator('#view-overview').evaluate(element => element.classList.contains('active')), false,
    'the explicit tray Devices URL should not open the Overview view');
  await devicesPage.close();

  const hostDeviceRequestsBeforeRemote = hostDeviceRequests;
  const remotePage = await context.newPage();
  remotePage.on('pageerror', error => diagnostics.push('remote pageerror: ' + error.message));
  await remotePage.goto('http://fartclock-remote.test:' + address.port + '/', { waitUntil: 'load' });
  await remotePage.waitForFunction(() =>
    document.querySelector('#sessionRole')?.textContent === 'Authenticated remote controller' &&
    document.querySelector('#overviewRemoteControl')?.textContent === 'Enabled'
  );
  assert.equal(await remotePage.locator('#overviewHostName').textContent(), 'Office desktop',
    'paired controllers should see the name of the host computer they control');
  assert.equal(await remotePage.locator('#overviewTrustedDevices').textContent(), 'Host only',
    'trusted-device inventory must remain host-only');
  assert.equal(await remotePage.locator('#logoutButton').isHidden(), false,
    'an authenticated remote controller session should show Log out');
  assert.equal(await remotePage.locator('#devicesNav').isHidden(), true,
    'an authenticated remote controller session must not expose host-only device management');
  assert.equal(await remotePage.locator('#startupNav').isHidden(), true,
    'an authenticated remote controller session must not expose host-only startup settings');
  assert.equal(hostDeviceRequests, hostDeviceRequestsBeforeRemote,
    'a paired remote controller must not request the host-only device-management endpoint');
  await remotePage.close();

  failNextConnect = true;
  const unclassifiedPage = await context.newPage();
  await unclassifiedPage.goto(baseUrl, {waitUntil: 'load'});
  await unclassifiedPage.waitForFunction(() =>
    document.querySelector('#sessionRole')?.textContent === 'Session status unavailable'
  );
  assert.equal(await unclassifiedPage.locator('#overviewRemoteControl').textContent(), 'Unavailable',
    'a failed host-local classification must not imply remote authorisation');
  assert.equal(await unclassifiedPage.locator('#devicesNav').isHidden(), true,
    'unclassified sessions must keep host-only device controls hidden');
  assert.equal(await unclassifiedPage.locator('#startupNav').isHidden(), true,
    'unclassified sessions must keep host-only startup controls hidden');
  assert.equal(await unclassifiedPage.locator('#logoutButton').isHidden(), true,
    'unclassified sessions must not show a remote logout action');
  await unclassifiedPage.close();

  // A failed settings write must keep the editable draft visible and
  // permit a later retry without changing the persisted host settings.
  await page.locator('.nav-item[data-view="triggers"]').click();
  const keyboardEnabled = page.locator('#keyboardEnabled');
  await keyboardEnabled.evaluate(input => {
    input.checked = true;
    input.dispatchEvent(new Event('change', {bubbles: true}));
  });
  rejectNextSettingsSave = true;
  expectingSettingsSaveFailure = true;
  await page.locator('#saveTriggers').click();
  await page.waitForFunction(() =>
    document.querySelector('#toast')?.textContent.includes('Settings were not saved') &&
    document.querySelector('#toast')?.textContent.includes('Simulated settings save failure.')
  );
  expectingSettingsSaveFailure = false;
  assert.equal(expectedSettingsSaveResponses, 1);
  assert.ok(expectedSettingsSaveConsoleErrors <= 1);
  assert.equal(await keyboardEnabled.isChecked(), true,
    "failed save should retain the user's edited trigger value in the form");
  assert.equal(settings.keyboardEnabled, false,
    'failed save must not mutate the persisted host settings');
  assert.equal(await page.locator('#saveTriggers').isDisabled(), false,
    'save must remain available for retry after a server failure');

  await page.locator('#saveTriggers').click();
  await page.waitForFunction(() => document.querySelector('#toast')?.textContent.includes('Settings saved on this computer.'));
  assert.equal(settings.keyboardEnabled, true,
    'a successful retry should persist the retained trigger draft');
  await keyboardEnabled.evaluate(input => {
    input.checked = false;
    input.dispatchEvent(new Event('change', {bubbles: true}));
  });
  const restoreTriggerResponse = page.waitForResponse(response =>
    new URL(response.url()).pathname === '/api/settings' && response.status() === 200
  );
  await page.locator('#saveTriggers').click();
  await restoreTriggerResponse;
  assert.equal(settings.keyboardEnabled, false,
    'the browser fixture should restore the original trigger setting after the retry test');

  // Navigation must not silently throw away a dirty settings form.
  await keyboardEnabled.evaluate(input => {
    input.checked = true;
    input.dispatchEvent(new Event('change', {bubbles: true}));
  });
  page.once('dialog', dialog => {
    assert.equal(dialog.type(), 'confirm');
    assert.match(dialog.message(), /unsaved changes.*discard them/i);
    dialog.dismiss();
  });
  await page.locator('.nav-item[data-view="schedule"]').click();
  assert.equal(await page.locator('#view-triggers').evaluate(el => el.classList.contains('active')), true,
    'cancelling the discard prompt must keep the user on the edited section');
  assert.equal(await keyboardEnabled.isChecked(), true,
    'cancelling navigation must retain the unsaved form draft');

  page.once('dialog', dialog => {
    assert.equal(dialog.type(), 'confirm');
    dialog.accept();
  });
  await page.locator('.nav-item[data-view="schedule"]').click();
  await page.waitForFunction(() => document.querySelector('#view-schedule')?.classList.contains('active'));
  assert.equal(settings.keyboardEnabled, false,
    'discarding a draft must not change the persisted host setting');
  await page.locator('.nav-item[data-view="triggers"]').click();
  assert.equal(await keyboardEnabled.isChecked(), false,
    'confirmed discard must restore the last saved trigger setting');

  // Manual refresh must ask before discarding an edited settings form.
  await keyboardEnabled.evaluate(input => {
    input.checked = true;
    input.dispatchEvent(new Event('change', {bubbles: true}));
  });
  page.once('dialog', dialog => {
    assert.equal(dialog.type(), 'confirm');
    assert.match(dialog.message(), /unsaved changes.*discard them/i);
    dialog.dismiss();
  });
  await page.locator('#refreshBtn').click();
  assert.equal(await keyboardEnabled.isChecked(), true,
    'cancelling refresh must preserve the unsaved trigger draft');
  const manualRefreshResponse = page.waitForResponse(response =>
    new URL(response.url()).pathname === '/api/state' && response.status() === 200
  );
  page.once('dialog', dialog => {
    assert.equal(dialog.type(), 'confirm');
    dialog.accept();
  });
  await page.locator('#refreshBtn').click();
  await manualRefreshResponse;
  assert.equal(await keyboardEnabled.isChecked(), false,
    'confirming refresh should discard the unsaved draft and restore saved host settings');

  // Invalid duration input must be rejected locally before any settings
  // request is sent, while preserving the user's value for correction.
  await page.locator('.nav-item[data-view="schedule"]').click();
  const intervalValue = page.locator('#intervalValue');
  const intervalUnit = page.locator('#intervalUnit');
  const originalIntervalValue = await intervalValue.inputValue();
  const originalIntervalUnit = await intervalUnit.inputValue();
  const savedIntervalBeforeInvalid = settings.intervalMilliseconds;
  const writesBeforeInvalidDuration = settingsWriteRequests;
  await intervalValue.fill('0');
  await page.locator('#saveSchedule').click();
  await page.waitForFunction(() =>
    document.querySelector('#toast')?.textContent.includes('Enter a valid interval of at least 1 millisecond.')
  );
  assert.equal(settingsWriteRequests, writesBeforeInvalidDuration,
    'an invalid interval should be rejected before posting settings');
  assert.equal(await intervalValue.inputValue(), '0',
    'the invalid draft should remain visible so the user can correct it');
  assert.equal(settings.intervalMilliseconds, savedIntervalBeforeInvalid,
    'invalid duration input must not mutate the persisted settings');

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
  const writesBeforeInvalidRange = settingsWriteRequests;
  expectingSettingsValidationFailure = true;
  await page.locator('#saveSchedule').click();
  await page.waitForFunction(() =>
    document.querySelector('#toast')?.textContent.includes('maximum greater than or equal to minimum')
  );
  expectingSettingsValidationFailure = false;
  assert.equal(expectedSettingsValidationResponses, 1,
    'reversed interval bounds should produce exactly one expected validation response');
  assert.ok(expectedSettingsValidationConsoleErrors <= 1,
    'the expected validation response should not mask unrelated console errors');
  assert.equal(settingsWriteRequests, writesBeforeInvalidRange + 1,
    'reversed random interval bounds should reach server-side settings validation');
  assert.equal(settings.intervalMinMilliseconds, savedMin,
    'rejected random minimum must not change persisted settings');
  assert.equal(settings.intervalMaxMilliseconds, savedMax,
    'rejected random maximum must not change persisted settings');
  assert.equal(await minValue.inputValue(), '2');
  assert.equal(await maxValue.inputValue(), '1',
    'reversed bounds should remain visible so the user can correct them');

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

  assert.equal(diagnostics.length, 0, 'dashboard browser test produced errors: ' + diagnostics.join(' | '));

  console.log('PASS: playback success/failure, duplicate clicks, 292-year schedule, far-future date and 320px long-text layout.');
  await context.close();
}

try {
  await main();
} finally {
  if (playbackCompletionTimer !== null) clearTimeout(playbackCompletionTimer);
  if (browser) await browser.close();
  if (server.listening) {
    await new Promise((resolve, reject) => server.close(error => error ? reject(error) : resolve()));
  }
}
