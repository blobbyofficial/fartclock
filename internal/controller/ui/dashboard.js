(() => {
  'use strict';
  const $ = (id) => document.getElementById(id);
  let toastEl = $('toast');
  let state = null;
  let playRequestPending = false;
  let playbackStatusTimer = null;
  let playbackStatusFailures = 0;
  let pendingUpdate = false;
  let dashboardAddress = 'discovering…';
  let dashboardURL = '';
  let toastTimer = null;
  let pairingRequestID = '';
  let deviceRefreshTimer = null;
  let controllerStatusRefreshTimer = null;
  let controllerConnectionState = 'connecting';
  let controllerHasConnectedOnce = false;
  let controllerRetryPending = false;
  let savedRemoteControlEnabled = false;
  let hostDeviceRefreshSequence = 0;
  let startupEnabled = null;
  let startupRequestPending = false;
  let startupReadPending = false;
  let controllerVersion = '';
  function isLoopbackHostname(hostname) {
    const host = String(hostname || '').toLowerCase().replace(/^\[|\]$/g, '');
    if (host === 'localhost' || host === '::1') return true;
    const octets = host.split('.');
    if (octets.length !== 4 || octets[0] !== '127') return false;
    return octets.every(part => /^\d{1,3}$/.test(part) && Number(part) <= 255);
  }
  const isControllerApp = window.FARTCLOCK_ROLE === 'controller';
  document.body.classList.toggle('controller-app', isControllerApp);
  const isHostBrowser = !isControllerApp && isLoopbackHostname(location.hostname);
  $('sessionRole').textContent = isHostBrowser ? 'Host computer' : (isControllerApp ? 'Villain controller' : 'Paired controller');
  $('sessionRole').classList.toggle('remote', !isHostBrowser);
  const views = ['overview','triggers','schedule','sounds','effects','startup','updates','activity','devices'];
  const pageNames = {overview:'Overview',triggers:'Triggers',schedule:'Schedule',sounds:'Sound library',effects:'Screen & audio',startup:'Startup',updates:'Updates',activity:'Activity',devices:'Trusted devices'};
  $('devicesNav').hidden = !isHostBrowser;
  $('startupNav').hidden = !isHostBrowser && !isControllerApp;
  const startupAppName = isControllerApp ? 'FartClock Villain' : 'FartClock';
  const startupApiPath = isControllerApp ? '/api/local/startup' : '/api/host/startup';
  $('startupEnabled').setAttribute('aria-label', 'Start ' + startupAppName + ' when I sign in to Windows');
  if (isControllerApp) {
    $('installedVersionLabel').textContent = 'HOST VERSION';
    $('startupPageDescription').textContent = 'Choose whether Villain launches automatically after you sign in to this Windows account.';
    $('startupAppTitle').textContent = 'Start Villain with Windows';
    $('startupAppDescription').textContent = 'Launch FartClock Villain quietly in the notification area without opening a browser.';
    $('startupHint').textContent = 'This setting applies only to Villain, not the Victim host. Turn it off before deleting the portable application folder so Windows does not retain a stale startup entry.';
  }
  $('logoutButton').hidden = isHostBrowser;
  $('disconnectButton').hidden = !isControllerApp;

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
      if (isControllerApp && (response.status === 401 || response.status === 403) && !path.startsWith('/api/local/')) {
        showControllerGate(data.error || 'This Villain installation is no longer authorised. Select the host and pair it again.');
      } else if (!isHostBrowser && !isControllerApp && (response.status === 401 || response.status === 403) && !path.startsWith('/api/pair/')) {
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
    if (name === 'startup' && (isHostBrowser || isControllerApp)) refreshStartup();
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
      system: 'Windows event',
      remote: 'Remote controller',
      manual: 'Manual'
    };
    const resultNames = {
      accepted: 'Accepted',
      started: 'Started',
      completed: 'Completed',
      skipped: 'Skipped',
      blocked: 'Blocked',
      failed: 'Failed'
    };
    el.innerHTML = events.slice().reverse().map(event => {
      const message = event.message || 'Activity event';
      const metadata = [];
      if (event.source) {
        const source = Object.prototype.hasOwnProperty.call(sourceNames, event.source)
          ? sourceNames[event.source] : event.source;
        metadata.push('<span class="event-meta event-source">' + esc(source) + '</span>');
      }
      if (event.trigger) metadata.push('<span class="event-meta">' + esc(event.trigger) + '</span>');
      if (event.sound) metadata.push('<span class="event-meta">Sound · ' + esc(event.sound) + '</span>');
      if (event.controllerName) metadata.push('<span class="event-meta">Device · ' + esc(event.controllerName) + '</span>');
      if (event.reason) metadata.push('<span class="event-reason">' + esc(event.reason) + '</span>');
      const result = Object.prototype.hasOwnProperty.call(resultNames, event.result)
        ? resultNames[event.result] : '';
      const resultClass = result ? ' event-result-' + event.result : '';
      const hasDetails = metadata.length > 0 || Boolean(event.result);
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
  function renderSounds(sounds) {
    $('soundCount').textContent = `${sounds.length} sound${sounds.length===1?'':'s'}`;
    const list = $('soundList');
    if (!sounds.length) { list.innerHTML = '<div class="empty-state">No WAV sounds found. Upload one to get started.</div>'; return; }
    list.innerHTML = sounds.map(sound => {
      const selected = sound.name === state.settings.currentSound;
      return `<div class="sound-row"><span class="sound-symbol">♫</span><div class="sound-meta"><b>${esc(sound.name)}</b><small>${(sound.size/1024).toFixed(1)} KB${selected?' · Currently selected':''}</small></div><div class="sound-actions"><button class="mini-button" data-preview-sound="${esc(sound.name)}" title="Preview sound" aria-label="Preview ${esc(sound.name)}">▶</button><button class="mini-button ${selected?'selected':''}" data-select-sound="${esc(sound.name)}">${selected?'Selected':'Use'}</button>${sound.name.toLowerCase()!=='default.wav'?`<button class="mini-button" data-delete-sound="${esc(sound.name)}" title="Delete sound" aria-label="Delete ${esc(sound.name)}">×</button>`:''}</div></div>`;
    }).join('');
  }
  function renderEventTriggerControls(settings) {
    const triggers = settings.eventTriggers || {};
    const groups = [
      {title:'WINDOWS SESSION',items:[
        ['windowsStartup','The Grand Entrance','Play when this user starts FartClock with Windows.'],
        ['manualLaunch','Manual application launch','Also play when FartClock is opened or restarted manually.'],
        ['userSignIn','The Main Character Arrives','Play when Windows signs this user in.'],
        ['sessionLock','Do Not Disturb','Play when this Windows session is locked.'],
        ['sessionUnlock','The Return From Exile','Play when this Windows session is unlocked.'],
        ['sessionEnding','The Final Fartwell','Make one best-effort attempt after Windows confirms sign-out or shutdown. Windows may stop FartClock or audio before it finishes; FartClock never delays shutdown.']
      ]},
      {title:'SYSTEM STATE',items:[
        ['idle','The Abandoned Throne','Play once after Windows reports no user input for the selected period.'],
        ['activityResumed','The Great Return','Play once when activity resumes after the same idle period.']
      ]},
      {title:'APPLICATION ACTIVITY',items:[
        ['applicationStart','Entering the Chat','Play when a selected application starts.'],
        ['applicationExit','Leaving the Chat','Play when a selected application exits.']
      ]}
    ];
    $('eventTriggerControls').innerHTML = groups.map(group => {
      const rows = group.items.map(([id,label,description]) => {
        const enabled = triggers[id]?.enabled === true;
        return '<label class="event-trigger-row" data-event-trigger-row="' + id + '">' +
          '<span class="event-trigger-copy"><strong>' + esc(label) + '</strong><small>' + esc(description) + '</small></span>' +
          '<span class="switch"><input type="checkbox" data-event-trigger-enabled="' + id + '" aria-label="Enable ' + esc(label) + '" ' + (enabled ? 'checked' : '') + '><span></span></span>' +
        '</label>';
      }).join('');
      return '<section class="event-trigger-group"><div class="trigger-category-heading"><span class="eyebrow">' + group.title + '</span></div>' + rows + '</section>';
    }).join('');
    const idleThreshold = Number(triggers.idle?.thresholdSeconds || 300);
    const watchedApps = Array.isArray(settings.applicationTriggerApps) ? settings.applicationTriggerApps : [];
    const excludedApps = Array.isArray(settings.applicationTriggerExcludedApps) ? settings.applicationTriggerExcludedApps : [];
    $('eventTriggerControls').insertAdjacentHTML('beforeend',
      '<div class="event-trigger-extra">' +
        '<div class="event-trigger-extra-field"><label for="idleAfterSeconds">Idle period before triggering</label><div class="unit-input"><input id="idleAfterSeconds" class="text-input" type="number" min="30" max="86400" step="1" value="' + idleThreshold + '"><span>seconds</span></div><small>Used by both idle and activity-resumed triggers. Windows reports aggregate last-input time only; FartClock does not collect keystrokes, typed text, mouse coordinates or input history.</small></div>' +
        '<div class="event-trigger-extra-field"><label for="applicationTriggerApps">Selected application executables (one per line)</label><textarea id="applicationTriggerApps" class="textarea-input" rows="3" placeholder="notepad.exe&#10;chrome.exe">' + esc(watchedApps.join('\n')) + '</textarea><small>Application start/exit triggers only watch these executable names. Leave empty to keep them inactive.</small></div>' +
        '<div class="event-trigger-extra-field"><label for="applicationTriggerExcludedApps">Excluded executables (one per line)</label><textarea id="applicationTriggerExcludedApps" class="textarea-input" rows="3" placeholder="obs64.exe&#10;resolve.exe">' + esc(excludedApps.join('\n')) + '</textarea><small>Exclusions always take precedence over the watch list.</small></div>' +
      '</div>'
    );
  }

  function updateTriggerControlAvailability() {
    $('keyboardKey').disabled = !$('keyboardEnabled').checked;
    $('mouseButton').disabled = !$('mouseEnabled').checked;
    const isEnabled = id => {
      const input = $('eventTriggerControls').querySelector('[data-event-trigger-enabled="' + id + '"]');
      return input?.checked === true;
    };
    $('eventTriggerControls').querySelectorAll('[data-event-trigger-row]').forEach(row => {
      const id = row.dataset.eventTriggerRow;
      const parentDisabled = id === 'manualLaunch' && !isEnabled('windowsStartup');
      const input = row.querySelector('[data-event-trigger-enabled]');
      if (input) input.disabled = parentDisabled;
      row.setAttribute('aria-disabled', String(parentDisabled));
    });
    const idleEnabled = isEnabled('idle') || isEnabled('activityResumed');
    const appEnabled = isEnabled('applicationStart') || isEnabled('applicationExit');
    $('idleAfterSeconds').disabled = !idleEnabled;
    $('applicationTriggerApps').disabled = !appEnabled;
    $('applicationTriggerExcludedApps').disabled = !appEnabled;
    const overrideEnabled = {
      keyboard: $('keyboardEnabled').checked,
      mouse: $('mouseEnabled').checked,
      windowsStartup: isEnabled('windowsStartup'),
      manualLaunch: isEnabled('windowsStartup') && isEnabled('manualLaunch'),
      userSignIn: isEnabled('userSignIn'),
      sessionLock: isEnabled('sessionLock'),
      sessionUnlock: isEnabled('sessionUnlock'),
      sessionEnding: isEnabled('sessionEnding'),
      idle: isEnabled('idle'),
      activityResumed: isEnabled('activityResumed'),
      applicationStart: isEnabled('applicationStart'),
      applicationExit: isEnabled('applicationExit')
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
        ? '<option value="' + esc(selectedSound) + '" selected>' + esc(selectedSound) + ' (not in library)</option>'
        : '';
      const soundOptions = '<option value="" ' + (selectedSound ? '' : 'selected') + '>Inherit global (' + esc(currentSound) + ')</option>' +
        missingOption + sounds.map(sound => '<option value="' + esc(sound.name) + '" ' + (selectedSound === sound.name ? 'selected' : '') + '>' + esc(sound.name) + '</option>').join('');
      return '<div class="trigger-override-row" data-trigger-override="' + id + '">' +
        '<strong>' + esc(label) + '</strong>' +
        '<label>Sound<select class="select-input" data-trigger-sound aria-label="' + esc(label) + ' sound">' + soundOptions + '</select></label>' +
        '<label>Cooldown (seconds)<input class="text-input" data-trigger-cooldown type="number" min="0" max="3600" step="1" value="' + Number(trigger.cooldownSeconds || 0) + '" aria-label="' + esc(label) + ' cooldown in seconds"></label>' +
      '</div>';
    }).join('');
  }
  function applySettings(s) {
    $('keyboardEnabled').checked=s.keyboardEnabled; $('keyboardKey').value=s.keyboardKey;
    $('mouseEnabled').checked=s.mouseEnabled; $('mouseButton').value=s.mouseButton; $('triggerScope').value=s.triggerScope || 'global';
    $('allowedApps').value=(s.allowedApps||[]).join('\n'); $('excludedApps').value=(s.excludedApps||[]).join('\n');
    renderEventTriggerControls(s);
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

  function renderControllerConnection(status) {
    const previous = controllerConnectionState;
    if (controllerHasConnectedOnce && previous === 'connected' && status === 'disabled') {
      toast('The host owner disabled remote control. Your saved pairing is retained.', true);
    } else if (controllerHasConnectedOnce && previous === 'connected' && status !== 'connected') {
      toast('Connection to the host was lost. Villain is trying to reconnect.', true);
    } else if (controllerHasConnectedOnce && previous === 'disabled' && status === 'connected') {
      toast('Remote control has been re-enabled on the host.');
    } else if (controllerHasConnectedOnce && previous !== 'connected' && previous !== 'disabled' && status === 'connected') {
      toast('Connection to the host has been restored.');
    }
    if (status === 'connected') controllerHasConnectedOnce = true;
    controllerConnectionState = status;
    const labels = {
      connected: 'Host connected',
      connecting: 'Connecting…',
      reconnecting: 'Reconnecting…',
      offline: 'Host offline',
      disabled: 'Remote control disabled'
    };
    const pill = $('statusPill');
    pill.classList.toggle('off', status === 'offline' || status === 'disabled');
    pill.classList.toggle('reconnecting', status === 'connecting' || status === 'reconnecting');
    pill.classList.toggle('connected', status === 'connected');
    pill.innerHTML = `<i aria-hidden="true"></i>${labels[status] || labels.reconnecting}`;

    const notice = $('controllerConnectionNotice');
    if (notice) {
      notice.hidden = !isControllerApp || (status !== 'reconnecting' && status !== 'offline' && status !== 'disabled');
      $('controllerConnectionNoticeTitle').textContent = status === 'disabled'
        ? 'Remote control is disabled on the host'
        : status === 'offline' ? 'Host is unreachable' : 'Reconnecting to host';
      $('controllerConnectionNoticeText').textContent = status === 'disabled'
        ? 'The host owner has turned remote control off. Enable it on the Victim computer to restore this connection. Your saved pairing remains on this computer.'
        : status === 'offline'
          ? 'Check that the host is running and both devices can reach each other on the same trusted network.'
          : 'The secure connection is temporarily unavailable. Villain will keep retrying automatically.';
      const reconnectHelp = $('controllerReconnectHelp');
      if (reconnectHelp) {
        reconnectHelp.hidden = !isControllerApp || status !== 'offline';
        if (status === 'offline' && previous !== 'offline') reconnectHelp.open = true;
        else if (status !== 'offline') reconnectHelp.open = false;
      }
      const retry = $('retryControllerConnection');
      if (retry) {
        retry.disabled = controllerRetryPending;
        retry.textContent = controllerRetryPending ? 'Retrying…' : 'Retry now';
      }
    }
  }

  async function retryControllerConnection() {
    if (!isControllerApp || controllerRetryPending || $('appShell').hidden) return;
    controllerRetryPending = true;
    const retry = $('retryControllerConnection');
    if (retry) { retry.disabled = true; retry.textContent = 'Retrying…'; }
    try {
      await api('/api/local/heartbeat', {method:'POST',headers:{'Content-Type':'application/json'},body:'{}'});
      await refresh();
      await refreshControllerConnection();
    } catch (error) {
      let hostDisabled = false;
      try {
        const latest = await api('/api/local/status');
        hostDisabled = latest.connection?.remoteControlDisabled === true;
      } catch {
        // If local status is unavailable, retain the conservative offline state.
      }
      renderControllerConnection(hostDisabled ? 'disabled' : 'offline');
      if (!hostDisabled) {
        $('controllerConnectionNoticeText').textContent = error.message + ' Villain will continue automatic retries.';
      }
    } finally {
      controllerRetryPending = false;
      if (retry) { retry.disabled = false; retry.textContent = 'Retry now'; }
    }
  }
  function stopControllerStatusRefresh() {
    if (controllerStatusRefreshTimer !== null) {
      window.clearTimeout(controllerStatusRefreshTimer);
      controllerStatusRefreshTimer = null;
    }
  }
  async function refreshControllerConnection() {
    controllerStatusRefreshTimer = null;
    if (!isControllerApp || $('appShell').hidden) return;
    let retryDelay = 10000;
    try {
      const status = await api('/api/local/status');
      if (typeof status.villainVersion === 'string' && status.villainVersion.trim()) {
        controllerVersion = status.villainVersion.trim();
        $('versionText').textContent = 'Villain v' + controllerVersion;
      }
      if (!status.paired || !status.selectedHost) {
        showControllerGate('This controller is no longer paired with the selected host. Select the host and pair again.');
        return;
      }
      const connection = status.connection || {};
      const meta = $('controllerConnectionMeta');
      if (meta) {
        meta.hidden = !isControllerApp;
        const lastSuccess = Date.parse(connection.lastSuccessAt || '');
        if (Number.isFinite(lastSuccess)) {
          const seconds = Math.max(0, Math.floor((Date.now() - lastSuccess) / 1000));
          meta.textContent = seconds < 10
            ? 'Secure host connection verified moments ago.'
            : seconds < 60
              ? 'Last secure host check ' + seconds + ' seconds ago.'
              : 'Last secure host check ' + Math.floor(seconds / 60) + ' minutes ago.';
        } else {
          meta.textContent = 'Waiting for the first authenticated host check.';
        }
      }
      if (connection.remoteControlDisabled === true) {
        renderControllerConnection('disabled');
        retryDelay = 25000;
      } else if (connection.connected === true) {
        renderControllerConnection('connected');
        retryDelay = 10000;
      } else {
        const failures = Math.max(0, Number(connection.heartbeatFailures || 0));
        renderControllerConnection(failures >= 3 ? 'offline' : 'reconnecting');
        // The app-owned heartbeat runs independently. Poll the local status
        // endpoint less often during prolonged outages to avoid busy retrying.
        retryDelay = Math.min(30000, 2000 * (2 ** Math.min(4, failures)));
      }
    } catch {
      renderControllerConnection('reconnecting');
      retryDelay = Math.min(30000, Math.max(2000, retryDelay * 2));
    } finally {
      if (!$('appShell').hidden) {
        controllerStatusRefreshTimer = window.setTimeout(refreshControllerConnection, retryDelay);
      }
    }
  }
  function startControllerStatusRefresh() {
    stopControllerStatusRefresh();
    if (!isControllerApp || $('appShell').hidden) return;
    renderControllerConnection('connecting');
    refreshControllerConnection();
  }
  function render() {
    if (!state) return;
    updatePlaybackControls();
    $('versionText').textContent = isControllerApp
      ? (controllerVersion ? 'Villain v' + controllerVersion : 'Villain')
      : `v${state.version}`;
    $('installedVersion').textContent = isControllerApp ? `Host v${state.version}` : `v${state.version}`;
    if (isControllerApp) {
      renderControllerConnection(controllerConnectionState);
    } else {
      $('statusPill').classList.toggle('off',!state.enabled);
      $('statusPill').innerHTML=`<i aria-hidden="true"></i>${state.enabled?'Farting enabled':'Farting disabled'}`;
    }
    $('toggleButton').textContent=state.enabled?'Disable farting':'Enable farting';
    $('statTotal').textContent=state.totalFarts.toLocaleString(); $('statHour').textContent=state.fartsThisHour;
    $('statSound').textContent=state.currentSound; $('statAddress').textContent=dashboardAddress;
    $('nextFart').textContent=state.settings.hourlyEnabled&&state.nextFart?`Next scheduled sound ${fmtTime(state.nextFart)}`:'Timed playback is off';
    $('summarySchedule').textContent=state.settings.hourlyEnabled?(state.settings.randomInterval?`${formatDuration(state.settings.intervalMinMilliseconds)}–${formatDuration(state.settings.intervalMaxMilliseconds)}, random`:`Every ${formatDuration(state.settings.intervalMilliseconds)}`):'Off';
    $('summaryKeyboard').textContent=state.settings.keyboardEnabled?`Key ${state.settings.keyboardKey}`:'Off';
    $('summaryMouse').textContent=state.settings.mouseEnabled?`${state.settings.mouseButton} click`:'Off';
    $('summaryQuiet').textContent=state.settings.quietHoursEnabled?`${state.settings.quietStart}–${state.settings.quietEnd}`:'Off';
    applySettings(state.settings); renderSounds(state.sounds); renderEvents('recentEvents',state.events);
    if ($('view-activity').classList.contains('active')) renderEvents('allEvents',state.events);
  }
  function renderUpdateStatus(status) {
    if (!status) return;
    if (status.checking) { $('updateStatus').textContent='Checking the release feed…'; $('checkUpdates').disabled=true; $('installUpdate').disabled=true; return; }
    if (status.installing) { $('updateStatus').textContent='Installing the verified update…'; $('checkUpdates').disabled=true; $('installUpdate').disabled=true; return; }
    if (status.error) { pendingUpdate=false; $('checkUpdates').disabled=false; $('installUpdate').disabled=true; $('updateStatus').textContent=status.error; return; }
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
        ? `No Preview releases have been published yet. Connected Victim version: ${result.current||state?.version||''}.`
        : `No Stable releases have been published yet. This preview host should use the Preview channel. Connected Victim version: ${result.current||state?.version||''}.`;
    } else {
      $('updateStatus').textContent = result.available
        ? `Victim version ${result.latest} is available on the ${channelName} channel. ${result.notes||''}`
        : `Connected Victim is up to date (${result.current||state?.version||''}) on the ${channelName} channel.`;
    }
  }
  function showControllerGate(message) {
    stopControllerStatusRefresh();
    $('appShell').hidden = true;
    $('controllerGate').hidden = false;
    if (message) $('controllerStatus').textContent = message;
  }
  async function scanControllerHosts() {
    const button = $('controllerScan');
    button.disabled = true;
    $('controllerStatus').textContent = 'Searching the local network for secure FartClock hosts…';
    try {
      const result = await api('/api/local/scan', {method:'POST',headers:{'Content-Type':'application/json'},body:'{}'});
      const hosts = result.hosts || [];
      const saved = result.savedHosts || [];
      $('controllerNetworkHelp').open = hosts.length === 0 || Boolean(result.error);
      const byID = new Map(hosts.map(item => [item.id, item]));
      for (const item of saved) {
        if (!byID.has(item.id)) byID.set(item.id, {...item, saved:true, online:false});
        else byID.get(item.id).saved = true;
      }
      const list = [...byID.values()];
      $('controllerHostList').innerHTML = list.length ? list.map(item => {
        const id = typeof item.id === 'string' ? item.id : '';
        const hostnameLabel = id.toLowerCase().replace(/[^a-z0-9]/g, '').slice(0, 12) || 'default';
        const expectedTLSName = 'fartclock-' + hostnameLabel + '.local';
        const port = item.httpsPort;
        const tlsName = typeof item.tlsName === 'string' ? item.tlsName : '';
        const fingerprint = typeof item.tlsFingerprint === 'string' ? item.tlsFingerprint : '';
        const hasHTTPPort = Object.prototype.hasOwnProperty.call(item, 'httpPort');
        const httpPort = item.httpPort;
        const httpPortValid = !hasHTTPPort || (typeof httpPort === 'number' &&
          Number.isInteger(httpPort) && httpPort >= 1024 && httpPort <= 65535 && httpPort !== port);
        const secure = id.length > 0 && typeof port === 'number' && Number.isInteger(port) &&
          port >= 1024 && port <= 65535 && httpPortValid && tlsName === expectedTLSName &&
          /^[0-9a-f]{64}$/i.test(fingerprint);
        const saved = item.saved === true;
        let hostState = 'discovered';
        let status = 'Discovered host · not yet paired; TLS identity and certificate pin checked on connect';
        if (!secure) {
          hostState = saved ? 'unavailable' : 'untrusted';
          status = saved
            ? 'Saved paired host · secure connection details unavailable; cannot connect'
            : 'Untrusted discovery record · invalid or incomplete HTTPS identity; cannot connect';
        } else if (saved && item.online === false) {
          hostState = 'unavailable';
          status = 'Saved, paired host · not discovered in this scan';
        } else if (saved) {
          hostState = 'saved-paired';
          status = 'Saved, paired host · rediscovered; certificate pin checked on connect';
        }
        const hostName = typeof item.name === 'string' && item.name.trim() ? item.name.trim() : 'FartClock host';
        const label = saved ? 'Connect' : 'Select';
        const forget = saved
          ? '<button class="mini-button button-outline" data-controller-forget="' + esc(id) + '" aria-label="Forget saved host ' + esc(hostName) + '">Forget</button>'
          : '';
        return '<div class="controller-host" data-host-state="' + hostState + '"><div><b>' + esc(hostName) + '</b><small>' +
          esc(item.address || item.host || 'Address unavailable') + ' · ' + esc(item.version || '') +
          '</small><small class="security-note controller-host-state">' + esc(status) + '</small></div><div class="controller-host-actions"><button class="mini-button" data-controller-select="' +
          esc(id) + '" aria-label="' + esc(label + ' ' + hostName) + '" ' + (secure ? '' : 'disabled') + '>' + label + '</button>' + forget + '</div></div>';
      }).join('') : '<div class="empty-state">No FartClock hosts were found. Check that both computers are on the same private network and that discovery is allowed.</div>';
      $('controllerStatus').textContent = result.error || (hosts.length
        ? 'Found ' + hosts.length + ' host(s). Select a secure host to continue.'
        : (saved.length ? 'Saved hosts are shown above. They may be offline or outside this network.' : 'No hosts found. Start FartClock on the host computer, then scan again.'));
    } catch (error) {
      $('controllerNetworkHelp').open = true;
      $('controllerHostList').innerHTML = '<div class="empty-state">Discovery could not complete. Check the local network and try again.</div>';
      $('controllerStatus').textContent = error.message;
    } finally {
      button.disabled = false;
    }
  }
  async function selectControllerHost(id) {
    try {
      const result = await api('/api/local/select', {method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({id})});
      if (result.paired) {
        $('controllerGate').hidden = true;
        $('appShell').hidden = false;
        $('sessionRole').textContent = 'Villain controller';
        switchView('overview');
        await refresh();
        startControllerStatusRefresh();
        return;
      }
      $('controllerSelected').hidden = false;
      $('controllerPairVerify').hidden = true;
      $('controllerSelectedName').textContent = result.host?.name || 'Selected FartClock host';
      $('controllerSelectedAddress').textContent = (result.host?.address || '') + ' · HTTPS ' + (result.host?.httpsPort || '');
      $('controllerPairStart').disabled = false;
      $('controllerStatus').textContent = 'The host is selected. Request pairing, compare the verification codes, then wait for approval on the host computer.';
    } catch (error) {
      $('controllerStatus').textContent = error.message;
    }
  }
  async function startControllerPairing() {
    const button = $('controllerPairStart');
    button.disabled = true;
    $('controllerStatus').textContent = 'Requesting approval over the verified HTTPS connection…';
    try {
      const session = await api('/api/local/pair/start', {
        method:'POST',headers:{'Content-Type':'application/json'},
        body:JSON.stringify({deviceName:$('controllerDeviceName').value.trim() || 'Villain desktop'})
      });
      $('controllerPairVerify').hidden = false;
      $('controllerVerificationCode').textContent = session.verificationCode;
      $('controllerHostCode').value = '';
      $('controllerHostCode').focus();
      $('controllerStatus').textContent = 'A request is waiting on the host computer. Compare the code below with the code shown in Devices on that host.';
    } catch (error) {
      $('controllerStatus').textContent = error.message;
      button.disabled = false;
    }
  }
  function showPendingControllerPairing(status) {
    const pairing = status.pairing;
    const host = status.selectedHost;
    if (!pairing || !pairing.session || !host) return false;
    const expiresAt = Date.parse(pairing.expiresAt || '');
    if (!Number.isFinite(expiresAt) || Date.now() >= expiresAt) return false;
    $('controllerSelected').hidden = false;
    $('controllerPairVerify').hidden = false;
    $('controllerSelectedName').textContent = host.name || 'Selected FartClock host';
    $('controllerSelectedAddress').textContent = (host.address || '') + ' · HTTPS ' + (host.httpsPort || '');
    $('controllerPairStart').disabled = true;
    $('controllerVerificationCode').textContent = pairing.session.verificationCode || '••••-••••';
    $('controllerHostCode').value = '';
    $('controllerPairConfirm').disabled = false;
    $('controllerStatus').textContent = 'An existing pairing request is still active. Compare the code again with the one shown on the host, then continue.';
    return true;
  }
  async function cancelControllerPairing() {
    const button = $('controllerPairCancel');
    button.disabled = true;
    try {
      const result = await api('/api/local/pair/cancel', {method:'POST',headers:{'Content-Type':'application/json'},body:'{}'});
      const status = await api('/api/local/status');
      if (status.selectedHost && status.paired) {
        $('controllerGate').hidden = true;
        $('appShell').hidden = false;
        $('sessionRole').textContent = 'Villain controller';
        switchView('overview');
        toast('The host approved the pairing before cancellation completed.');
        await refresh();
        startControllerStatusRefresh();
        return;
      }
      $('controllerPairVerify').hidden = true;
      $('controllerPairStart').disabled = false;
      $('controllerPairConfirm').disabled = false;
      $('controllerStatus').textContent = result.hostNotified
        ? 'Pairing cancelled. The host removed this pending request.'
        : 'Pairing cancelled locally, but the host could not be reached. Its pending request will expire automatically.';
    } catch (error) {
      $('controllerStatus').textContent = error.message;
    } finally {
      button.disabled = false;
    }
  }
  async function confirmControllerPairing() {
    const button = $('controllerPairConfirm');
    button.disabled = true;
    try {
      await api('/api/local/pair/confirm', {
        method:'POST',headers:{'Content-Type':'application/json'},
        body:JSON.stringify({verificationCode:$('controllerHostCode').value})
      });
      const status = await api('/api/local/status');
      const expiresAt = Date.parse(status.pairing?.expiresAt || '');
      $('controllerStatus').textContent = 'Codes match. Waiting for the person at the host to approve this controller…';
      while (Number.isFinite(expiresAt) && Date.now() < expiresAt) {
        const result = await api('/api/local/pair/check', {method:'POST',headers:{'Content-Type':'application/json'},body:'{}'});
        if (result.approved) {
          $('controllerGate').hidden = true;
          $('appShell').hidden = false;
          $('sessionRole').textContent = 'Villain controller';
          switchView('overview');
          toast('The host approved this Villain installation.');
          await refresh();
          startControllerStatusRefresh();
          return;
        }
        await new Promise(resolve => window.setTimeout(resolve, 1400));
      }
      throw new Error('The pairing request expired. Start a new request and compare the codes again.');
    } catch (error) {
      $('controllerStatus').textContent = error.message;
      button.disabled = false;
    }
  }
  async function bootController() {
    showControllerGate('Choose a host from the local network or reconnect to a saved host.');
    try {
      const status = await api('/api/local/status');
      if (status.selectedHost && status.paired) {
        $('controllerGate').hidden = true;
        $('appShell').hidden = false;
        switchView('overview');
        await refresh();
        startControllerStatusRefresh();
        return;
      }
      if (status.pairing) {
        if (showPendingControllerPairing(status)) return;
        await api('/api/local/pair/cancel', {method:'POST',headers:{'Content-Type':'application/json'},body:'{}'});
      }
    } catch (error) {
      $('controllerStatus').textContent = error.message;
    }
    await scanControllerHosts();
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
    return Number.isNaN(date.getTime()) ? 'Last seen time unavailable' : `Last seen ${date.toLocaleString()}`;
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
      const controllers = data.controllers || [];
      $('controllerList').innerHTML = controllers.length ? controllers.map(item => {
        const connected = item.connected === true;
        const liveStatus = `<span class="device-connection ${connected ? 'connected' : 'offline'}">${connected ? 'Connected' : 'Offline'}</span>`;
        return `<div class="device-row"><div class="device-copy"><b>${esc(item.name)}</b><small>${liveStatus} · ${formatLastSeen(item.lastSeenAt)} · Expires ${new Date(item.expiresAt).toLocaleDateString()}</small><small class="device-id">Device ID: ${esc(item.id)}</small></div><div class="device-actions"><button class="mini-button" data-revoke-controller="${esc(item.id)}">Revoke</button></div></div>`;
      }).join('') : '<div class="empty-state">No paired devices.</div>';
    } catch (error) { if (!silent) toast(error.message, true); }
  }
  async function refreshStartup() {
    if ((!isHostBrowser && !isControllerApp) || startupRequestPending || startupReadPending) return;
    const control = $('startupEnabled');
    const status = $('startupStatus');
    const retry = $('retryStartupRead');
    startupReadPending = true;
    control.disabled = true;
    if (retry) retry.disabled = true;
    try {
      const result = await api(startupApiPath);
      startupEnabled = result.enabled === true;
      control.checked = startupEnabled;
      control.disabled = false;
      status.textContent = startupEnabled
        ? (isControllerApp
          ? 'Enabled — FartClock Villain will launch in the notification area without opening a browser when you sign in.'
          : 'Enabled — FartClock will launch in the system tray when you sign in.')
        : `Disabled — ${startupAppName} will only start when you launch it yourself.`;
      control.disabled = false;
      if (retry) { retry.hidden = true; retry.disabled = false; }
    } catch (error) {
      startupEnabled = null;
      control.disabled = true;
      status.textContent = `Startup preference could not be read: ${error.message}`;
      if (retry) { retry.hidden = false; retry.disabled = false; }
    } finally {
      startupReadPending = false;
    }
  }

  async function changeStartup() {
    if ((!isHostBrowser && !isControllerApp) || startupRequestPending || startupReadPending || startupEnabled === null) return;
    const control = $('startupEnabled');
    const requested = control.checked;
    startupRequestPending = true;
    control.disabled = true;
    try {
      const result = await api(startupApiPath, {
        method: 'POST',
        headers: {'Content-Type': 'application/json'},
        body: JSON.stringify({enabled: requested})
      });
      startupEnabled = result.enabled === true;
      control.checked = startupEnabled;
      $('startupStatus').textContent = startupEnabled
        ? (isControllerApp
          ? 'Enabled — FartClock Villain will launch in the notification area without opening a browser when you sign in.'
          : 'Enabled — FartClock will launch in the system tray when you sign in.')
        : `Disabled — ${startupAppName} will only start when you launch it yourself.`;
      toast(startupEnabled ? startupAppName + ' will start when you sign in.' : 'Automatic startup disabled.');
    } catch (error) {
      control.checked = startupEnabled;
      $('startupStatus').textContent = `Could not change startup preference: ${error.message}`;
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
        if ($('hostIdentity')) $('hostIdentity').textContent = connection.hostname || dashboardAddress;
      } catch {
        dashboardAddress = 'LAN address unavailable';
        dashboardURL = '';
        if ($('hostIdentity')) $('hostIdentity').textContent = 'Installation identity unavailable';
      }
      render();
      $('logoutButton').hidden = isHostBrowser;
      if (isHostBrowser || isControllerApp) await refreshStartup();
      if (isHostBrowser) await refreshHostDevices();
      try {
        const updateStatus = await api('/api/update/status');
        renderUpdateStatus(updateStatus);
        // Startup checks are asynchronous. Recheck a small, fixed number of
        // times only while a check is actually running; no permanent polling.
        if (updateStatus.checking || updateStatus.installing) scheduleUpdateStatusRefresh(0);
      } catch { /* older builds do not expose update status */ }
    }
    catch (error) {
      if (isControllerApp && (error.status === 401 || error.status === 403)) { showControllerGate(error.message); return; }
      if (!isHostBrowser && !isControllerApp && (error.status === 401 || error.status === 403)) { showPairingGate(error.message); return; }
      toast(error.message,true); $('statusPill').classList.add('off'); $('statusPill').innerHTML='<i aria-hidden="true"></i> Disconnected';
    }
  }
  function scheduleUpdateStatusRefresh(attempt) {
    if (attempt >= 8) return;
    window.setTimeout(async () => {
      try {
        const status = await api('/api/update/status');
        renderUpdateStatus(status);
        if (status.checking || status.installing) scheduleUpdateStatusRefresh(attempt + 1);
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
    if(section==='triggers') {
      s.keyboardEnabled=$('keyboardEnabled').checked;
      s.keyboardKey=$('keyboardKey').value.trim()||'F8';
      s.mouseEnabled=$('mouseEnabled').checked;
      s.mouseButton=$('mouseButton').value;
      s.triggerScope=$('triggerScope').value;
      s.allowedApps=$('allowedApps').value.split(/\r?\n/).map(x=>x.trim()).filter(Boolean);
      s.excludedApps=$('excludedApps').value.split(/\r?\n/).map(x=>x.trim()).filter(Boolean);
      s.applicationTriggerApps=$('applicationTriggerApps').value.split(/\r?\n/).map(x=>x.trim()).filter(Boolean);
      s.applicationTriggerExcludedApps=$('applicationTriggerExcludedApps').value.split(/\r?\n/).map(x=>x.trim()).filter(Boolean);
      s.eventTriggers={...(s.eventTriggers||{})};
      const triggerIDs=['keyboard','mouse','windowsStartup','manualLaunch','userSignIn','sessionLock','sessionUnlock','sessionEnding','idle','activityResumed','applicationStart','applicationExit'];
      triggerIDs.forEach(id=>{s.eventTriggers[id]={...(s.eventTriggers[id]||{})};});
      s.eventTriggers.keyboard.enabled=s.keyboardEnabled;
      s.eventTriggers.mouse.enabled=s.mouseEnabled;
      $('eventTriggerControls').querySelectorAll('[data-event-trigger-enabled]').forEach(input=>{
        const id=input.dataset.eventTriggerEnabled;
        s.eventTriggers[id].enabled=input.checked;
      });
      s.eventTriggers.idle.thresholdSeconds=Number($('idleAfterSeconds').value);
      document.querySelectorAll('[data-trigger-override]').forEach(row=>{
        const id=row.dataset.triggerOverride;
        if(!s.eventTriggers[id])s.eventTriggers[id]={};
        const sound=row.querySelector('[data-trigger-sound]');
        const cooldown=row.querySelector('[data-trigger-cooldown]');
        if(sound)s.eventTriggers[id].sound=sound.value;
        if(cooldown)s.eventTriggers[id].cooldownSeconds=Number(cooldown.value);
      });
    }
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
  if ($('retryControllerConnection')) $('retryControllerConnection').addEventListener('click',retryControllerConnection);
  $('startupEnabled').addEventListener('change',changeStartup);
  $('retryStartupRead').addEventListener('click',refreshStartup);
  window.addEventListener('focus', () => { if (isHostBrowser || isControllerApp) refreshStartup(); });
  $('pairButton').addEventListener('click',requestPairing);
  if (isControllerApp) {
    $('controllerScan').addEventListener('click',scanControllerHosts);
    $('controllerHostList').addEventListener('click',async event=>{
      const forget=event.target.closest('[data-controller-forget]');
      if(forget){
        const id=forget.dataset.controllerForget;
        if(!window.confirm('Forget this host from this Villain installation? This removes the saved local credential only. It does not revoke this controller on the Victim host. Use Log out while connected, or revoke this device from the Victim Devices page.'))return;
        forget.disabled=true;
        try{
          await api('/api/local/forget',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({id})});
          $('controllerSelected').hidden=true;
          $('controllerPairVerify').hidden=true;
          await scanControllerHosts();
          toast('Saved host forgotten from this Villain installation. Any host-side approval remains until revoked on Victim.');
        }catch(error){
          forget.disabled=false;
          toast(error.message,true);
        }
        return;
      }
      const button=event.target.closest('[data-controller-select]');
      if(button)selectControllerHost(button.dataset.controllerSelect);
    });
    $('controllerPairStart').addEventListener('click',startControllerPairing);
    $('controllerPairConfirm').addEventListener('click',confirmControllerPairing);
    $('controllerPairCancel').addEventListener('click',cancelControllerPairing);
  }
  $('disconnectButton').addEventListener('click',async()=>{
    if(!confirmDiscardCurrentSettings())return;
    const button=$('disconnectButton');
    button.disabled=true;
    try{
      stopControllerStatusRefresh();
      await api('/api/local/disconnect',{method:'POST',headers:{'Content-Type':'application/json'},body:'{}'});
      $('appShell').hidden=true;
      $('controllerGate').hidden=false;
      $('controllerSelected').hidden=true;
      $('controllerPairVerify').hidden=true;
      $('controllerPairStart').disabled=true;
      $('controllerPairConfirm').disabled=false;
      $('controllerStatus').textContent='Disconnected. Your saved pairing remains on this computer.';
      await scanControllerHosts();
    }catch(error){toast(error.message,true);}
    finally{button.disabled=false;}
  });
  $('logoutButton').addEventListener('click',async()=>{if(!confirmDiscardCurrentSettings())return;try{await api('/api/logout',{method:'POST'});$('logoutButton').hidden=true;if(isControllerApp){showControllerGate('This Villain installation has been signed out. Select the host and pair again to reconnect.');$('controllerSelected').hidden=true;$('controllerPairVerify').hidden=true;await scanControllerHosts();}else{showPairingGate('This browser has been signed out. Pair it again to regain access.');}}catch(error){toast(error.message,true);}});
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
  $('refreshDevices').addEventListener('click',refreshHostDevices);
  $('pendingPairings').addEventListener('click',async event=>{const approve=event.target.closest('[data-approve-pair]');const deny=event.target.closest('[data-deny-pair]');if(!approve&&!deny)return;const requestId=(approve||deny).dataset.approvePair||(approve||deny).dataset.denyPair;const route=approve?'/api/host/pairings/approve':'/api/host/pairings/deny';try{await api(route,{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({requestId})});await refreshHostDevices();toast(approve?'Device approved.':'Pairing request cancelled or denied.');}catch(error){toast(error.message,true);}});
  $('controllerList').addEventListener('click',async event=>{
    const button=event.target.closest('[data-revoke-controller]');
    if(!button)return;
    const deviceName=button.closest('.device-row')?.querySelector('.device-copy b')?.textContent?.trim()||'this device';
    if(!window.confirm(`Revoke access for "${deviceName}"? This ends its current remote session immediately. The device must send a new pairing request and be approved again before reconnecting.`))return;
    try{
      await api('/api/host/devices/revoke',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({controllerId:button.dataset.revokeController})});
      await refreshHostDevices();
      toast('Device access revoked.');
    }catch(error){toast(error.message,true);}
  });
  $('revokeAllDevices').addEventListener('click',async()=>{
    const button=$('revokeAllDevices');
    if(button.disabled)return;
    const controllerCount=document.querySelectorAll('#controllerList [data-revoke-controller]').length;
    const pendingCount=document.querySelectorAll('#pendingPairings .device-row').length;
    const pendingSummary=pendingCount>0?`${pendingCount} pending pairing request(s) will also be cancelled.`:'Any pending pairing requests will also be cancelled.';
    if(!window.confirm(`Revoke all ${controllerCount} paired device(s)? Every current remote session will stop immediately. ${pendingSummary} Each controller must pair and be approved again before reconnecting. This cannot be undone.`))return;
    button.disabled=true;
    button.textContent='Revoking…';
    try{
      await api('/api/host/devices/revoke-all',{method:'POST',headers:{'Content-Type':'application/json'},body:'{}'});
      await refreshHostDevices();
      toast('All remote devices have been revoked.');
    }catch(error){button.disabled=false;button.textContent='Revoke all';toast(error.message,true);}
  });
  $('resetTrustStore').addEventListener('click',async()=>{
    const button=$('resetTrustStore');
    if(button.hidden||button.disabled)return;
    if(!window.confirm('Reset the local trust store? This permanently removes every paired controller and pending pairing request, disables remote control, and requires every controller to pair and be approved again. Use this only to recover unreadable trust data. This cannot be undone.'))return;
    button.disabled=true;
    button.textContent='Resetting…';
    try{
      await api('/api/host/reset',{method:'POST',headers:{'Content-Type':'application/json'},body:'{}'});
      await refreshHostDevices();
      toast('Trust store reset. Remote control is disabled; pair each controller again when ready.');
    }catch(error){button.disabled=false;button.textContent='Reset trust store';toast(error.message,true);}
  });
  $('copyAddress').addEventListener('click',async()=>{if(!dashboardURL)return;try{if(navigator.clipboard?.writeText){await navigator.clipboard.writeText(dashboardURL);}else{const input=document.createElement('textarea');input.value=dashboardURL;input.setAttribute('readonly','');input.className='copy-fallback-input';document.body.appendChild(input);input.select();const copied=document.execCommand('copy');input.remove();if(!copied)throw new Error('copy unavailable');}toast('Dashboard address copied.');}catch{toast('Copy failed. Use the address shown here.',true);}}); $('refreshActivity').addEventListener('click',refresh);
  $('playButton').addEventListener('click',()=>command('play'));
  $('toggleButton').addEventListener('click',()=>command(state?.enabled?'disable':'enable'));
  document.querySelectorAll('[data-action]').forEach(el=>el.addEventListener('click',()=>{const map={pause15:['pause',{minutes:15}],pause60:['pause',{minutes:60}],resume:['resume',{}]};const [action,extra]=map[el.dataset.action];command(action,extra);}));
  $('saveTriggers').addEventListener('click',()=>saveSettings('triggers')); $('saveSchedule').addEventListener('click',()=>saveSettings('schedule')); $('saveEffects').addEventListener('click',()=>saveSettings('effects')); $('saveUpdates').addEventListener('click',()=>saveSettings('updates'));
  $('eventTriggerControls').addEventListener('change',updateTriggerControlAvailability);
  $('triggerOverrides').addEventListener('change',updateTriggerControlAvailability);
  $('keyboardEnabled').addEventListener('change',updateTriggerControlAvailability);
  $('mouseEnabled').addEventListener('change',updateTriggerControlAvailability);
  $('tintOpacity').addEventListener('input',()=> $('opacityValue').textContent=`${$('tintOpacity').value}%`);
  $('soundUpload').addEventListener('change',async event=>{const file=event.target.files?.[0];if(!file)return;const form=new FormData();form.append('file',file);$('uploadStatus').textContent='Uploading…';try{await api('/api/sounds',{method:'POST',body:form});await refresh();$('uploadStatus').textContent='Upload complete. Select the new sound in the library.';toast('Sound added to this computer.');}catch(error){$('uploadStatus').textContent=error.message;toast(error.message,true);}finally{event.target.value='';}});
  $('soundList').addEventListener('click',async event=>{const preview=event.target.closest('[data-preview-sound]');const select=event.target.closest('[data-select-sound]');const del=event.target.closest('[data-delete-sound]');if(preview)await command('previewSound',{name:preview.dataset.previewSound});if(select)await command('selectSound',{name:select.dataset.selectSound});if(del){if(!confirm(`Delete ${del.dataset.deleteSound}?`))return;try{await api(`/api/sounds/${encodeURIComponent(del.dataset.deleteSound)}`,{method:'DELETE'});await refresh();toast('Sound deleted.');}catch(error){toast(error.message,true);}}});
  $('checkUpdates').addEventListener('click',async()=>{pendingUpdate=false;$('installUpdate').disabled=true;$('updateStatus').textContent='Checking the update feed…';try{const result=await api('/api/update/check',{method:'POST'});renderUpdateStatus({checked:true,result});toast(result.available?'An update is available.':'FartClock is up to date.');}catch(error){$('updateStatus').textContent=error.message;toast(error.message,true);}});
  $('installUpdate').addEventListener('click',async()=>{if(!pendingUpdate)return;if(!confirm('Download, verify and launch the update installer? FartClock will close during the update.'))return;try{const result=await api('/api/update/install',{method:'POST'});$('updateStatus').textContent=result.message;toast('Verified update installer launched.');}catch(error){pendingUpdate=false;$('installUpdate').disabled=true;$('updateStatus').textContent=error.message;toast(error.message,true);}});
  // The Villain owns this UI and connects through its local controller service.
  if (isControllerApp) {
    switchView('overview');
    bootController();
  } else {
    switchView(isHostBrowser ? 'devices' : 'overview');
    refresh();
  }
})();
