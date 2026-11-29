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
  async function loadRelease() {
    try {
      const response = await fetch(`https://api.github.com/repos/${repo}/releases?per_page=10`, {
        headers: { Accept: 'application/vnd.github+json' },
        cache: 'no-store'
      });
      if (!response.ok) throw new Error('Release feed unavailable');
      const releases = await response.json();
      const release = Array.isArray(releases) ? releases.find(item => !item.draft) : null;
      if (!release) throw new Error('No published release');
      const assets = release.assets || [];
      const app = assets.find(asset => asset.name === 'FartClock-Setup.exe');
      const finderAsset = assets.find(asset => asset.name === 'FartClock-Finder.zip') ||
        assets.find(asset => asset.name === 'FartClock-Finder.exe');
      const hasInstaller = setAvailable(installer, app, 'Download Setup.exe');
      const finderLabel = finderAsset?.name === 'FartClock-Finder.zip' ? 'Download Finder package' : 'Download Finder.exe';
      const hasFinder = setAvailable(finder, finderAsset, finderLabel);
      $('releaseState').textContent = release.prerelease ? 'Public alpha available' : 'Public release available';
      $('releaseVersion').textContent = release.tag_name || release.name || 'Latest release';
      if (!hasInstaller) installer.textContent = 'Installer not attached to release';
      if (!hasFinder) finder.textContent = 'Finder not attached to release';
    } catch {
      $('releaseState').textContent = 'Private development';
      $('releaseVersion').textContent = 'No public release yet';
    }
  }
  loadRelease();
})();
