# Security policy

## Current development status

The experimental preview `0.1.0-alpha.1` has been published. It is explicitly unvalidated and **host-only**: its dashboard is for use on the Victim computer, and its legacy Finder package only discovers hosts. The published alpha uses the original HTTP-only host and does not support remote pairing or control.

The current `development` branch contains a separate Villain Windows application and a dedicated HTTPS API listener on TCP `47823`. The Victim dashboard stays local on TCP `47821`; local-network discovery uses UDP `47822`. Villain uses the source IP from validated discovery while checking the host's mDNS identity and pinned certificate fingerprint. Its pairing code is derived from the TLS session and must match the code shown on the host before the host owner can approve the controller. Remote control defaults off. Saved credentials are protected with Windows DPAPI.

These development changes remain experimental until the complete CI/package checks and physical two-computer Windows/network tests pass. Do not treat source or CI artifacts as validated public downloads. Do not expose development builds to untrusted networks, forward FartClock ports to the internet, or assume discovery grants access.

The host dashboard and host-management endpoints remain host-only over both HTTP and HTTPS. Only the explicit, allow-listed controller API is available remotely, and only over the separate TLS listener with a valid approved controller credential. Plain HTTP never carries remote controller credentials or commands. Host, Origin and subnet checks are defence in depth, not substitutes for TLS certificate pinning and explicit pairing approval.

**Do not expose development builds to an untrusted network.** Do not forward TCP `47821`, TCP `47823`, UDP `47822` or mDNS UDP `5353` to the internet. Discovery never grants access or control.

## Reporting issues

Please report security issues privately to the repository owner rather than publishing an exploit. Include the FartClock version or commit, Windows version, relevant network layout and a concise reproduction. Do not include passwords, pairing secrets or other private credentials in an issue.

## Update security

The updater requires HTTPS, accepts only the canonical stable/preview manifest paths on the project website, rejects untrusted manifest redirects, and enforces that stable feeds contain stable SemVer versions while preview feeds contain prereleases. Installer URLs must match this project's exact release tag and Setup filename; redirects are restricted to trusted GitHub release-asset hosts. Downloads are limited to 120 MB and SHA-256 is verified before launching the Setup installer.

The updater manifest is repository-managed and the published checksum is generated from the built Setup file. SHA-256 detects accidental or malicious changes to the downloaded bytes but is not a digital signature and does not independently prove who built the file. Release binaries are currently unsigned; code signing and stronger release provenance remain recommended before a public stable release.

## Build and antivirus transparency

Builds are ordinary Windows executables. They are not packed or obfuscated and do not attempt to hide, inject into other processes, evade security tools or modify Defender settings. A new unsigned executable can still receive a SmartScreen or antivirus warning.

Do not disable security software to run FartClock. Submit suspected false positives to Microsoft Security Intelligence or the detecting vendor for review.
