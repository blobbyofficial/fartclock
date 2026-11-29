(() => {
  'use strict';
  const repo = 'blobbyofficial/fartclock';
  const $ = (id) => document.getElementById(id);
  const installer = $('installerDownload');
  const finder = $('finderDownload');
  const setAvailable = (link, asset, label) => {
    if (!asset?.browser_download_url) return false;
    link.href = asset.browser_download_url;
    link.textContent = label;
    link.classList.remove('disabled');
    link.removeAttribute('aria-disabled');
    link.setAttribute('download', '');
    return true;
  };
  function setUnavailable(link, label) {
    link.removeAttribute('download');
    link.href = '#downloads';
    link.classList.add('disabled');
    link.setAttribute('aria-disabled', 'true');
    link.textContent = label;
  }

  async function loadRelease() {
    try {
      const response = await fetch(`https://api.github.com/repos/${repo}/releases?per_page=10`, {
        headers: { Accept: 'application/vnd.github+json' },
        cache: 'no-store'
      });
      if (!response.ok) throw new Error(`GitHub release API returned HTTP ${response.status}`);
      const releases = await response.json();
      const release = Array.isArray(releases) ? releases.find(item => !item.draft) : null;
      if (!release) {
        $('releaseState').textContent = 'Public development';
        $('releaseVersion').textContent = 'First alpha not released yet';
        setUnavailable(installer, 'Alpha installer not released yet');
        setUnavailable(finder, 'Finder not released yet');
        return;
      }

      const assets = release.assets || [];
      const app = assets.find(asset => asset.name === 'FartClock-Setup.exe');
      const finderAsset = assets.find(asset => asset.name === 'FartClock-Finder.zip') ||
        assets.find(asset => asset.name === 'FartClock-Finder.exe');
      const hasInstaller = setAvailable(installer, app, 'Download Setup.exe');
      const finderLabel = finderAsset?.name === 'FartClock-Finder.zip' ? 'Download Finder package' : 'Download Finder.exe';
      const hasFinder = setAvailable(finder, finderAsset, finderLabel);
      $('releaseState').textContent = release.prerelease ? 'Public alpha available' : 'Public release available';
      $('releaseVersion').textContent = release.tag_name || release.name || 'Latest release';
      if (!hasInstaller) setUnavailable(installer, 'Installer not attached to release');
      if (!hasFinder) setUnavailable(finder, 'Finder not attached to release');
    } catch (error) {
      $('releaseState').textContent = 'Release feed unavailable';
      $('releaseVersion').textContent = 'Check GitHub Releases or try again later';
      setUnavailable(installer, 'Downloads temporarily unavailable');
      setUnavailable(finder, 'Downloads temporarily unavailable');
      console.warn('FartClock release feed could not be loaded:', error);
    }
  }
  loadRelease();
})();
