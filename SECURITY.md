# Security policy

## Current development status

FartClock is still in active development and has no public alpha release. Do not treat source code or CI workflow artifacts as validated public downloads.

The current Windows host listens on all IPv4 interfaces so it can participate in local-network discovery and support a future trusted transport. The listener is HTTP-only, however, and server-side gates reject non-loopback dashboard HTML/assets and controller API requests over plain HTTP. Host device-management APIs are loopback-only. The local Host, Origin and subnet checks are defence in depth; they are not a substitute for authenticating a remote device. Remote dashboard access and control are unavailable in this build.

**Do not expose development builds to an untrusted network.** Do not forward TCP `47821`, UDP `47822` or mDNS UDP `5353` to the internet, and do not assume that discovering a host with Finder grants access or control.

### First alpha transport boundary

The intended first alpha is host-only: the dashboard is for use on the Windows host computer. Remote LAN dashboard control, remote pairing and phone-as-controller support are deferred until a secure HTTPS/certificate-trust design is implemented and tested. Finder is discovery-only and discovery must not grant control.

The current Windows build serves plain HTTP only. Its server rejects non-loopback remote-controller API requests and both pairing endpoints unless TLS is present; attempts to enable remote control over HTTP are also rejected. Host-management APIs are loopback-only. Since this build does not provide HTTPS, remote pairing and remote controller functions are unavailable. These source-level gates have automated regression coverage, but they do not provide a secure transport for future remote sessions. Do not infer that remote control is available or safe until HTTPS, certificate trust and physical-device validation are complete.

Do not defer security vulnerabilities, unauthorised access, credential exposure or data-loss defects.

## Reporting issues

Please report security issues privately to the repository owner rather than publishing an exploit. Include the FartClock version or commit, Windows version, relevant network layout and a concise reproduction. Do not include passwords, pairing secrets or other private credentials in an issue.

## Update security

The updater requires HTTPS, accepts only the canonical stable/preview manifest paths on the project website, rejects untrusted manifest redirects, and enforces that stable feeds contain stable SemVer versions while preview feeds contain prereleases. Installer URLs must match this project's exact release tag and Setup filename; redirects are restricted to trusted GitHub release-asset hosts. Downloads are limited to 120 MB and SHA-256 is verified before launching the Setup installer.

The updater manifest is repository-managed and the published checksum is generated from the built Setup file. SHA-256 detects accidental or malicious changes to the downloaded bytes but is not a digital signature and does not independently prove who built the file. Release binaries are currently unsigned; code signing and stronger release provenance remain recommended before a public stable release.

## Build and antivirus transparency

Builds are ordinary Windows executables. They are not packed or obfuscated and do not attempt to hide, inject into other processes, evade security tools or modify Defender settings. A new unsigned executable can still receive a SmartScreen or antivirus warning.

Do not disable security software to run FartClock. Submit suspected false positives to Microsoft Security Intelligence or the detecting vendor for review.
