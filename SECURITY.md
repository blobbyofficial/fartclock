# Security policy

## Current development status

FartClock is still in active development and has no public alpha release. Do not treat source code or CI workflow artifacts as validated public downloads.

The application is intended for a trusted private local network. The current dashboard does not provide individual controller authentication or host-approved pairing. It checks the request host, browser origin and local peer network, but those checks do not establish which person or device is authorised. A device on an allowed local subnet may be able to issue playback commands, change settings or upload WAV files.

**Do not expose the dashboard to an untrusted network.** Do not forward TCP `47821`, UDP `47822` or mDNS UDP `5353` to the internet, and do not assume that discovering a host with Finder grants or limits access.

Host-approved pairing, authentication of every state-changing endpoint and immediate revocation are release blockers. The public alpha must remain blocked until that design is implemented and tested.

## Reporting issues

Please report security issues privately to the repository owner rather than publishing an exploit. Include the FartClock version or commit, Windows version, relevant network layout and a concise reproduction. Do not include passwords, pairing secrets or other private credentials in an issue.

## Update security

The updater requires HTTPS, validates semantic versions and update channels, permits only this project's GitHub release asset hosts, limits downloads to 120 MB and verifies SHA-256 before launching the Setup installer.

The updater manifest is repository-managed and the published checksum is generated from the built Setup file. SHA-256 detects accidental or malicious changes to the downloaded bytes but is not a digital signature and does not independently prove who built the file. Release binaries are currently unsigned; code signing and stronger release provenance remain recommended before a public stable release.

## Build and antivirus transparency

Builds are ordinary Windows executables. They are not packed or obfuscated and do not attempt to hide, inject into other processes, evade security tools or modify Defender settings. A new unsigned executable can still receive a SmartScreen or antivirus warning.

Do not disable security software to run FartClock. Submit suspected false positives to Microsoft Security Intelligence or the detecting vendor for review.
