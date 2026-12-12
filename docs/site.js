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
  const checksumsLink = byId('checksumsDownload');

  function installCharacterHover(root) {
    if (!root || !root.childNodes || typeof document.createTreeWalker !== 'function') return;

    const walker = document.createTreeWalker(root, 4);
    const textNodes = [];
    while (walker.nextNode()) textNodes.push(walker.currentNode);

    const characters = [];
    for (const textNode of textNodes) {
      const fragment = document.createDocumentFragment();
      for (const glyph of Array.from(textNode.nodeValue || '')) {
        const isSpace = /\s/u.test(glyph);
        const character = document.createElement('span');
        character.className = isSpace ? 'character character-space' : 'character';
        character.dataset.hoverIndex = String(characters.length);
        character.dataset.character = glyph;
        character.textContent = glyph;
        characters.push(character);
        fragment.appendChild(character);
      }
      textNode.parentNode.replaceChild(fragment, textNode);
    }

    let activeIndex = -1;
    let activeWord = null;

    function clearEmphasis() {
      for (const character of characters) {
        character.classList.remove('weight-1', 'weight-2', 'weight-3');
      }
      activeIndex = -1;
    }

    function clearWordEmphasis() {
      if (activeWord) activeWord.classList.remove('word-hovered');
      activeWord = null;
    }

    function emphasize(index) {
      if (!Number.isInteger(index) || index < 0 || index >= characters.length) {
        clearEmphasis();
        return;
      }
      if (index === activeIndex) return;

      activeIndex = index;
      characters.forEach((character, characterIndex) => {
        const distance = Math.abs(characterIndex - index);
        const level = distance === 0 ? 3 : distance <= 2 ? 2 : distance <= 5 ? 1 : 0;
        character.classList.remove('weight-1', 'weight-2', 'weight-3');
        // Spaces stay in the sequence so they carry the hover centre,
        // but never receive visible emphasis themselves.
        if (level > 0 && !character.classList.contains('character-space')) {
          character.classList.add('weight-' + level);
        }
      });
    }

    function handlePointerPosition(event) {
      // The per-character spans are the actual event targets. Avoid elementFromPoint:
      // on narrow whitespace boxes it can resolve to an adjacent glyph.
      const hit = event.target;

      const word = hit && typeof hit.closest === 'function'
        ? hit.closest('.download-link')
        : null;

      if (word && root.contains(word)) {
        clearEmphasis();
        if (activeWord !== word) {
          clearWordEmphasis();
          activeWord = word;
          activeWord.classList.add('word-hovered');
        }
        return;
      }

      clearWordEmphasis();

      const target = hit && typeof hit.closest === 'function'
        ? hit.closest('.character')
        : null;

      if (!target || !root.contains(target)) {
        clearEmphasis();
        return;
      }

      emphasize(Number(target.dataset.hoverIndex));
    }

    root.addEventListener('pointermove', handlePointerPosition);
    root.addEventListener('pointerleave', () => {
      clearEmphasis();
      clearWordEmphasis();
    });

    root.addEventListener('focusin', (event) => {
      const word = event.target && typeof event.target.closest === 'function'
        ? event.target.closest('.download-link')
        : null;
      if (word && root.contains(word)) {
        clearEmphasis();
        clearWordEmphasis();
        activeWord = word;
        activeWord.classList.add('word-hovered');
        return;
      }
      const target = event.target && typeof event.target.closest === 'function'
        ? event.target.closest('.character')
        : null;
      const firstCharacter = !target && event.target && typeof event.target.querySelector === 'function'
        ? event.target.querySelector('.character')
        : null;
      const focusedCharacter = target || firstCharacter;
      emphasize(focusedCharacter ? Number(focusedCharacter.dataset.hoverIndex) : -1);
    });

    root.addEventListener('focusout', () => {
      clearEmphasis();
      clearWordEmphasis();
    });
  }
  // All visible text is covered, including the sentence, both download labels and the footer.
  installCharacterHover(byId('main'));
  installCharacterHover(byId('footerText'));
  installCharacterHover(byId('siteNav'));

  function setUnavailable(link) {
    link.removeAttribute('href');
    link.removeAttribute('data-release-status');
    link.removeAttribute('role');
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
    link.removeAttribute('data-release-status');
    link.setAttribute('aria-disabled', 'false');
    link.setAttribute('tabindex', '0');
    link.classList.remove('disabled');
    if (metadataId) {
      const size = formatBytes(asset.size);
      if (size) byId(metadataId).textContent += ' · ' + size;
    }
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
          'FartClock is a host-only Windows tray utility with a local dashboard. Finder is discovery-only; remote control is not available in the first alpha. No public download release is currently available.',
          'There is no public download release yet. Development source and CI artifacts are not validated public downloads. The first alpha is host-only; Finder is discovery-only and remote control is unavailable.',
          'No public download release is available yet. The first alpha is host-only; remote control is unavailable.'
        );
        setUnavailable(installerLink);
        setUnavailable(finderLink);
        setUnavailable(checksumsLink);
        return;
      }

      const assets = Array.isArray(release.assets) ? release.assets : [];
      const releaseTag = release.tag_name;
      const installer = assets.find((asset) => isOfficialAsset(asset, expectedAssets.installer, releaseTag));
      const finder = assets.find((asset) => isOfficialAsset(asset, expectedAssets.finder, releaseTag));
      const checksums = assets.find((asset) => isOfficialAsset(asset, expectedAssets.checksums, releaseTag));

      // Fail closed: do not offer half of a release or a package without its checksum list.
      if (!installer || !finder || !checksums) {
        byId('releaseState').textContent = 'Release packages are incomplete';
        byId('releaseVersion').textContent = (release.tag_name || 'A release') + ' is missing a required package or checksum.';
        setReleaseContext(
          'FartClock is a host-only Windows tray utility with a local dashboard. Finder is discovery-only and remote control is unavailable in the first alpha. A release is listed, but its packages have not all passed the website checks.',
          'A release entry exists, but the host installer, Finder ZIP and checksum file are not all present together. Downloads remain disabled until the complete release is available. The first alpha does not include remote dashboard control.',
          'A release is listed, but its packages are incomplete. Downloads remain disabled. The first alpha is host-only; remote dashboard control is unavailable.'
        );
        setUnavailable(installerLink);
        setUnavailable(finderLink);
        setUnavailable(checksumsLink);
        return;
      }

      const tag = release.tag_name || release.name || 'Published release';
      const channel = release.prerelease ? 'Preview' : 'Stable';
      byId('releaseState').textContent = channel + ' release available';
      byId('releaseVersion').textContent = tag + ' · checksums included';
      setReleaseContext(
        'FartClock is a host-only Windows tray utility with a local dashboard. ' + tag + ' (' + channel.toLowerCase() + ') is available; Finder is discovery-only and remote control is unavailable in the first alpha.',
        tag + ' is available as a ' + channel.toLowerCase() + ' release. The first alpha is host-only; Finder is discovery-only and remote dashboard control is unavailable. Verify packages with the published SHA-256 checksum file.',
        tag + ' ' + channel.toLowerCase() + ' release available. Host-only alpha; remote control unavailable. SHA-256 checksums are published.'
      );
      setAvailable(installerLink, installer, 'installerMeta');
      setAvailable(finderLink, finder, 'finderMeta');
      setAvailable(checksumsLink, checksums, null);
    } catch (error) {
      byId('releaseState').textContent = 'Release feed unavailable';
      byId('releaseVersion').textContent = 'Downloads remain disabled until the official release feed can be checked.';
      setReleaseContext(
        'FartClock is a host-only Windows tray utility with a local dashboard. Finder is discovery-only and remote control is unavailable in the first alpha. Official release availability is being verified.',
        'The official release feed could not be checked. Downloads remain disabled until the package list and checksums can be verified. Remote dashboard control is not part of the first alpha.',
        'Release information could not be verified. Downloads remain disabled. The first alpha is host-only and remote dashboard control is unavailable.'
      );
      setUnavailable(installerLink);
      setUnavailable(finderLink);
      setUnavailable(checksumsLink);
      console.warn('FartClock release feed could not be loaded:', error);
    }
  }

  loadRelease();
})();