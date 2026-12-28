(() => {
  'use strict';
  const $ = (id) => document.getElementById(id);
  let toastEl = $('toast');
  let state = null;
  let playRequestPending = false;
  let playbackStatusTimer = null;
  let playbackStatusFailures = 0;
  let pendingUpdate = false;
  let updateInstallController = null;
  let updateCancelRequested = false;
  let dashboardAddress = 'discovering…';
  let dashboardURL = '';
  let toastTimer = null;
  let pairingRequestID = '';
  let deviceRefreshTimer = null;
  let savedRemoteControlEnabled = false;
  let hostDeviceRefreshSequence = 0;
  let startupEnabled = null;
  let startupRequestPending = false;
  let startupReadPending = false;
  // Session role and host-only controls stay untrusted until the server
  // classifies this request using the accepted socket's peer/local addresses.
  let isHostBrowser = false;
  let sessionModeVerified = false;
  function setSessionStatusUnavailable() {
    isHostBrowser = false;
    sessionModeVerified = false;
    $('sessionRole').textContent = 'Session status unavailable';
    $('sessionRole').classList.remove('remote');
    $('devicesNav').hidden = true;
    $('startupNav').hidden = true;
    $('logoutButton').hidden = true;
    $('exportDiagnostics').hidden = true;
    $('clearActivity').hidden = true;
    $('overviewRemoteControl').textContent = 'Unavailable';
    $('overviewRemoteControlDetail').textContent = 'The current session could not be confirmed';
    $('overviewTrustedDevices').textContent = 'Unavailable';
    $('overviewTrustedDevicesDetail').textContent = 'Session status unavailable';
  }
  function applySessionMode(hostSession) {
    if (typeof hostSession !== 'boolean') {
      setSessionStatusUnavailable();
      return;
    }
    isHostBrowser = hostSession;
    sessionModeVerified = true;
    $('sessionRole').textContent = isHostBrowser ? 'Local host session' : 'Authenticated remote controller';
    $('sessionRole').classList.toggle('remote', !isHostBrowser);
    $('devicesNav').hidden = !isHostBrowser;
    $('startupNav').hidden = !isHostBrowser;
    $('logoutButton').hidden = isHostBrowser;
    $('exportDiagnostics').hidden = !isHostBrowser;
    $('clearActivity').hidden = !isHostBrowser;
  }
  const views = ['overview','triggers','schedule','sounds','effects','startup','updates','activity','devices'];
  const pageNames = {overview:'Overview',triggers:'Triggers',schedule:'Schedule',sounds:'Sound library',effects:'Screen & audio',startup:'Startup',updates:'Updates',activity:'Activity',devices:'Trusted devices'};
  $('sessionRole').textContent = 'Checking session…';
  $('sessionRole').classList.remove('remote');
  $('devicesNav').hidden = true;
  $('startupNav').hidden = true;
  $('logoutButton').hidden = true;
  $('exportDiagnostics').hidden = true;
  $('clearActivity').hidden = true;

  function toast(message, error=false) {
    // The dashboard can be initialised while its live-region node is not yet
    // available (for example, during an embedded/reloaded document). Resolve
    // it lazily and create a safe status node rather than letting a notice
    // crash the caller's command flow.
    if (!toastEl || !toastEl.isConnected) {
      toastEl = $('toast');
      if (!toastEl) {
        toastEl = document.createElement('div');
        toastEl.id = 'toast';
        toastEl.className = 'toast';
        toastEl.setAttribute('role', 'status');
        toastEl.setAttribute('aria-live', 'polite');
        (document.body || document.documentElement).appendChild(toastEl);
      }
    }
    toastEl.textContent = message;
    toastEl.classList.toggle('error', error);
    toastEl.classList.add('show');
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => toastEl.classList.remove('show'), 3200);
  }
  async function api(path, options={}) {
    const response = await fetch(path, {cache:'no-store', ...options});
    let data;
    try { data = await response.json(); } catch { throw new Error(`Unexpected response (${response.status})`); }
    if (!response.ok) {
      if (!isHostBrowser && (response.status === 401 || response.status === 403) &&
          !path.startsWith('/api/pair/')) {
        showPairingGate(data.error || 'This controller is no longer authorised. Pair it again with the host.');
      }
      const error = new Error(data.error || `Request failed (${response.status})`);
      error.status = response.status;
      throw error;
    }
    return data;
  }
  const unsavedSettingsSections = new Set();
  function hasUnsavedSettings(section) {
    return unsavedSettingsSections.has(section);
  }

  function confirmDiscardCurrentSettings() {
    const currentView = document.querySelector('.view.active')?.id.replace(/^view-/, '');
    if (!currentView || !hasUnsavedSettings(currentView)) return true;
    if (!window.confirm('You have unsaved changes in this section. Continue and discard them?')) return false;
    unsavedSettingsSections.delete(currentView);
    render();
    return true;
  }

  function switchView(name) {
    if (!views.includes(name)) return;
    const currentView = document.querySelector('.view.active')?.id.replace(/^view-/, '');
    if (currentView && currentView !== name && !confirmDiscardCurrentSettings()) return false;
    document.querySelectorAll('.view').forEach(el => el.classList.toggle('active', el.id === `view-${name}`));
    document.querySelectorAll('.nav-item').forEach(el => {
      const active = el.dataset.view === name;
      el.classList.toggle('active', active);
      if (active) el.setAttribute('aria-current', 'page');
      else el.removeAttribute('aria-current');
    });
    $('pageTitle').textContent = pageNames[name];
    if (name === 'activity') renderEvents('allEvents', state?.events || []);
    if (name === 'startup' && isHostBrowser) refreshStartup();
    if (deviceRefreshTimer !== null) {
      clearTimeout(deviceRefreshTimer);
      deviceRefreshTimer = null;
    }
    if (name === 'devices' && isHostBrowser) {
      refreshHostDevices();
      scheduleHostDeviceRefresh();
    }
  }
  const durationUnitMilliseconds = {
    ms: 1,
    seconds: 1000,
    minutes: 60_000,
    hours: 3_600_000,
    days: 86_400_000,
    weeks: 604_800_000,
    years: 31_536_000_000
  };
  const maxDurationMilliseconds = 9_223_372_036_854;

  function readDuration(valueId, unitId) {
    const value = Number($(valueId).value);
    const unit = $(unitId).value;
    const factor = durationUnitMilliseconds[unit];
    if (!Number.isFinite(value) || value < 1 || !factor) {
      throw new Error('Enter a valid interval of at least 1 millisecond.');
    }
    const milliseconds = Math.round(value * factor);
    if (!Number.isSafeInteger(milliseconds) || milliseconds < 1 || milliseconds > maxDurationMilliseconds) {
      throw new Error('That interval is outside the duration supported by the system timer.');
    }
    return milliseconds;
  }

  function setDurationInputs(milliseconds, valueId, unitId) {
    const units = Object.entries(durationUnitMilliseconds).sort((a, b) => b[1] - a[1]);
    const selected = units.find(([, factor]) => milliseconds >= factor && milliseconds % factor === 0) || ['ms', 1];
    $(valueId).value = milliseconds / selected[1];
    $(unitId).value = selected[0];
  }

  function formatDuration(milliseconds) {
    const units = [
      ['year', 31_536_000_000],
      ['week', 604_800_000],
      ['day', 86_400_000],
      ['hour', 3_600_000],
      ['minute', 60_000],
      ['second', 1000]
    ];
    for (const [label, factor] of units) {
      if (milliseconds >= factor && milliseconds % factor === 0) {
        const amount = milliseconds / factor;
        return `${amount.toLocaleString()} ${label}${amount === 1 ? '' : 's'}`;
      }
    }
    return `${milliseconds.toLocaleString()} ms`;
  }

  function fmtTime(value) {
    if (!value) return '—';
    const date = new Date(value);
    return Number.isNaN(date.getTime()) ? '—' : date.toLocaleTimeString([], {hour:'2-digit',minute:'2-digit'});
  }
  function esc(value) {
    return String(value).replace(/[&<>"']/g, ch => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[ch]));
  }
  function renderEvents(target, events) {
    const el = $(target);
    if (!events?.length) {
      el.innerHTML = '<div class="empty-state">Nothing has happened yet. Suspiciously peaceful.</div>';
      return;
    }
    const sourceNames = {
      dashboard: 'Dashboard',
      tray: 'System tray',
      schedule: 'Schedule',
      keyboard: 'Keyboard',
      mouse: 'Mouse',
      remote: 'Remote controller',
      manual: 'Manual'
    };
    const resultNames = {
      accepted: 'Accepted',
      started: 'Started',
      completed: 'Completed',
      blocked: 'Blocked',
      skipped: 'Skipped',
      failed: 'Failed'
    };
    el.innerHTML = events.slice().reverse().map(event => {
      const message = event.message || 'Activity event';
      const hasDetails = Boolean(event.source || event.trigger || event.sound ||
        event.reason || event.controllerName || event.result);
      const metadata = [];
      if (event.source) {
        const source = Object.prototype.hasOwnProperty.call(sourceNames, event.source)
          ? sourceNames[event.source] : event.source;
        metadata.push('<span class="event-meta event-source">' + esc(source) + '</span>');
      }
      if (event.trigger) {
        metadata.push('<span class="event-meta">' + esc(event.trigger) + '</span>');
      }
      if (event.sound) {
        metadata.push('<span class="event-meta">Sound · ' + esc(event.sound) + '</span>');
      }
      if (event.controllerName) {
        metadata.push('<span class="event-meta">Device · ' + esc(event.controllerName) + '</span>');
      }
      if (event.reason) {
        metadata.push('<span class="event-reason">' + esc(event.reason) + '</span>');
      }
      const result = Object.prototype.hasOwnProperty.call(resultNames, event.result)
        ? resultNames[event.result] : '';
      const resultClass = result ? ' event-result-' + event.result : '';
      return `<div class="event-row${hasDetails ? ' event-row-detailed' : ''}">
        <time class="event-time">${fmtTime(event.at)}</time>
        <div class="event-content">
          <div class="event-heading">
            <span class="event-kind">${esc(event.kind || 'event')}</span>
            <span class="event-message">${esc(message)}</span>
          </div>
          ${metadata.length ? '<div class="event-details">' + metadata.join('') + '</div>' : ''}
        </div>
        ${result ? '<span class="event-result' + resultClass + '">' + result + '</span>' : ''}
      </div>`;
    }).join('');
  }
  function formatAudioDuration(milliseconds) {
    if (!Number.isFinite(milliseconds) || milliseconds <= 0) return '';
    if (milliseconds < 1000) return '<1s';
    const totalSeconds = Math.floor(milliseconds / 1000);
    const hours = Math.floor(totalSeconds / 3600);
    const minutes = Math.floor((totalSeconds % 3600) / 60);
    const seconds = totalSeconds % 60;
    const twoDigits = value => String(value).padStart(2, '0');
    return hours > 0
      ? hours + ':' + twoDigits(minutes) + ':' + twoDigits(seconds)
      : twoDigits(minutes) + ':' + twoDigits(seconds);
  }
  function renderSounds(sounds) {
    $('soundCount').textContent = `${sounds.length} sound${sounds.length===1?'':'s'}`;
    const list = $('soundList');
    if (!sounds.length) { list.innerHTML = '<div class="empty-state">No WAV sounds found. Upload one to get started.</div>'; return; }
    list.innerHTML = sounds.map(sound => {
      const selected = sound.name === state.settings.currentSound;
      const duration = formatAudioDuration(Number(sound.durationMs));
      const metadata = 'WAV · ' + (sound.size / 1024).toFixed(1) + ' KB' +
        (duration ? ' · ' + duration : '') + (selected ? ' · Currently selected' : '');
      return `<div class="sound-row"><span class="sound-symbol">♫</span><div class="sound-meta"><b>${esc(sound.name)}</b><small>${esc(metadata)}</small></div><div class="sound-actions"><button class="mini-button" data-preview-sound="${esc(sound.name)}" title="Preview this sound once" aria-label="Preview ${esc(sound.name)}">Preview</button><button class="mini-button ${selected?'selected':''}" data-select-sound="${esc(sound.name)}">${selected?'Selected':(sound.name.toLowerCase()==='default.wav'?'Restore default':'Use')}</button>${sound.name.toLowerCase()!=='default.wav'?`<button class="mini-button" data-delete-sound="${esc(sound.name)}" title="Delete sound" aria-label="Delete ${esc(sound.name)}">×</button>`:''}</div></div>`;
    }).join('');
  }
  function updateTriggerControlAvailability() {
    $('keyboardKey').disabled = !$('keyboardEnabled').checked;
    $('mouseButton').disabled = !$('mouseEnabled').checked;
    $('startupTriggerOnManualLaunch').disabled = !$('startupTriggerEnabled').checked;
    $('idleAfterSeconds').disabled = !$('idleTriggerEnabled').checked && !$('activityResumedTriggerEnabled').checked;
    const applicationTriggersEnabled = $('applicationStartTriggerEnabled').checked || $('applicationExitTriggerEnabled').checked;
    $('applicationTriggerApps').disabled = !applicationTriggersEnabled;
    $('applicationTriggerExcludedApps').disabled = !applicationTriggersEnabled;

    // Keep saved overrides visible, but prevent editing sound/cooldown values
    // for triggers that are currently disabled. Disabled controls remain in
    // the form so their saved values are still included in the next settings
    // save and are restored automatically when the trigger is re-enabled.
    const overrideEnabled = {
      keyboard: $('keyboardEnabled').checked,
      mouse: $('mouseEnabled').checked,
      windowsStartup: $('startupTriggerEnabled').checked,
      manualLaunch: $('startupTriggerEnabled').checked && $('startupTriggerOnManualLaunch').checked,
      userSignIn: $('userSignInTriggerEnabled').checked,
      sessionLock: $('sessionLockTriggerEnabled').checked,
      sessionUnlock: $('sessionUnlockTriggerEnabled').checked,
      sessionEnding: $('sessionEndingTriggerEnabled').checked,
      idle: $('idleTriggerEnabled').checked,
      activityResumed: $('activityResumedTriggerEnabled').checked,
      applicationStart: $('applicationStartTriggerEnabled').checked,
      applicationExit: $('applicationExitTriggerEnabled').checked
    };
    document.querySelectorAll('[data-trigger-override]').forEach(row => {
      const enabled = overrideEnabled[row.dataset.triggerOverride] === true;
      row.setAttribute('aria-disabled', String(!enabled));
      row.querySelectorAll('select,input').forEach(control => { control.disabled = !enabled; });
    });
  }

  function renderTriggerOverrides(settings) {
    const definitions = [
      ['keyboard','Keyboard'],['mouse','Mouse'],
      ['windowsStartup','Windows startup'],['manualLaunch','Manual application launch'],
      ['userSignIn','Windows user sign-in'],['sessionLock','Windows session lock'],
      ['sessionUnlock','Windows session unlock'],['sessionEnding','Windows session ending'],
      ['idle','Computer idle'],['activityResumed','Activity resumed'],
      ['applicationStart','Selected application started'],['applicationExit','Selected application exited']
    ];
    const sounds = Array.isArray(state?.sounds) ? state.sounds : [];
    const currentSound = settings.currentSound || 'default.wav';
    $('triggerOverrides').innerHTML = definitions.map(([id,label]) => {
      const trigger = settings.eventTriggers?.[id] || {};
      const selectedSound = trigger.sound || '';
      const hasStoredSound = !selectedSound || sounds.some(sound => sound.name === selectedSound);
      const missingOption = selectedSound && !hasStoredSound
        ? `<option value="${esc(selectedSound)}" selected>${esc(selectedSound)} (not in library)</option>`
        : '';
      const soundOptions = `<option value="" ${selectedSound ? '' : 'selected'}>Inherit global (${esc(currentSound)})</option>` +
        missingOption + sounds.map(sound => `<option value="${esc(sound.name)}" ${selectedSound === sound.name ? 'selected' : ''}>${esc(sound.name)}</option>`).join('');
      return `<div class="trigger-override-row" data-trigger-override="${id}">
        <strong>${label}</strong>
        <label>Sound<select class="select-input" data-trigger-sound aria-label="${label} sound">${soundOptions}</select></label>
        <label>Cooldown (seconds)<input class="text-input" data-trigger-cooldown type="number" min="0" max="3600" step="1" value="${Number(trigger.cooldownSeconds || 0)}" aria-label="${label} cooldown in seconds"></label>
      </div>`;
    }).join('');
  }

  function applySettings(s) {
    $('keyboardEnabled').checked=s.keyboardEnabled; $('keyboardKey').value=s.keyboardKey;
    $('mouseEnabled').checked=s.mouseEnabled; $('mouseButton').value=s.mouseButton; $('triggerScope').value=s.triggerScope || 'global';
    const eventTriggers=s.eventTriggers||{}; $('startupTriggerEnabled').checked=!!eventTriggers.windowsStartup?.enabled; $('startupTriggerOnManualLaunch').checked=!!eventTriggers.manualLaunch?.enabled; $('userSignInTriggerEnabled').checked=!!eventTriggers.userSignIn?.enabled; $('sessionLockTriggerEnabled').checked=!!eventTriggers.sessionLock?.enabled; $('sessionUnlockTriggerEnabled').checked=!!eventTriggers.sessionUnlock?.enabled; $('sessionEndingTriggerEnabled').checked=!!eventTriggers.sessionEnding?.enabled; $('idleTriggerEnabled').checked=!!eventTriggers.idle?.enabled; $('activityResumedTriggerEnabled').checked=!!eventTriggers.activityResumed?.enabled; $('applicationStartTriggerEnabled').checked=!!eventTriggers.applicationStart?.enabled; $('applicationExitTriggerEnabled').checked=!!eventTriggers.applicationExit?.enabled; $('idleAfterSeconds').value=eventTriggers.idle?.thresholdSeconds||300; $('applicationTriggerApps').value=(s.applicationTriggerApps||[]).join('\n'); $('applicationTriggerExcludedApps').value=(s.applicationTriggerExcludedApps||[]).join('\n');
    $('allowedApps').value=(s.allowedApps||[]).join('\n'); $('excludedApps').value=(s.excludedApps||[]).join('\n');
    renderTriggerOverrides(s);
    updateTriggerControlAvailability();
    $('hourlyEnabled').checked=s.hourlyEnabled;
    setDurationInputs(s.intervalMilliseconds, 'intervalValue', 'intervalUnit');
    $('randomInterval').checked=s.randomInterval;
    setDurationInputs(s.intervalMinMilliseconds, 'intervalMinValue', 'intervalMinUnit');
    setDurationInputs(s.intervalMaxMilliseconds, 'intervalMaxValue', 'intervalMaxUnit');
    $('maxPerHour').value=s.maxPerHour; $('cooldownSeconds').value=s.cooldownSeconds;
    $('quietHoursEnabled').checked=s.quietHoursEnabled; $('quietStart').value=s.quietStart; $('quietEnd').value=s.quietEnd;
    $('tintEnabled').checked=s.tintEnabled; $('tintColour').value=s.tintColour; $('tintOpacity').value=s.tintOpacity;
    $('opacityValue').textContent=`${s.tintOpacity}%`; $('tintFadeIn').value=s.tintFadeInMs; $('tintFadeOut').value=s.tintFadeOutMs; $('tintMonitor').value=s.tintMonitor;
    $('volumeProtection').checked=s.volumeProtection; $('updateMode').value=s.updateMode; $('updateChannel').value=s.updateChannel;
  }
  function clearPlaybackStatusTimer() {
    if (playbackStatusTimer !== null) {
      window.clearTimeout(playbackStatusTimer);
      playbackStatusTimer = null;
    }
  }

  function schedulePlaybackStatusRefresh() {
    if (playbackStatusTimer !== null || playbackStatusFailures >= 3 ||
        (!playRequestPending && !state?.playing)) return;

    playbackStatusTimer = window.setTimeout(async () => {
      playbackStatusTimer = null;
      try {
        state = await api('/api/state');
        playbackStatusFailures = 0;
        render();
      } catch {
        playbackStatusFailures += 1;
        if (playbackStatusFailures >= 3) {
          $('heroStatus').textContent = 'Playback status unavailable — refresh to check.';
        }
      }
      if (playRequestPending || state?.playing) schedulePlaybackStatusRefresh();
    }, 500);
  }

  function updatePlaybackControls() {
    const playing = !!state?.playing;
    const busy = playRequestPending || playing;
    const button = $('playButton');
    button.disabled = busy;
    button.setAttribute('aria-label', playing
      ? 'Sound playback in progress'
      : playRequestPending ? 'Starting sound playback' : 'Play the selected sound');
    $('playButtonLabel').textContent = playing
      ? 'PLAYING…'
      : playRequestPending ? 'STARTING…' : 'PLAY FART';
    $('heroStatus').textContent = playing
      ? 'Sound playing'
      : state?.enabled ? 'Farting enabled' : 'Farting disabled';

    if (busy) {
      schedulePlaybackStatusRefresh();
    } else {
      clearPlaybackStatusTimer();
      playbackStatusFailures = 0;
    }
  }

  function renderOnboardingDefaults() {
    if (!state) return;
    const settings = state.settings || {};
    const triggers = settings.eventTriggers || {};
    const schedule = settings.hourlyEnabled
      ? (settings.randomInterval
        ? `On — random between ${formatDuration(settings.intervalMinMilliseconds)} and ${formatDuration(settings.intervalMaxMilliseconds)}`
        : `On — every ${formatDuration(settings.intervalMilliseconds)}`)
      : 'Off — no automatic timed playback';
    const currentSound = settings.currentSound || state.currentSound || 'default.wav';
    const enabledTriggers = [
      settings.keyboardEnabled === true,
      settings.mouseEnabled === true,
      triggers.windowsStartup?.enabled === true,
      triggers.windowsStartup?.enabled === true && triggers.manualLaunch?.enabled === true,
      triggers.userSignIn?.enabled === true,
      triggers.sessionLock?.enabled === true,
      triggers.sessionUnlock?.enabled === true,
      triggers.sessionEnding?.enabled === true,
      triggers.idle?.enabled === true,
      triggers.activityResumed?.enabled === true,
      triggers.applicationStart?.enabled === true,
      triggers.applicationExit?.enabled === true
    ].filter(Boolean).length;
    const hourlyLimit = Number(settings.maxPerHour || 0) > 0
      ? `up to ${Number(settings.maxPerHour)} per hour`
      : 'no hourly cap';
    const cooldown = Number(settings.cooldownSeconds || 0) > 0
      ? `${Number(settings.cooldownSeconds)}-second global cooldown for manual and event sounds`
      : 'no global manual/event cooldown';
    const quietHours = settings.quietHoursEnabled === true
      ? `On — ${settings.quietStart || '22:00'} to ${settings.quietEnd || '08:00'}`
      : 'Off — no quiet-hours suppression';
    const effects = [
      settings.tintEnabled === true
        ? `screen tint on (${Number(settings.tintOpacity || 0)}% opacity during playback)`
        : 'screen tint off',
      settings.volumeProtection === true ? 'volume protection on' : 'volume protection off'
    ].join('; ');

    $('onboardingDefaultPlayback').textContent = state.enabled ? 'Enabled' : 'Disabled';
    $('onboardingDefaultSchedule').textContent = schedule;
    $('onboardingDefaultSound').textContent = currentSound;
    $('onboardingDefaultStartup').textContent = startupEnabled === null
      ? 'Checking Windows preference…'
      : startupEnabled ? 'On — launches at sign-in' : 'Off — manual launch only';
    $('onboardingDefaultTriggers').textContent = enabledTriggers === 0
      ? 'None enabled — all 12 are off'
      : `${enabledTriggers} of 12 enabled`;
    $('onboardingDefaultLimits').textContent = `${hourlyLimit}; ${cooldown}`;
    $('onboardingDefaultQuietHours').textContent = quietHours;
    $('onboardingDefaultEffects').textContent = effects;
  }

  async function completeOnboarding() {
    const buttons = [$('skipOnboarding'), $('finishOnboarding')];
    buttons.forEach(button => { button.disabled = true; });
    const nextSettings = {...state.settings, onboardingCompleted:true};
    try {
      const result = await api('/api/settings', {
        method:'POST',
        headers:{'Content-Type':'application/json'},
        body:JSON.stringify({settings:nextSettings})
      });
      state.settings = result.settings;
      render();
      toast('Welcome guide completed. You can keep using FartClock from the tray.');
    } catch (error) {
      buttons.forEach(button => { button.disabled = false; });
      toast('Could not save the welcome guide state: ' + error.message, true);
    }
  }

  function render() {
    if (!state) return;
    $('onboardingCard').hidden = state.settings.onboardingCompleted === true;
    renderOnboardingDefaults();
    updatePlaybackControls();
    $('versionText').textContent=`v${state.version}`; $('installedVersion').textContent=`v${state.version}`;
    $('statusPill').classList.toggle('off',!state.enabled);
    $('statusPill').innerHTML=`<i aria-hidden="true"></i>${state.enabled?'Farting enabled':'Farting disabled'}`;
    $('toggleButton').textContent=state.enabled?'Disable farting':'Enable farting';
    $('statTotal').textContent=state.totalFarts.toLocaleString(); $('statHour').textContent=state.fartsThisHour;
    $('statSound').textContent=state.currentSound; $('statAddress').textContent=dashboardAddress;
    $('nextFart').textContent=state.settings.hourlyEnabled&&state.nextFart?`Next scheduled sound ${fmtTime(state.nextFart)}`:'Timed playback is off';
    $('summarySchedule').textContent=state.settings.hourlyEnabled?(state.settings.randomInterval?`${formatDuration(state.settings.intervalMinMilliseconds)}–${formatDuration(state.settings.intervalMaxMilliseconds)}, random`:`Every ${formatDuration(state.settings.intervalMilliseconds)}`):'Off';
    $('summaryKeyboard').textContent=state.settings.keyboardEnabled?`Key ${state.settings.keyboardKey}`:'Off';
    $('summaryMouse').textContent=state.settings.mouseEnabled?`${state.settings.mouseButton} click`:'Off';
    const eventTriggers=state.settings.eventTriggers||{};
    $('summaryStartupTrigger').textContent=eventTriggers.windowsStartup?.enabled
      ? (eventTriggers.manualLaunch?.enabled ? 'Windows + manual launch' : 'Windows sign-in only')
      : 'Off';
    $('summaryUserSignIn').textContent=eventTriggers.userSignIn?.enabled ? 'Enabled' : 'Off';
    $('summarySessionLock').textContent=eventTriggers.sessionLock?.enabled ? 'Enabled' : 'Off';
    $('summarySessionUnlock').textContent=eventTriggers.sessionUnlock?.enabled ? 'Enabled' : 'Off';
    $('summarySessionEnding').textContent=eventTriggers.sessionEnding?.enabled ? 'Enabled' : 'Off';
    $('summaryIdleTrigger').textContent=eventTriggers.idle?.enabled ? String(eventTriggers.idle.thresholdSeconds || 300) + ' seconds' : 'Off';
    $('summaryActivityResumed').textContent=eventTriggers.activityResumed?.enabled ? 'Enabled' : 'Off';
    $('summaryApplicationTriggers').textContent=eventTriggers.applicationStart?.enabled || eventTriggers.applicationExit?.enabled ? (eventTriggers.applicationStart?.enabled && eventTriggers.applicationExit?.enabled ? 'Start + exit' : eventTriggers.applicationStart?.enabled ? 'Start' : 'Exit') : 'Off';
    $('summaryQuiet').textContent=state.settings.quietHoursEnabled?`${state.settings.quietStart}–${state.settings.quietEnd}`:'Off';
    applySettings(state.settings); renderSounds(state.sounds); renderEvents('recentEvents',state.events);
    if ($('view-activity').classList.contains('active')) renderEvents('allEvents',state.events);
  }
  function renderUpdateStatus(status) {
    if (!status) return;
    const cancelButton = $('cancelUpdateInstall');
    if (status.checking) {
      cancelButton.hidden = true;
      $('updateStatus').textContent='Checking the release feed…';
      $('checkUpdates').disabled=true;
      $('installUpdate').disabled=true;
      return;
    }
    if (status.installing) {
      const launched = status.launched === true;
      cancelButton.hidden = launched || !updateInstallController;
      cancelButton.disabled = updateCancelRequested;
      cancelButton.textContent = updateCancelRequested ? 'Cancelling…' : 'Cancel download';
      $('checkUpdates').disabled=true;
      $('installUpdate').disabled=true;
      $('updateStatus').textContent = launched
        ? 'The verified installer has launched. FartClock is closing for the upgrade.'
        : updateCancelRequested
          ? 'Cancellation requested. Waiting for the host to confirm the result…'
          : 'Downloading and verifying the update installer…';
      return;
    }
    cancelButton.hidden = true;
    cancelButton.disabled = false;
    cancelButton.textContent = 'Cancel download';
    if (status.error) {
      pendingUpdate=false;
      $('checkUpdates').disabled=false;
      $('installUpdate').disabled=true;
      $('updateStatus').textContent=status.error;
      return;
    }
    if (!status.checked) {
      pendingUpdate = false;
      $('checkUpdates').disabled = false;
      $('installUpdate').disabled = true;
      $('updateStatus').textContent = 'Check for updates to see whether a newer version is available.';
      return;
    }
    $('checkUpdates').disabled=false;
    const result=status.result || {};
    pendingUpdate=!!result.available;
    $('installUpdate').disabled=!pendingUpdate;
    const channelName = result.channel === 'preview' ? 'Preview' : 'Stable';
    if (!result.feedPublished) {
      $('updateStatus').textContent = result.channel === 'preview'
        ? `No Preview releases have been published yet. Installed version: ${result.current||state?.version||''}.`
        : `No Stable releases have been published yet. This alpha build needs the Preview channel to receive alpha updates. Installed version: ${result.current||state?.version||''}.`;
    } else {
      $('updateStatus').textContent = result.available
        ? `Version ${result.latest} is available on the ${channelName} channel. ${result.notes||''}`
        : `You're up to date (${result.current||state?.version||''}) on the ${channelName} channel.`;
    }
  }
  function showPairingGate(message='Pair this browser with the FartClock host to continue.') {
    $('appShell').hidden = true;
    $('pairingGate').hidden = false;
    $('pairStatus').textContent = message;
    $('pairButton').disabled = false;
  }
  async function requestPairing() {
    const button = $('pairButton');
    button.disabled = true;
    $('pairStatus').textContent = 'Sending a pairing request to the host…';
    try {
      const request = await api('/api/pair/request', {method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({name:$('deviceName').value.trim() || 'Remote device'})});
      pairingRequestID = request.requestId;
      const expiresInMs = Number(request.expiresInMs);
      if (!Number.isFinite(expiresInMs) || expiresInMs <= 0 || expiresInMs > 120000) {
        throw new Error('The host returned an invalid pairing expiry duration.');
      }
      const expiresAt = Date.now() + expiresInMs;
      $('pairStatus').textContent = 'Request sent. Keep this page open while the person at the host approves it.';
      while (Date.now() < expiresAt) {
        const remaining = expiresAt - Date.now();
        await new Promise(resolve => window.setTimeout(resolve, Math.min(1500, Math.max(100, remaining))));
        const completion = await api('/api/pair/complete', {method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({requestId:pairingRequestID})});
        if (completion.ok) {
          pairingRequestID = '';
          $('pairingGate').hidden = true;
          $('appShell').hidden = false;
          $('logoutButton').hidden = false;
          toast('This browser is now paired with the host.');
          await refresh();
          return;
        }
        if (completion.status !== 'pending') throw new Error('The host did not approve this pairing request.');
      }
      throw new Error('This pairing request expired. Submit a new request and ask the host to keep Devices open.');
    } catch (error) {
      pairingRequestID = '';
      $('pairStatus').textContent = error.message;
      button.disabled = false;
    }
  }
  function formatLastSeen(value) {
    if (!value) return 'Not seen since pairing';
    const date = new Date(value);
    if (Number.isNaN(date.getTime())) return 'Last seen time unavailable';

    const elapsedSeconds = Math.max(0, Math.floor((Date.now() - date.getTime()) / 1000));
    if (elapsedSeconds < 60) return elapsedSeconds < 5 ? 'Seen just now' : `Seen ${elapsedSeconds} seconds ago`;
    if (elapsedSeconds < 3600) return `Seen ${Math.floor(elapsedSeconds / 60)} minutes ago`;
    if (elapsedSeconds < 86400) return `Seen ${Math.floor(elapsedSeconds / 3600)} hours ago`;
    return `Last seen ${date.toLocaleString()}`;
  }
  function scheduleHostDeviceRefresh() {
    if (!isHostBrowser || !$('view-devices').classList.contains('active')) return;
    deviceRefreshTimer = window.setTimeout(async () => {
      await refreshHostDevices(true);
      deviceRefreshTimer = null;
      scheduleHostDeviceRefresh();
    }, 5000);
  }
  async function refreshHostDevices(silent=false) {
    if (!isHostBrowser) return;
    const refreshSequence = ++hostDeviceRefreshSequence;
    try {
      const data = await api('/api/host/devices');
      if (refreshSequence !== hostDeviceRefreshSequence) return;
      const remoteControlAvailable = data.remoteControlAvailable === true;
      $('remoteControlEnabled').disabled = !remoteControlAvailable;
      $('saveRemoteControl').disabled = !remoteControlAvailable;
      $('remoteControlUnavailable').hidden = remoteControlAvailable;
      const tlsFingerprint = typeof data.tlsFingerprint === 'string' ? data.tlsFingerprint : '';
      $('tlsIdentityFingerprint').hidden = !tlsFingerprint;
      $('tlsIdentityFingerprint').textContent = tlsFingerprint
        ? 'Host certificate SHA-256: ' + tlsFingerprint.match(/.{1,4}/g).join(' ')
        : '';
      const confirmedRemoteControl = !!data.remoteControlEnabled;
      const hasUnsavedRemoteControlChange = $('remoteControlEnabled').checked !== savedRemoteControlEnabled;
      savedRemoteControlEnabled = confirmedRemoteControl;
      if (!hasUnsavedRemoteControlChange) {
        $('remoteControlEnabled').checked = confirmedRemoteControl;
      }
      const storageWarning = data.storageError || data.storageWarning;
      $('trustStoreWarning').hidden = !storageWarning;
      $('resetTrustStore').hidden = !data.storageError;
      if (storageWarning) $('trustStoreWarning').textContent = storageWarning;
      const pending = data.pending || [];
      $('pendingPairings').innerHTML = pending.length ? pending.map(item => {
        const status = item.status === 'approved'
          ? `<div class="device-actions"><span class="device-approved">Approved · waiting for device</span><button class="mini-button" data-deny-pair="${esc(item.id)}">Cancel</button></div>`
          : `<div class="device-actions"><button class="mini-button" data-approve-pair="${esc(item.id)}">Approve</button><button class="mini-button" data-deny-pair="${esc(item.id)}">Deny</button></div>`;
        const verification = item.verificationCode
          ? `<div class="verification-code"><small>COMPARE THIS CODE WITH THE VILLAIN APP BEFORE APPROVING</small><strong>${esc(item.verificationCode)}</strong></div>`
          : '<small class="security-note">This request did not provide a TLS verification code and cannot be safely approved.</small>';
        return `<div class="device-row"><div class="device-copy"><b>${esc(item.name)}</b><small>${esc(item.remoteIP)} · Expires ${new Date(item.expiresAt).toLocaleTimeString()}</small>${verification}</div>${status}</div>`;
      }).join('') : '<div class="empty-state">No pending requests.</div>';
      const controllers = Array.isArray(data.controllers) ? data.controllers : [];
      $('revokeAllDevices').disabled = controllers.length === 0;
      $('revokeAllDevices').textContent = 'Revoke all';
      $('revokeAllDevices').title = controllers.length === 0
        ? 'There are no paired devices to revoke.'
        : 'Revoke access for every paired device.';
      $('overviewRemoteControl').textContent = data.remoteControlEnabled === true ? 'Enabled' : 'Disabled';
      $('overviewRemoteControlDetail').textContent = remoteControlAvailable
        ? 'Secure controller service available'
        : 'Secure controller service unavailable';
      $('overviewTrustedDevices').textContent = String(controllers.length);
      $('overviewTrustedDevicesDetail').textContent = controllers.length === 1
        ? '1 approved controller'
        : 'Approved controllers';
      $('controllerList').innerHTML = controllers.length ? controllers.map(item => {
        const connected = item.connected === true;
        const liveStatus = `<span class="device-connection ${connected ? 'connected' : 'offline'}">${connected ? 'Connected' : 'Offline'}</span>`;
        return `<div class="device-row"><div class="device-copy"><b>${esc(item.name)}</b><small>${liveStatus} · ${formatLastSeen(item.lastSeenAt)} · Expires ${new Date(item.expiresAt).toLocaleDateString()}</small><small class="device-id">Device ID: ${esc(item.id)}</small></div><div class="device-actions"><button class="mini-button" aria-label="Rename ${esc(item.name)}" data-rename-controller="${esc(item.id)}" data-controller-name="${esc(item.name)}">Rename</button><button class="mini-button" aria-label="Revoke ${esc(item.name)}" data-revoke-controller="${esc(item.id)}">Revoke</button></div></div>`;
      }).join('') : '<div class="empty-state">No paired devices.</div>';
    } catch (error) {
      $('overviewRemoteControl').textContent = 'Unavailable';
      $('overviewRemoteControlDetail').textContent = 'Could not read host settings';
      $('overviewTrustedDevices').textContent = 'Unavailable';
      $('overviewTrustedDevicesDetail').textContent = 'Could not read trusted devices';
      if (!silent) toast(error.message, true);
    }
  }
  async function refreshStartup() {
    if (!isHostBrowser || startupRequestPending || startupReadPending) return;
    const control = $('startupEnabled');
    const status = $('startupStatus');
    const retry = $('retryStartupRead');
    startupReadPending = true;
    control.disabled = true;
    if (retry) retry.disabled = true;
    try {
      const result = await api('/api/host/startup');
      startupEnabled = result.enabled === true;
      control.checked = startupEnabled;
      control.disabled = false;
      status.textContent = startupEnabled
        ? 'Enabled — FartClock will launch in the system tray when you sign in.'
        : 'Disabled — FartClock will only start when you launch it yourself.';
      renderOnboardingDefaults();
      control.disabled = false;
      if (retry) { retry.hidden = true; retry.disabled = false; }
    } catch (error) {
      startupEnabled = null;
      control.disabled = true;
      status.textContent = `Startup preference could not be read: ${error.message}`;
      renderOnboardingDefaults();
      if (retry) { retry.hidden = false; retry.disabled = false; }
    } finally {
      startupReadPending = false;
    }
  }

  async function changeStartup() {
    if (!isHostBrowser || startupRequestPending || startupReadPending || startupEnabled === null) return;
    const control = $('startupEnabled');
    const requested = control.checked;
    startupRequestPending = true;
    control.disabled = true;
    try {
      const result = await api('/api/host/startup', {
        method: 'POST',
        headers: {'Content-Type': 'application/json'},
        body: JSON.stringify({enabled: requested})
      });
      startupEnabled = result.enabled === true;
      control.checked = startupEnabled;
      $('startupStatus').textContent = startupEnabled
        ? 'Enabled — FartClock will launch in the system tray when you sign in.'
        : 'Disabled — FartClock will only start when you launch it yourself.';
      renderOnboardingDefaults();
      toast(startupEnabled ? 'FartClock will start when you sign in.' : 'Automatic startup disabled.');
    } catch (error) {
      control.checked = startupEnabled;
      $('startupStatus').textContent = `Could not change startup preference: ${error.message}`;
      renderOnboardingDefaults();
      toast(error.message, true);
    } finally {
      startupRequestPending = false;
      control.disabled = startupEnabled === null;
    }
  }

  async function refresh() {
    playbackStatusFailures = 0;
    try {
      state=await api('/api/state');
      try {
        const connection = await api('/api/connect');
        dashboardAddress = connection.url ? connection.url.replace(/^https?:\/\//, '') : (connection.hostname || 'LAN address unavailable');
        dashboardURL = connection.url || '';
        const displayName = connection.deviceName || connection.hostname || 'Host name unavailable';
        $('overviewHostName').textContent = displayName;
        applySessionMode(connection.hostSession);
        if ($('hostIdentity')) $('hostIdentity').textContent = connection.hostname || dashboardAddress;
      } catch {
        dashboardAddress = 'LAN address unavailable';
        dashboardURL = '';
        $('overviewHostName').textContent = 'Host name unavailable';
        if ($('hostIdentity')) $('hostIdentity').textContent = 'Installation identity unavailable';
        setSessionStatusUnavailable();
      }
      render();
      $('logoutButton').hidden = !sessionModeVerified || isHostBrowser;
      if (sessionModeVerified && isHostBrowser) {
        await refreshStartup();
        await refreshHostDevices();
      } else if (sessionModeVerified) {
        $('overviewRemoteControl').textContent = 'Enabled';
        $('overviewRemoteControlDetail').textContent = 'This authenticated controller session is authorised';
        $('overviewTrustedDevices').textContent = 'Host only';
        $('overviewTrustedDevicesDetail').textContent = 'View on the host computer';
      } else {
        $('overviewRemoteControl').textContent = 'Unavailable';
        $('overviewRemoteControlDetail').textContent = 'The current session could not be confirmed';
        $('overviewTrustedDevices').textContent = 'Unavailable';
        $('overviewTrustedDevicesDetail').textContent = 'Session status unavailable';
      }
      try {
        const updateStatus = await api('/api/update/status');
        renderUpdateStatus(updateStatus);
        // Startup checks are asynchronous. Recheck a small, fixed number of
        // times only while a check is actually running; no permanent polling.
        if (updateStatus.checking || updateStatus.installing) scheduleUpdateStatusRefresh(0);
      } catch { /* older builds do not expose update status */ }
    }
    catch (error) {
      const shouldShowPairingGate = !sessionModeVerified || !isHostBrowser;
      setSessionStatusUnavailable();
      if (shouldShowPairingGate && (error.status === 401 || error.status === 403)) {
        showPairingGate(error.message);
        return;
      }
      toast(error.message,true);
      $('statusPill').classList.add('off');
      $('statusPill').innerHTML='<i aria-hidden="true"></i> Disconnected';
    }
  }
  function scheduleUpdateStatusRefresh(attempt, maxAttempts = 8) {
    if (attempt >= maxAttempts) return;
    window.setTimeout(async () => {
      try {
        const status = await api('/api/update/status');
        renderUpdateStatus(status);
        if (status.checking || status.installing) scheduleUpdateStatusRefresh(attempt + 1, maxAttempts);
      } catch { /* the dashboard can still be used if update status is unavailable */ }
    }, 2500);
  }
  async function command(action, extra={}) {
    const playCommand = action === 'play';
    if (playCommand) {
      // The backend remains authoritative, but don't send another manual
      // request while the current request or playback is already active.
      if (playRequestPending || state?.playing) return;
      playRequestPending = true;
      updatePlaybackControls();
    }
    try {
      const result = await api('/api/command', {
        method: 'POST',
        headers: {'Content-Type': 'application/json'},
        body: JSON.stringify({action,...extra})
      });
      if (result.state) state = result.state;
      render();
      toast(playCommand ? 'Playback started.' : 'Command sent.');
    } catch (error) {
      if (playCommand) {
        // A different source (for example a scheduled tick) may have started
        // playback between the last state refresh and this request.
        try {
          state = await api('/api/state');
        } catch { /* keep the current state and allow the normal refresh path */ }
      }
      toast(error.message, true);
    } finally {
      if (playCommand) {
        playRequestPending = false;
        render();
      }
    }
  }
  function collectSettings(section) {
    const s={...state.settings};
    if(section==='triggers') { s.keyboardEnabled=$('keyboardEnabled').checked; s.keyboardKey=$('keyboardKey').value.trim()||'F8'; s.mouseEnabled=$('mouseEnabled').checked; s.mouseButton=$('mouseButton').value; s.eventTriggers={...(s.eventTriggers||{}),windowsStartup:{...(s.eventTriggers?.windowsStartup||{}),enabled:$('startupTriggerEnabled').checked},manualLaunch:{...(s.eventTriggers?.manualLaunch||{}),enabled:$('startupTriggerOnManualLaunch').checked},userSignIn:{...(s.eventTriggers?.userSignIn||{}),enabled:$('userSignInTriggerEnabled').checked},sessionLock:{...(s.eventTriggers?.sessionLock||{}),enabled:$('sessionLockTriggerEnabled').checked},sessionUnlock:{...(s.eventTriggers?.sessionUnlock||{}),enabled:$('sessionUnlockTriggerEnabled').checked},sessionEnding:{...(s.eventTriggers?.sessionEnding||{}),enabled:$('sessionEndingTriggerEnabled').checked},idle:{...(s.eventTriggers?.idle||{}),enabled:$('idleTriggerEnabled').checked,thresholdSeconds:Number($('idleAfterSeconds').value)},activityResumed:{...(s.eventTriggers?.activityResumed||{}),enabled:$('activityResumedTriggerEnabled').checked},applicationStart:{...(s.eventTriggers?.applicationStart||{}),enabled:$('applicationStartTriggerEnabled').checked},applicationExit:{...(s.eventTriggers?.applicationExit||{}),enabled:$('applicationExitTriggerEnabled').checked}}; s.applicationTriggerApps=$('applicationTriggerApps').value.split(/\r?\n/).map(x=>x.trim()).filter(Boolean); s.applicationTriggerExcludedApps=$('applicationTriggerExcludedApps').value.split(/\r?\n/).map(x=>x.trim()).filter(Boolean); document.querySelectorAll('[data-trigger-override]').forEach(row => { const id=row.dataset.triggerOverride; const trigger={...(s.eventTriggers[id]||{})}; trigger.sound=row.querySelector('[data-trigger-sound]').value; trigger.cooldownSeconds=Number(row.querySelector('[data-trigger-cooldown]').value); s.eventTriggers[id]=trigger; }); s.triggerScope=$('triggerScope').value; s.allowedApps=$('allowedApps').value.split(/\r?\n/).map(x=>x.trim()).filter(Boolean); s.excludedApps=$('excludedApps').value.split(/\r?\n/).map(x=>x.trim()).filter(Boolean); }
    if(section==='schedule') { s.hourlyEnabled=$('hourlyEnabled').checked; s.intervalMilliseconds=readDuration('intervalValue','intervalUnit'); s.randomInterval=$('randomInterval').checked; s.intervalMinMilliseconds=readDuration('intervalMinValue','intervalMinUnit'); s.intervalMaxMilliseconds=readDuration('intervalMaxValue','intervalMaxUnit'); s.maxPerHour=Number($('maxPerHour').value); s.cooldownSeconds=Number($('cooldownSeconds').value); s.quietHoursEnabled=$('quietHoursEnabled').checked; s.quietStart=$('quietStart').value; s.quietEnd=$('quietEnd').value; }
    if(section==='effects') { s.tintEnabled=$('tintEnabled').checked; s.tintColour=$('tintColour').value; s.tintOpacity=Number($('tintOpacity').value); s.tintFadeInMs=Number($('tintFadeIn').value); s.tintFadeOutMs=Number($('tintFadeOut').value); s.tintMonitor=$('tintMonitor').value; s.volumeProtection=$('volumeProtection').checked; }
    if(section==='updates') { s.updateMode=$('updateMode').value; s.updateChannel=$('updateChannel').value; s.updateChannelExplicit=true; }
    return s;
  }
  function resetUpdateOfferAfterSettingsSave() {
    // Every successful settings write invalidates the server's pending
    // manifest/check status. Do not leave an Install button for that stale offer.
    pendingUpdate = false;
    $('checkUpdates').disabled = false;
    $('installUpdate').disabled = true;
    $('updateStatus').textContent = 'Settings saved. Check for updates again before installing.';
  }
  async function saveSettings(section) {
    try {
      const s = collectSettings(section);
      const result = await api('/api/settings', {
        method: 'POST',
        headers: {'Content-Type': 'application/json'},
        body: JSON.stringify({settings:s})
      });
      state.settings = result.settings;
      unsavedSettingsSections.delete(section);
      resetUpdateOfferAfterSettingsSave();
      render();
      toast('Settings saved on this computer.');
    } catch(error) {
      toast('Settings were not saved. Your edits remain in the form so you can retry, or refresh to discard them. ' + error.message, true);
    }
  }
  window.addEventListener('beforeunload', event => {
    const currentView = document.querySelector('.view.active')?.id.replace(/^view-/, '');
    if (!currentView || !hasUnsavedSettings(currentView)) return;
    event.preventDefault();
    event.returnValue = '';
  });
  document.querySelectorAll('.view input, .view select, .view textarea').forEach(control => {
    const view = control.closest('.view');
    const section = view?.id.replace(/^view-/, '');
    if (!['triggers','schedule','effects','updates'].includes(section)) return;
    const markDirty = () => unsavedSettingsSections.add(section);
    control.addEventListener('input', markDirty);
    control.addEventListener('change', markDirty);
  });
  document.querySelectorAll('.nav-item').forEach(el=>el.addEventListener('click',()=>switchView(el.dataset.view)));
  document.querySelectorAll('[data-view-link]').forEach(el=>el.addEventListener('click',()=>switchView(el.dataset.viewLink)));
  $('refreshBtn').addEventListener('click',()=>{if(confirmDiscardCurrentSettings())refresh();});
  document.querySelectorAll('[data-onboarding-review]').forEach(button => {
    button.addEventListener('click', () => switchView(button.dataset.onboardingReview));
  });
  $('skipOnboarding').addEventListener('click',completeOnboarding);
  $('finishOnboarding').addEventListener('click',completeOnboarding);
  $('startupEnabled').addEventListener('change',changeStartup);
  $('retryStartupRead').addEventListener('click',refreshStartup);
  window.addEventListener('focus', () => { if (isHostBrowser) refreshStartup(); });
  $('pairButton').addEventListener('click',requestPairing);
  $('logoutButton').addEventListener('click',async()=>{if(!confirmDiscardCurrentSettings())return;try{await api('/api/logout',{method:'POST'});$('logoutButton').hidden=true;showPairingGate('This browser has been signed out. Pair it again to regain access.');}catch(error){toast(error.message,true);}});
  $('saveRemoteControl').addEventListener('click',async()=>{
    const requested = $('remoteControlEnabled').checked;
    try {
      await api('/api/host/remote-control',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({enabled:requested})});
      savedRemoteControlEnabled = requested;
      await refreshHostDevices();
      toast('Remote-control setting saved.');
    } catch(error) {
      $('remoteControlEnabled').checked = savedRemoteControlEnabled;
      toast(error.message,true);
    }
  });
  $('exportDiagnostics').hidden = !isHostBrowser;
  $('clearActivity').hidden = !isHostBrowser;
  $('clearActivity').addEventListener('click', async () => {
    if (!isHostBrowser) return;
    if (!window.confirm('Clear Activity history from this host? This removes only the in-memory event list for this FartClock session. Playback totals, settings and sound files will not change. This cannot be undone.')) return;
    const button = $('clearActivity');
    button.disabled = true;
    try {
      await api('/api/host/activity/clear', {method: 'POST'});
      if (state) state.events = [];
      renderEvents('allEvents', []);
      renderEvents('recentEvents', []);
      toast('Activity history cleared.');
    } catch (error) {
      toast('Could not confirm Activity clearing. Refresh the Activity page to check whether the request completed. ' + error.message, true);
    } finally {
      button.disabled = false;
    }
  });
  $('exportDiagnostics').addEventListener('click', async () => {
    const button = $('exportDiagnostics');
    button.disabled = true;
    try {
      const report = await api('/api/host/diagnostics');
      const blob = new Blob([JSON.stringify(report, null, 2) + '\\n'], {type:'application/json'});
      const objectURL = URL.createObjectURL(blob);
      const link = document.createElement('a');
      link.href = objectURL;
      link.download = 'fartclock-diagnostics.json';
      link.hidden = true;
      document.body.appendChild(link);
      link.click();
      link.remove();
      window.setTimeout(() => URL.revokeObjectURL(objectURL), 1000);
      toast('Privacy-safe diagnostics report exported.');
    } catch (error) {
      toast(error.message, true);
    } finally {
      button.disabled = false;
    }
  });
  $('refreshDevices').addEventListener('click',refreshHostDevices);
  $('pendingPairings').addEventListener('click',async event=>{const approve=event.target.closest('[data-approve-pair]');const deny=event.target.closest('[data-deny-pair]');if(!approve&&!deny)return;const requestId=(approve||deny).dataset.approvePair||(approve||deny).dataset.denyPair;const route=approve?'/api/host/pairings/approve':'/api/host/pairings/deny';try{await api(route,{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({requestId})});await refreshHostDevices();toast(approve?'Device approved.':'Pairing request cancelled or denied.');}catch(error){toast(error.message,true);}});
  $('controllerList').addEventListener('click', async event => {
    const rename = event.target.closest('[data-rename-controller]');
    if (rename) {
      const currentName = rename.dataset.controllerName || '';
      const requestedName = window.prompt(`Rename "${currentName}"? This changes only the display label; the device ID and credentials stay the same. Enter up to 48 characters:`, currentName);
      if (requestedName === null) return;
      if (!requestedName.trim()) {
        toast('Enter a name for this device.', true);
        return;
      }
      try {
        await api('/api/host/devices/rename', {
          method: 'POST',
          headers: {'Content-Type':'application/json'},
          body: JSON.stringify({controllerId: rename.dataset.renameController, name: requestedName})
        });
        await refreshHostDevices();
        toast('Device name updated.');
      } catch (error) {
        toast(error.message, true);
      }
      return;
    }
    const button = event.target.closest('[data-revoke-controller]');
    if (!button) return;
    const deviceName = button.closest('.device-row')?.querySelector('.device-copy b')?.textContent?.trim() || 'this device';
    if (!confirm(`Revoke access for "${deviceName}"? This ends its current remote session immediately. The device must send a new pairing request and be approved again before reconnecting.`)) return;
    try {
      await api('/api/host/devices/revoke', {
        method:'POST',
        headers:{'Content-Type':'application/json'},
        body:JSON.stringify({controllerId:button.dataset.revokeController})
      });
      await refreshHostDevices();
      toast('Device access revoked.');
    } catch (error) {
      toast(error.message, true);
    }
  });
  $('revokeAllDevices').addEventListener('click', async () => {
    const button = $('revokeAllDevices');
    if (button.disabled) return;
    const controllerCount = document.querySelectorAll('#controllerList [data-revoke-controller]').length;
    const pendingCount = document.querySelectorAll('#pendingPairings .device-row').length;
    const pendingSummary = pendingCount > 0
      ? `${pendingCount} pending pairing request(s) will also be cancelled.`
      : 'Any pending pairing requests will also be cancelled.';
    if (!window.confirm(`Revoke all ${controllerCount} paired device(s)? Every current remote session will stop immediately. ${pendingSummary} Each controller must pair and be approved again before reconnecting. This cannot be undone.`)) return;
    button.disabled = true;
    button.textContent = 'Revoking…';
    try {
      await api('/api/host/devices/revoke-all', {
        method: 'POST',
        headers: {'Content-Type': 'application/json'},
        body: '{}'
      });
      await refreshHostDevices();
      toast('All remote devices have been revoked.');
    } catch (error) {
      button.disabled = false;
      button.textContent = 'Revoke all';
      toast(error.message, true);
    }
  });
  $('resetTrustStore').addEventListener('click', async () => {
    const button = $('resetTrustStore');
    if (button.hidden || button.disabled) return;
    const confirmed = window.confirm('Reset the local trust store? This permanently removes every paired controller and pending pairing request, disables remote control, and requires every controller to pair and be approved again. Use this only to recover unreadable trust data. This cannot be undone.');
    if (!confirmed) return;
    button.disabled = true;
    button.textContent = 'Resetting…';
    try {
      await api('/api/host/reset', {method:'POST', headers:{'Content-Type':'application/json'}, body:'{}'});
      await refreshHostDevices();
      toast('Trust store reset. Remote control is disabled; pair each controller again when ready.');
    } catch (error) {
      button.disabled = false;
      button.textContent = 'Reset trust store';
      toast(error.message, true);
    }
  });
  $('copyAddress').addEventListener('click',async()=>{if(!dashboardURL)return;try{if(navigator.clipboard?.writeText){await navigator.clipboard.writeText(dashboardURL);}else{const input=document.createElement('textarea');input.value=dashboardURL;input.setAttribute('readonly','');input.className='copy-fallback-input';document.body.appendChild(input);input.select();const copied=document.execCommand('copy');input.remove();if(!copied)throw new Error('copy unavailable');}toast('Dashboard address copied.');}catch{toast('Copy failed. Use the address shown here.',true);}}); $('refreshActivity').addEventListener('click',refresh);
  $('playButton').addEventListener('click',()=>command('play'));
  $('toggleButton').addEventListener('click',()=>command(state?.enabled?'disable':'enable'));
  document.querySelectorAll('[data-action]').forEach(el=>el.addEventListener('click',()=>{const map={pause15:['pause',{minutes:15}],pause60:['pause',{minutes:60}],resume:['resume',{}]};const [action,extra]=map[el.dataset.action];command(action,extra);}));
  [
    'keyboardEnabled','mouseEnabled','startupTriggerEnabled','startupTriggerOnManualLaunch',
    'userSignInTriggerEnabled','sessionLockTriggerEnabled','sessionUnlockTriggerEnabled',
    'sessionEndingTriggerEnabled','idleTriggerEnabled','activityResumedTriggerEnabled',
    'applicationStartTriggerEnabled','applicationExitTriggerEnabled'
  ].forEach(id => $(id).addEventListener('change', updateTriggerControlAvailability));
  $('saveTriggers').addEventListener('click',()=>saveSettings('triggers')); $('saveSchedule').addEventListener('click',()=>saveSettings('schedule')); $('saveEffects').addEventListener('click',()=>saveSettings('effects')); $('saveUpdates').addEventListener('click',()=>saveSettings('updates'));
  $('tintOpacity').addEventListener('input',()=> $('opacityValue').textContent=`${$('tintOpacity').value}%`);
  function uploadSoundFile(file) {
    return new Promise((resolve, reject) => {
      const request = new XMLHttpRequest();
      const form = new FormData();
      form.append('file', file);
      request.open('POST', '/api/sounds');
      request.responseType = 'json';
      request.timeout = 120000;
      request.upload.addEventListener('progress', event => {
        const progress = $('uploadProgress');
        progress.hidden = false;
        if (event.lengthComputable && event.total > 0) {
          const percentage = Math.min(100, Math.round((event.loaded / event.total) * 100));
          progress.max = 100;
          progress.value = percentage;
          $('uploadStatus').textContent = 'Uploading WAV… ' + percentage + '%';
        } else {
          progress.removeAttribute('value');
          $('uploadStatus').textContent = 'Uploading WAV…';
        }
      });
      request.addEventListener('load', () => {
        const data = request.response && typeof request.response === 'object' ? request.response : {};
        if (request.status >= 200 && request.status < 300) {
          resolve(data);
          return;
        }
        const error = new Error(data.error || 'Upload failed (' + request.status + ').');
        error.status = request.status;
        reject(error);
      });
      request.addEventListener('error', () => reject(new Error('Network error while uploading the WAV file. Check the connection and try again.')));
      request.addEventListener('timeout', () => reject(new Error('The WAV upload timed out. Try again with a smaller file or a more reliable connection.')));
      request.addEventListener('abort', () => reject(new Error('The WAV upload was cancelled.')));
      request.send(form);
    });
  }

  $('soundUpload').addEventListener('change', async event => {
    const input = event.currentTarget;
    const file = input.files?.[0];
    if (!file) return;
    const maxBytes = 10 * 1024 * 1024;
    const progress = $('uploadProgress');
    const status = $('uploadStatus');
    const uploadButton = document.querySelector('label[for="soundUpload"]');
    if (file.size > maxBytes) {
      status.textContent = 'This file is larger than the 10 MB per-sound limit.';
      input.value = '';
      return;
    }
    input.disabled = true;
    uploadButton.setAttribute('aria-disabled', 'true');
    progress.hidden = false;
    progress.value = 0;
    status.textContent = 'Preparing WAV upload…';
    try {
      await uploadSoundFile(file);
      progress.value = 100;
      status.textContent = 'Upload complete. Select the new sound in the library.';
      toast('Sound added to this computer.');
      await refresh();
    } catch (error) {
      if (!isHostBrowser && (error.status === 401 || error.status === 403)) {
        showPairingGate('This controller is no longer authorised. Pair it again with the host.');
      }
      status.textContent = error.message;
      toast(error.message, true);
    } finally {
      progress.hidden = true;
      progress.value = 0;
      input.disabled = false;
      uploadButton.removeAttribute('aria-disabled');
      input.value = '';
    }
  });
  $('soundList').addEventListener('click', async event => {
    const preview = event.target.closest('[data-preview-sound]');
    const select = event.target.closest('[data-select-sound]');
    const del = event.target.closest('[data-delete-sound]');
    if (preview) await command('previewSound', {name: preview.dataset.previewSound});
    if (select) await command('selectSound', {name: select.dataset.selectSound});
    if (!del) return;

    const soundName = del.dataset.deleteSound;
    if (!window.confirm(
      `Delete "${soundName}" from this computer? This cannot be undone. You can add it again by uploading the original WAV file. The built-in default and any selected or playing sound are protected.`
    )) return;

    del.disabled = true;
    try {
      await api(`/api/sounds/${encodeURIComponent(soundName)}`, {method: 'DELETE'});
      await refresh();
      toast(`Deleted "${soundName}" from this computer.`);
    } catch (error) {
      toast(`Could not delete "${soundName}". It remains in your sound library. ${error.message}`, true);
    } finally {
      del.disabled = false;
    }
  });
  $('checkUpdates').addEventListener('click',async()=>{
    pendingUpdate=false;
    $('installUpdate').disabled=true;
    $('updateStatus').textContent='Checking the update feed…';
    try {
      const result=await api('/api/update/check',{method:'POST'});
      renderUpdateStatus({checked:true,result});
      toast(result.available?'An update is available.':'FartClock is up to date.');
    } catch(error) {
      $('updateStatus').textContent=error.message;
      toast(error.message,true);
    }
  });
  $('installUpdate').addEventListener('click',async()=>{
    if(!pendingUpdate || updateInstallController)return;
    if(!confirm('Download and verify the update installer? You can cancel before Setup launches. FartClock will close once the installer starts.'))return;
    const controller = new AbortController();
    updateInstallController = controller;
    updateCancelRequested = false;
    $('checkUpdates').disabled = true;
    $('installUpdate').disabled = true;
    $('cancelUpdateInstall').hidden = false;
    $('cancelUpdateInstall').disabled = false;
    $('cancelUpdateInstall').textContent = 'Cancel download';
    $('updateStatus').textContent = 'Downloading and verifying the update installer…';
    scheduleUpdateStatusRefresh(0, 120);
    try {
      const result=await api('/api/update/install',{method:'POST',signal:controller.signal});
      updateInstallController = null;
      $('cancelUpdateInstall').hidden = true;
      $('updateStatus').textContent=result.message;
      toast('Verified installer launched. FartClock will close for the upgrade.');
    } catch(error) {
      updateInstallController = null;
      updateCancelRequested = false;
      $('cancelUpdateInstall').hidden = true;
      $('cancelUpdateInstall').disabled = false;
      try {
        const status = await api('/api/update/status');
        renderUpdateStatus(status);
        if (status.launched) {
          toast('The verified installer had already launched. FartClock is closing for the upgrade.');
        } else if (status.error) {
          toast(status.error,true);
        } else if (status.installing) {
          $('updateStatus').textContent = 'The request ended while the update was running. Waiting for the host to confirm whether Setup started…';
          scheduleUpdateStatusRefresh(0, 8);
        } else if (error.name === 'AbortError') {
          $('updateStatus').textContent = 'The update request was cancelled. Check for updates before trying again.';
          $('checkUpdates').disabled = false;
        } else {
          $('updateStatus').textContent = 'The update could not be started: ' + error.message;
          toast(error.message,true);
        }
      } catch {
        $('updateStatus').textContent = error.name === 'AbortError'
          ? 'The connection ended while cancelling. Reopen FartClock and check update status before trying again.'
          : 'The update request failed and the host could not confirm its state. Reopen FartClock before retrying.';
        toast($('updateStatus').textContent,true);
      }
    } finally {
      updateInstallController = null;
      updateCancelRequested = false;
      $('cancelUpdateInstall').hidden = true;
      $('cancelUpdateInstall').disabled = false;
      $('cancelUpdateInstall').textContent = 'Cancel download';
    }
  });
  $('cancelUpdateInstall').addEventListener('click',()=>{
    if (!updateInstallController || updateCancelRequested)return;
    updateCancelRequested = true;
    $('cancelUpdateInstall').disabled = true;
    $('cancelUpdateInstall').textContent = 'Cancelling…';
    $('updateStatus').textContent = 'Requesting cancellation of the update download…';
    updateInstallController.abort();
  });
  // Loopback sessions normally open Overview so first-run onboarding and
  // playback controls are immediately visible. The tray's Manage devices
  // command adds ?view=devices; remote sessions cannot request host-only views.
  const requestedView = new URLSearchParams(location.search).get('view');
  switchView('overview');
  // Host-only deep links are applied only after /api/connect has verified
  // the accepted socket is genuinely local to this Victim process.
  refresh().then(() => {
    if (sessionModeVerified && isHostBrowser && requestedView === 'devices') {
      switchView('devices');
    }
  });
})();
