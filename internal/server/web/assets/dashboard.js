(() => {
  'use strict';
  const $ = (id) => document.getElementById(id);
  const toastEl = $('toast');
  let state = null;
  let pendingUpdate = false;
  let dashboardAddress = 'discovering…';
  let dashboardURL = '';
  let toastTimer = null;
  const views = ['overview','triggers','schedule','sounds','effects','updates','activity'];
  const pageNames = {overview:'Overview',triggers:'Triggers',schedule:'Schedule',sounds:'Sound library',effects:'Screen & audio',updates:'Updates',activity:'Activity'};

  function toast(message, error=false) {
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
    if (!response.ok) throw new Error(data.error || `Request failed (${response.status})`);
    return data;
  }
  function switchView(name) {
    if (!views.includes(name)) return;
    document.querySelectorAll('.view').forEach(el => el.classList.toggle('active', el.id === `view-${name}`));
    document.querySelectorAll('.nav-item').forEach(el => el.classList.toggle('active', el.dataset.view === name));
    $('pageTitle').textContent = pageNames[name];
    if (name === 'activity') renderEvents('allEvents', state?.events || []);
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
    if (!events?.length) { el.innerHTML = '<div class="empty-state">Nothing has happened yet. Suspiciously peaceful.</div>'; return; }
    el.innerHTML = events.slice().reverse().map(event => `<div class="event-row"><span class="event-time">${fmtTime(event.at)}</span><span class="event-kind">${esc(event.kind)}</span><span class="event-message">${esc(event.message)}</span></div>`).join('');
  }
  function renderSounds(sounds) {
    $('soundCount').textContent = `${sounds.length} sound${sounds.length===1?'':'s'}`;
    const list = $('soundList');
    if (!sounds.length) { list.innerHTML = '<div class="empty-state">No WAV sounds found. Upload one to get started.</div>'; return; }
    list.innerHTML = sounds.map(sound => {
      const selected = sound.name === state.settings.currentSound;
      return `<div class="sound-row"><span class="sound-symbol">♫</span><div class="sound-meta"><b>${esc(sound.name)}</b><small>${(sound.size/1024).toFixed(1)} KB${selected?' · Currently selected':''}</small></div><div class="sound-actions"><button class="mini-button" data-preview-sound="${esc(sound.name)}" title="Preview sound">▶</button><button class="mini-button ${selected?'selected':''}" data-select-sound="${esc(sound.name)}">${selected?'Selected':'Use'}</button>${sound.name.toLowerCase()!=='default.wav'?`<button class="mini-button" data-delete-sound="${esc(sound.name)}" title="Delete sound">×</button>`:''}</div></div>`;
    }).join('');
  }
  function applySettings(s) {
    $('keyboardEnabled').checked=s.keyboardEnabled; $('keyboardKey').value=s.keyboardKey;
    $('mouseEnabled').checked=s.mouseEnabled; $('mouseButton').value=s.mouseButton; $('triggerScope').value=s.triggerScope || 'global';
    $('allowedApps').value=(s.allowedApps||[]).join('\n'); $('excludedApps').value=(s.excludedApps||[]).join('\n');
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
  function render() {
    if (!state) return;
    $('versionText').textContent=`v${state.version}`; $('installedVersion').textContent=`v${state.version}`;
    $('statusPill').classList.toggle('off',!state.enabled);
    $('statusPill').innerHTML=`<i></i>${state.enabled?'Farting enabled':'Farting disabled'}`;
    $('heroStatus').textContent=state.enabled?'Farting enabled':'Farting disabled';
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
    if (!status.checked) { $('checkUpdates').disabled=false; return; }
    $('checkUpdates').disabled=false;
    const result=status.result || {};
    pendingUpdate=!!result.available;
    $('installUpdate').disabled=!pendingUpdate;
    $('updateStatus').textContent=result.available?`Version ${result.latest} is available. ${result.notes||''}`:`You're up to date (${result.current||state?.version||''}).`;
  }
  async function refresh() {
    try {
      state=await api('/api/state');
      try {
        const connection = await api('/api/connect');
        dashboardAddress = connection.url ? connection.url.replace(/^https?:\/\//, '') : (connection.hostname || 'LAN address unavailable');
        dashboardURL = connection.url || '';
      } catch { dashboardAddress = 'LAN address unavailable'; dashboardURL = ''; }
      render();
      try {
        const updateStatus = await api('/api/update/status');
        renderUpdateStatus(updateStatus);
        // Startup checks are asynchronous. Recheck a small, fixed number of
        // times only while a check is actually running; no permanent polling.
        if (updateStatus.checking || updateStatus.installing) scheduleUpdateStatusRefresh(0);
      } catch { /* older builds do not expose update status */ }
    }
    catch (error) { toast(error.message,true); $('statusPill').classList.add('off'); $('statusPill').innerHTML='<i></i> Disconnected'; }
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
    try { const result=await api('/api/command',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({action,...extra})}); if(result.state)state=result.state; render(); toast('Command sent.'); }
    catch(error){toast(error.message,true);}
  }
  function collectSettings(section) {
    const s={...state.settings};
    if(section==='triggers') { s.keyboardEnabled=$('keyboardEnabled').checked; s.keyboardKey=$('keyboardKey').value.trim()||'F8'; s.mouseEnabled=$('mouseEnabled').checked; s.mouseButton=$('mouseButton').value; s.triggerScope=$('triggerScope').value; s.allowedApps=$('allowedApps').value.split(/\r?\n/).map(x=>x.trim()).filter(Boolean); s.excludedApps=$('excludedApps').value.split(/\r?\n/).map(x=>x.trim()).filter(Boolean); }
    if(section==='schedule') { s.hourlyEnabled=$('hourlyEnabled').checked; s.intervalMilliseconds=readDuration('intervalValue','intervalUnit'); s.randomInterval=$('randomInterval').checked; s.intervalMinMilliseconds=readDuration('intervalMinValue','intervalMinUnit'); s.intervalMaxMilliseconds=readDuration('intervalMaxValue','intervalMaxUnit'); s.maxPerHour=Number($('maxPerHour').value); s.cooldownSeconds=Number($('cooldownSeconds').value); s.quietHoursEnabled=$('quietHoursEnabled').checked; s.quietStart=$('quietStart').value; s.quietEnd=$('quietEnd').value; }
    if(section==='effects') { s.tintEnabled=$('tintEnabled').checked; s.tintColour=$('tintColour').value; s.tintOpacity=Number($('tintOpacity').value); s.tintFadeInMs=Number($('tintFadeIn').value); s.tintFadeOutMs=Number($('tintFadeOut').value); s.tintMonitor=$('tintMonitor').value; s.volumeProtection=$('volumeProtection').checked; }
    if(section==='updates') { s.updateMode=$('updateMode').value; s.updateChannel=$('updateChannel').value; }
    return s;
  }
  async function saveSettings(section) {
    try { const s=collectSettings(section); const result=await api('/api/settings',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({settings:s})}); state.settings=result.settings; render(); toast('Settings saved on this computer.'); }
    catch(error){toast(error.message,true);}
  }
  document.querySelectorAll('.nav-item').forEach(el=>el.addEventListener('click',()=>switchView(el.dataset.view)));
  document.querySelectorAll('[data-view-link]').forEach(el=>el.addEventListener('click',()=>switchView(el.dataset.viewLink)));
  $('refreshBtn').addEventListener('click',refresh);
  $('copyAddress').addEventListener('click',async()=>{if(!dashboardURL)return;try{if(navigator.clipboard?.writeText){await navigator.clipboard.writeText(dashboardURL);}else{const input=document.createElement('textarea');input.value=dashboardURL;input.setAttribute('readonly','');input.style.position='fixed';input.style.opacity='0';document.body.appendChild(input);input.select();const copied=document.execCommand('copy');input.remove();if(!copied)throw new Error('copy unavailable');}toast('Dashboard address copied.');}catch{toast('Copy failed. Use the address shown here.',true);}}); $('refreshActivity').addEventListener('click',refresh);
  $('playButton').addEventListener('click',()=>command('play'));
  $('toggleButton').addEventListener('click',()=>command(state?.enabled?'disable':'enable'));
  document.querySelectorAll('[data-action]').forEach(el=>el.addEventListener('click',()=>{const map={pause15:['pause',{minutes:15}],pause60:['pause',{minutes:60}],resume:['resume',{}]};const [action,extra]=map[el.dataset.action];command(action,extra);}));
  $('saveTriggers').addEventListener('click',()=>saveSettings('triggers')); $('saveSchedule').addEventListener('click',()=>saveSettings('schedule')); $('saveEffects').addEventListener('click',()=>saveSettings('effects')); $('saveUpdates').addEventListener('click',()=>saveSettings('updates'));
  $('tintOpacity').addEventListener('input',()=> $('opacityValue').textContent=`${$('tintOpacity').value}%`);
  $('soundUpload').addEventListener('change',async event=>{const file=event.target.files?.[0];if(!file)return;const form=new FormData();form.append('file',file);$('uploadStatus').textContent='Uploading…';try{await api('/api/sounds',{method:'POST',body:form});await refresh();$('uploadStatus').textContent='Upload complete. Select the new sound in the library.';toast('Sound added to this computer.');}catch(error){$('uploadStatus').textContent=error.message;toast(error.message,true);}finally{event.target.value='';}});
  $('soundList').addEventListener('click',async event=>{const preview=event.target.closest('[data-preview-sound]');const select=event.target.closest('[data-select-sound]');const del=event.target.closest('[data-delete-sound]');if(preview)await command('previewSound',{name:preview.dataset.previewSound});if(select)await command('selectSound',{name:select.dataset.selectSound});if(del){if(!confirm(`Delete ${del.dataset.deleteSound}?`))return;try{await api(`/api/sounds/${encodeURIComponent(del.dataset.deleteSound)}`,{method:'DELETE'});await refresh();toast('Sound deleted.');}catch(error){toast(error.message,true);}}});
  $('checkUpdates').addEventListener('click',async()=>{pendingUpdate=false;$('installUpdate').disabled=true;$('updateStatus').textContent='Checking the update feed…';try{const result=await api('/api/update/check',{method:'POST'});renderUpdateStatus({checked:true,result});toast(result.available?'An update is available.':'FartClock is up to date.');}catch(error){$('updateStatus').textContent=error.message;toast(error.message,true);}});
  $('installUpdate').addEventListener('click',async()=>{if(!pendingUpdate)return;if(!confirm('Download, verify and launch the update installer? FartClock will close during the update.'))return;try{const result=await api('/api/update/install',{method:'POST'});$('updateStatus').textContent=result.message;toast('Verified update installer launched.');}catch(error){pendingUpdate=false;$('installUpdate').disabled=true;$('updateStatus').textContent=error.message;toast(error.message,true);}});
  refresh();
})();
