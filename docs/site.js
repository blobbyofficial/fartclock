(() => {
  'use strict';

  const repository = 'blobbyofficial/fartclock';
  const expectedAssets = {
    installer: 'FartClock-Setup.exe',
    villain: 'FartClock-Villain.zip',
    legacyFinder: 'FartClock-Finder.zip',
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

  function setUnavailable(link, reason = 'This download is unavailable.') {
    link.removeAttribute('href');
    link.removeAttribute('data-release-status');
    link.removeAttribute('role');
    link.setAttribute('aria-label', reason);
    link.setAttribute('title', reason);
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

  function setPreviewNotice(outstanding, tag = '') {
    const notice = byId('previewNotice');
    if (notice) {
      notice.hidden = !outstanding;
      if (outstanding) {
        notice.textContent = 'Experimental preview ' + tag +
          ' — physical Windows, audio/tray/session, installer and second-device QA remain outstanding. This is not a validated release.';
      }
    }

    const suffix = outstanding
      ? ' Experimental preview ' + tag + '; physical QA outstanding. This is not a validated release.'
      : '';
    installerLink.setAttribute('aria-label', 'Download the FartClock host application, victim.' + suffix);
    finderLink.setAttribute('aria-label', 'Download the FartClock control panel, villain.' + suffix);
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
      const metadata = byId(metadataId);
      const size = formatBytes(asset.size);
      if (size) metadata.textContent += ' · ' + size;
      const details = metadata.textContent.trim();
      if (details) {
        const label = link.getAttribute('aria-label') || link.textContent.trim();
        link.setAttribute('aria-label', label + '. ' + details + '.');
        link.title = details;
      }
    }
  }

  async function loadRelease() {
    try {
      const response = await fetch('https://api.github.com/repos/' + repository + '/releases?per_page=100', {
        headers: { Accept: 'application/vnd.github+json' }
      });
      if (!response.ok) throw new Error('GitHub release feed returned HTTP ' + response.status);

      const releases = await response.json();
      const publicReleases = Array.isArray(releases)
        ? releases.filter((item) => item && !item.draft)
        : [];
      const release = publicReleases[0] || null;

      if (!release) {
        setPreviewNotice(false);
        byId('releaseState').textContent = 'No public downloads available';
        byId('releaseVersion').textContent = 'The app and its packages are still being validated.';
        setReleaseContext(
          'FartClock has a Windows host app and a separate Villain controller app. Villain connects through certificate-pinned HTTPS; the host owner must enable remote control, compare the pairing code and approve each device. No public download release is currently available.',
          'There is no public download release yet. Development source and CI artifacts are not validated public downloads. Villain is a standalone Windows controller; each connection requires a trusted host certificate, a matching verification code and explicit approval on the host.',
          'No public download release is available yet. The host dashboard remains local to the host computer; Villain provides the separate controller interface.'
        );
        setUnavailable(installerLink, 'No public alpha available yet');
        setUnavailable(finderLink, 'No public alpha available yet');
        setUnavailable(checksumsLink, 'SHA-256 checksums are not published yet');
        return;
      }

      const tag = release.tag_name || release.name || 'Published release';
      const channel = release.prerelease ? 'Preview' : 'Stable';
      const validationOutstanding = release.prerelease &&
        !publicReleases.some((item) => !item.prerelease);
      setPreviewNotice(validationOutstanding, tag);

      const assets = Array.isArray(release.assets) ? release.assets : [];
      const releaseTag = release.tag_name;
      const installer = assets.find((asset) => isOfficialAsset(asset, expectedAssets.installer, releaseTag));
      const villain = assets.find((asset) => isOfficialAsset(asset, expectedAssets.villain, releaseTag));
      const legacyFinder = assets.find((asset) => isOfficialAsset(asset, expectedAssets.legacyFinder, releaseTag));
      const checksums = assets.find((asset) => isOfficialAsset(asset, expectedAssets.checksums, releaseTag));

      // Alpha.1 predates the standalone Villain app. Its Finder ZIP is discovery-only,
      // so never present that legacy utility as the Villain controller. This exception
      // is pinned to the exact published tag and validates all three real assets.
      const legacyHostOnlyPreview = releaseTag === 'v0.1.0-alpha.1' &&
        release.prerelease === true && !!installer && !!legacyFinder && !!checksums && !villain;
      if (legacyHostOnlyPreview) {
        byId('releaseState').textContent = 'Experimental host-only preview — Villain unavailable';
        byId('releaseVersion').textContent = tag + ' · Preview · host-only · physical QA outstanding';
        const notice = byId('previewNotice');
        if (notice) {
          notice.hidden = false;
          notice.textContent = tag + ' is an experimental host-only preview. The Victim installer is available; Villain is not included. Physical QA remains outstanding.';
        }
        setReleaseContext(
          'FartClock ' + tag + ' is an experimental, host-only Windows preview. The Victim host installer is available. The legacy Finder is discovery-only and is not the Villain controller. This release does not include Villain, secure controller pairing or remote control.',
          tag + ' is the experimental host-only preview. The Victim installer is included. The legacy Finder is discovery-only and is not the Villain controller. The separate Villain controller, secure pairing and remote control are not part of this release. Physical Windows, audio/tray/session and installer QA remains outstanding. Verify the installer using the published SHA-256 checksums.',
          tag + ' experimental host-only preview — Victim installer available; Villain is not included.'
        );
        setAvailable(installerLink, installer, 'installerMeta');
        setUnavailable(
          finderLink,
          'The Villain controller is not included in ' + tag + '. The legacy Finder ZIP is discovery-only and is not a remote controller.'
        );
        setAvailable(checksumsLink, checksums, null);
        return;
      }

      // Fail closed: newer and stable releases must contain both official packages and checksums.
      if (!installer || !villain || !checksums) {
        byId('releaseState').textContent = 'Release packages are incomplete';
        byId('releaseVersion').textContent = tag + ' is missing a required package or checksum.' +
          (validationOutstanding ? ' Experimental preview; physical QA outstanding.' : '');
        setReleaseContext(
          validationOutstanding
            ? 'This experimental preview has incomplete packages and has not completed physical Windows or second-device QA. Villain is a standalone Windows controller that requires certificate-pinned HTTPS, a matching pairing code and host approval.'
            : 'FartClock includes a local host dashboard. Villain is a standalone Windows controller. Villain uses certificate-pinned HTTPS and explicit host approval. A release is listed, but its packages have not all passed the website checks.',
          validationOutstanding
            ? tag + ' is an experimental preview with incomplete packages. Downloads remain disabled until all required package assets and the checksum file are present. Physical Windows, audio/tray/session, installer and second-device discovery QA remains outstanding and must be completed before stable release. The host dashboard stays local; the Villain is a standalone controller. Verify all package hashes before installation.'
            : 'A release entry exists, but the host installer, Villain ZIP and checksum file are not all present together. Downloads remain disabled until the complete release is available.',
          validationOutstanding
            ? tag + ' experimental preview — packages are incomplete; physical QA outstanding.'
            : 'A release is listed, but its packages are incomplete. Downloads remain disabled. The host dashboard stays local; Villain requires a trusted HTTPS identity and explicit host approval.'
        );
        setUnavailable(installerLink, 'Packages not ready');
        setUnavailable(finderLink, 'Packages not ready');
        setUnavailable(checksumsLink, 'Checksums not ready');
        return;
      }

      byId('releaseState').textContent = validationOutstanding
        ? 'Experimental preview — physical QA outstanding'
        : channel + ' release available';
      byId('releaseVersion').textContent = tag + ' · checksums included' +
        (validationOutstanding ? ' · physical QA outstanding' : '');
      setReleaseContext(
        validationOutstanding
          ? 'FartClock includes a local host app. Villain is a standalone Windows controller. ' + tag + ' is an experimental preview; physical Windows and second-device QA is outstanding until a stable release is available. Villain requires certificate-pinned HTTPS and explicit host approval.'
          : 'FartClock includes a local host app. The host dashboard stays local; Villain is a standalone Windows controller. ' + tag + ' (' + channel.toLowerCase() + ') is available; Villain requires certificate-pinned HTTPS and explicit host approval.',
        validationOutstanding
          ? tag + ' is an experimental preview. Physical Windows, audio/tray/session, installer and second-device discovery QA is outstanding and must be completed before a stable release. The host dashboard stays local; Villain requires a trusted HTTPS identity and explicit host approval. Verify packages with the published SHA-256 checksum file.'
          : tag + ' is available as a ' + channel.toLowerCase() + ' release. The host dashboard stays local; Villain is a standalone Windows controller that requires a trusted HTTPS identity and explicit host approval. Verify packages with the published SHA-256 checksum file.',
        validationOutstanding
          ? tag + ' experimental preview — physical QA outstanding. Villain controller requires host approval. SHA-256 checksums are published.'
          : tag + ' ' + channel.toLowerCase() + ' release available. Separate Villain controller; host approval required. SHA-256 checksums are published.'
      );
      setAvailable(installerLink, installer, 'installerMeta');
      setAvailable(finderLink, villain, 'finderMeta');
      setAvailable(checksumsLink, checksums, null);
    } catch (error) {
      setPreviewNotice(false);
      byId('releaseState').textContent = 'Release feed unavailable';
      byId('releaseVersion').textContent = 'Downloads remain disabled until the official release feed can be checked.';
      setReleaseContext(
        'FartClock includes a local host app. Villain is a standalone Windows controller. Villain uses certificate-pinned HTTPS and explicit host approval. Official release availability is being verified.',
        'The official release feed could not be checked. Downloads remain disabled until the package list and checksums can be verified. The host dashboard remains local; Villain requires host-approved, certificate-pinned HTTPS.',
        'Release information could not be verified. Downloads remain disabled. Villain is a separate controller app and every connection requires explicit host approval.'
      );
      setUnavailable(installerLink, 'Release check unavailable');
      setUnavailable(finderLink, 'Release check unavailable');
      setUnavailable(checksumsLink, 'Release check unavailable');
      console.warn('FartClock release feed could not be loaded:', error);
    }
  }

  loadRelease();
})();
