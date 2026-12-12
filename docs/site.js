(() => {
  'use strict';

  const repository = 'blobbyofficial/fartclock';
  const expectedAssets = {
    installer: 'FartClock-Setup.exe',
    finder: 'FartClock-Finder.zip',
    checksums: 'SHA256SUMS.txt'
  };

  const byId = (id) => document.getElementById(id);
  const installerLink = byId('installerDownload');
  const finderLink = byId('finderDownload');

  function setUnavailable(link, message) {
    link.removeAttribute('href');
    link.setAttribute('aria-disabled', 'true');
    link.setAttribute('tabindex', '-1');
    link.classList.add('disabled');
  }

  function setReleaseContext(description, faq, footer) {
    byId('pageDescription').content = description;
    byId('socialDescription').content = description;
    byId('releaseFaqAnswer').textContent = faq;
    byId('footerReleaseState').textContent = footer;
  }

  function formatBytes(bytes) {
    if (!Number.isFinite(bytes) || bytes <= 0) return '';
    const units = ['B', 'KB', 'MB', 'GB'];
    let value = bytes;
    let unit = 0;
    while (value >= 1024 && unit < units.length - 1) {
      value /= 1024;
      unit += 1;
    }
    return value.toFixed(unit === 0 ? 0 : 1) + ' ' + units[unit];
  }

  function isOfficialAsset(asset, expectedName, releaseTag) {
    if (!asset || asset.name !== expectedName || typeof asset.browser_download_url !== 'string' ||
        typeof releaseTag !== 'string' || !releaseTag.startsWith('v')) return false;
    try {
      const url = new URL(asset.browser_download_url);
      const expectedPath = '/' + repository + '/releases/download/' + encodeURIComponent(releaseTag) + '/' + expectedName;
      return url.protocol === 'https:' &&
        url.hostname === 'github.com' &&
        url.port === '' &&
        url.username === '' &&
        url.password === '' &&
        url.search === '' &&
        url.hash === '' &&
        url.pathname === expectedPath;
    } catch {
      return false;
    }
  }

  function setAvailable(link, asset, metadataId) {
    link.href = asset.browser_download_url;
    link.setAttribute('aria-disabled', 'false');
    link.removeAttribute('tabindex');
    link.classList.remove('disabled');
    const size = formatBytes(asset.size);
    if (size && metadataId) byId(metadataId).textContent += ' · ' + size;
  }

  async function loadRelease() {
    try {
      const response = await fetch('https://api.github.com/repos/' + repository + '/releases?per_page=10', {
        headers: { Accept: 'application/vnd.github+json' }
      });
      if (!response.ok) throw new Error('GitHub release feed returned HTTP ' + response.status);

      const releases = await response.json();
      const release = Array.isArray(releases) ? releases.find((item) => item && !item.draft) : null;

      if (!release) {
        byId('releaseState').textContent = 'No public downloads available';
        byId('releaseVersion').textContent = 'The app and its packages are still being validated.';
        setReleaseContext(
          'FartClock is a Windows tray utility with a local dashboard. No public download release is currently available.',
          'There is no public download release yet. Development source and CI artifacts are not validated public downloads. The first alpha is host-only; Finder is discovery-only and remote control is unavailable.',
          'No public download release is available yet. The first alpha is host-only; remote control is unavailable.'
        );
        setUnavailable(installerLink, 'No public alpha available yet');
        setUnavailable(finderLink, 'No public alpha available yet');
        return;
      }

      const assets = Array.isArray(release.assets) ? release.assets : [];
      const releaseTag = release.tag_name;
      const installer = assets.find((asset) => isOfficialAsset(asset, expectedAssets.installer, releaseTag));
      const finder = assets.find((asset) => isOfficialAsset(asset, expectedAssets.finder, releaseTag));
      const checksums = assets.find((asset) => isOfficialAsset(asset, expectedAssets.checksums, releaseTag));

      // Fail closed: neither download activates unless both packages and their checksum list exist.
      if (!installer || !finder || !checksums) {
        byId('releaseState').textContent = 'Release packages are incomplete';
        byId('releaseVersion').textContent = (release.tag_name || 'A release') + ' is missing a required package or checksum.';
        setReleaseContext(
          'FartClock is a Windows tray utility. A release is listed, but its packages have not all passed the website checks. The first alpha is host-only; Finder is discovery-only and remote control is unavailable.',
          'A release entry exists, but the host installer, Finder ZIP and checksum file are not all present together. Downloads remain disabled until the complete release is available. The first alpha is host-only; Finder is discovery-only and remote dashboard control is unavailable.',
          'A release is listed, but its packages are incomplete. Downloads remain disabled. The first alpha is host-only; remote dashboard control is unavailable.'
        );
        setUnavailable(installerLink, 'Packages not ready');
        setUnavailable(finderLink, 'Packages not ready');
        return;
      }

      const tag = release.tag_name || release.name || 'Published release';
      const channel = release.prerelease ? 'Preview' : 'Stable';
      byId('releaseState').textContent = channel + ' release available';
      byId('releaseVersion').textContent = tag + ' · checksums included';
      setReleaseContext(
        'FartClock is a Windows tray utility with a local dashboard. ' + tag + ' (' + channel.toLowerCase() + ') is available; Finder is discovery-only and remote control is unavailable in the first alpha.',
        tag + ' is available as a ' + channel.toLowerCase() + ' release. The first alpha is host-only; Finder is discovery-only and remote dashboard control is unavailable. Verify packages with the published SHA-256 checksum file.',
        tag + ' ' + channel.toLowerCase() + ' release available. Host-only alpha; remote control unavailable. SHA-256 checksums are published.'
      );
      setAvailable(installerLink, installer, 'installerMeta');
      setAvailable(finderLink, finder, 'finderMeta');
    } catch (error) {
      byId('releaseState').textContent = 'Release feed unavailable';
      byId('releaseVersion').textContent = 'Downloads remain disabled until the official release feed can be checked.';
      setReleaseContext(
        'FartClock is a Windows tray utility. Official release availability is being verified. The first alpha is host-only; Finder is discovery-only and remote control is unavailable.',
        'The official release feed could not be checked. Downloads remain disabled until the package list and checksums can be verified. The first alpha is host-only; Finder is discovery-only and remote dashboard control is unavailable.',
        'Release information could not be verified. Downloads remain disabled. The first alpha is host-only and remote dashboard control is unavailable.'
      );
      setUnavailable(installerLink, 'Release check unavailable');
      setUnavailable(finderLink, 'Release check unavailable');
      console.warn('FartClock release feed could not be loaded:', error);
    }
  }

  function enableMagneticText(container) {
    if (!container || typeof document.createTreeWalker !== 'function') return;

    const walker = document.createTreeWalker(container, 4);
    const textNodes = [];
    while (walker.nextNode()) {
      if (walker.currentNode.nodeValue) textNodes.push(walker.currentNode);
    }

    for (const node of textNodes) {
      const fragment = document.createDocumentFragment();
      for (const character of Array.from(node.nodeValue)) {
        const glyph = document.createElement('span');
        glyph.className = 'glyph';
        glyph.textContent = character;
        fragment.append(glyph);
      }
      node.parentNode.replaceChild(fragment, node);
    }

    const glyphs = Array.from(container.querySelectorAll('.glyph'));
    if (glyphs.length === 0) return;

    const indexes = new Map(glyphs.map((glyph, index) => [glyph, index]));
    let pointerIndex = -1;
    let focusIndex = -1;
    let appliedIndex = -2;

    function applyWeightProfile() {
      const activeIndex = pointerIndex >= 0 ? pointerIndex : focusIndex;
      if (activeIndex === appliedIndex) return;
      appliedIndex = activeIndex;

      glyphs.forEach((glyph, index) => {
        const distance = Math.abs(index - activeIndex);
        const weight = activeIndex < 0 ? 400 :
          distance === 0 ? 700 :
          distance <= 2 ? 600 :
          distance <= 5 ? 500 : 400;
        glyph.style.fontWeight = String(weight);
      });
    }

    function nearestGlyphIndex(x, y) {
      let nearestIndex = -1;
      let nearestDistance = Number.POSITIVE_INFINITY;

      glyphs.forEach((glyph, index) => {
        const rect = glyph.getBoundingClientRect();
        const dx = x < rect.left ? rect.left - x : x > rect.right ? x - rect.right : 0;
        const dy = y < rect.top ? rect.top - y : y > rect.bottom ? y - rect.bottom : 0;
        const distance = dx * dx + dy * dy;
        if (distance < nearestDistance) {
          nearestDistance = distance;
          nearestIndex = index;
        }
      });

      return nearestIndex;
    }

    container.addEventListener('pointermove', (event) => {
      const target = document.elementFromPoint(event.clientX, event.clientY);
      const glyph = target && target.closest ? target.closest('.glyph') : null;
      const directIndex = indexes.get(glyph);
      pointerIndex = Number.isInteger(directIndex) ? directIndex :
        nearestGlyphIndex(event.clientX, event.clientY);
      applyWeightProfile();
    });

    container.addEventListener('pointerleave', () => {
      pointerIndex = -1;
      applyWeightProfile();
    });

    container.addEventListener('focusin', (event) => {
      const link = event.target.closest ? event.target.closest('a') : null;
      if (!link) return;
      const linkIndexes = glyphs
        .map((glyph, index) => link.contains(glyph) ? index : -1)
        .filter((index) => index >= 0);
      if (linkIndexes.length) {
        focusIndex = Math.round((linkIndexes[0] + linkIndexes[linkIndexes.length - 1]) / 2);
        applyWeightProfile();
      }
    });

    container.addEventListener('focusout', (event) => {
      if (container.contains(event.relatedTarget)) return;
      focusIndex = -1;
      applyWeightProfile();
    });
  }

  if (typeof document.querySelectorAll === 'function') {
    document.querySelectorAll('.magnetic-text').forEach(enableMagneticText);
  }

  loadRelease();
})();
