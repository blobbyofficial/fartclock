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

  function setUnavailable(link, message) {
    link.removeAttribute('href');
    link.setAttribute('aria-disabled', 'true');
    link.classList.add('disabled');
    link.textContent = message;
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

  function setAvailable(link, asset, label, metadataId) {
    link.href = asset.browser_download_url;
    link.setAttribute('aria-disabled', 'false');
    link.classList.remove('disabled');
    link.textContent = label;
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
      const publicReleases = Array.isArray(releases) ? releases.filter((item) => item && !item.draft) : [];
      const release = publicReleases[0] || null;

      if (!release) {
        byId('releaseState').textContent = 'No public downloads available';
        byId('releaseVersion').textContent = 'The app and its packages are still being validated.';
        setReleaseContext(
          'FartClock is a host-only Windows tray utility with a local dashboard. Finder is discovery-only; remote control is not available in the first alpha. No public download release is currently available.',
          'There is no public download release yet. Development source and CI artifacts are not validated public downloads. The first alpha is host-only; Finder is discovery-only and remote control is unavailable.',
          'No public download release is available yet. The first alpha is host-only; remote control is unavailable.'
        );
        setUnavailable(installerLink, 'No public alpha available yet');
        setUnavailable(finderLink, 'No public alpha available yet');
        setUnavailable(checksumsLink, 'SHA-256 checksums are not published yet');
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
        setUnavailable(installerLink, 'Packages not ready');
        setUnavailable(finderLink, 'Packages not ready');
        setUnavailable(checksumsLink, 'Checksums not ready');
        return;
      }

      const tag = release.tag_name || release.name || 'Published release';
      const channel = release.prerelease ? 'Preview' : 'Stable';
      const validationOutstanding = release.prerelease && !publicReleases.some((item) => !item.prerelease);
      byId('releaseState').textContent = validationOutstanding
        ? 'Experimental preview — physical QA outstanding'
        : channel + ' release available';
      byId('releaseVersion').textContent = tag + ' · checksums included' +
        (validationOutstanding ? ' · physical QA outstanding' : '');
      setReleaseContext(
        validationOutstanding
          ? 'FartClock is a host-only Windows tray utility with a local dashboard. Preview releases remain experimental until a stable release is available; physical Windows and second-device QA is outstanding. Finder is discovery-only and remote control is unavailable.'
          : 'FartClock is a host-only Windows tray utility with a local dashboard. ' + tag + ' (' + channel.toLowerCase() + ') is available; Finder is discovery-only and remote control is unavailable in the first alpha.',
        validationOutstanding
          ? tag + ' is the first experimental preview alpha. Physical Windows, audio/tray/session, installer and second-device discovery QA is outstanding and must be completed before a stable release. The host-only security boundary remains in force. Verify packages with the published SHA-256 checksum file.'
          : tag + ' is available as a ' + channel.toLowerCase() + ' release. The first alpha is host-only; Finder is discovery-only and remote dashboard control is unavailable. Verify packages with the published SHA-256 checksum file.',
        validationOutstanding
          ? tag + ' experimental preview alpha — physical QA outstanding. Host-only; remote control unavailable. SHA-256 checksums are published.'
          : tag + ' ' + channel.toLowerCase() + ' release available. Host-only alpha; remote control unavailable. SHA-256 checksums are published.'
      );
      setAvailable(installerLink, installer, 'Download FartClock Setup.exe', 'installerMeta');
      setAvailable(finderLink, finder, 'Download FartClock Finder.zip', 'finderMeta');
      setAvailable(checksumsLink, checksums, 'Download SHA256SUMS.txt', null);
    } catch (error) {
      byId('releaseState').textContent = 'Release feed unavailable';
      byId('releaseVersion').textContent = 'Downloads remain disabled until the official release feed can be checked.';
      setReleaseContext(
        'FartClock is a host-only Windows tray utility with a local dashboard. Finder is discovery-only and remote control is unavailable in the first alpha. Official release availability is being verified.',
        'The official release feed could not be checked. Downloads remain disabled until the package list and checksums can be verified. Remote dashboard control is not part of the first alpha.',
        'Release information could not be verified. Downloads remain disabled. The first alpha is host-only and remote dashboard control is unavailable.'
      );
      setUnavailable(installerLink, 'Release check unavailable');
      setUnavailable(finderLink, 'Release check unavailable');
      setUnavailable(checksumsLink, 'Release check unavailable');
      console.warn('FartClock release feed could not be loaded:', error);
    }
  }

  loadRelease();
})();
