# Security policy

## Scope

FartClock is intended for use on a trusted private local network. The dashboard does not have an account login because local-only use was requested. Any device on the same local subnet may issue playback commands, change settings and upload WAV files. Do not expose TCP `47821`, UDP `47822` or mDNS `5353` beyond your private network.

## Reporting issues

Please report security issues privately to the repository owner rather than publishing an exploit. Include the FartClock version, Windows version, network layout and a concise reproduction.

## Update security

The updater requires HTTPS, validates the semantic version and channel, permits only GitHub release asset hosts, limits downloads to 120 MB and verifies SHA-256 before launching the Setup installer. SHA-256 protects against an altered download but is not a substitute for signed releases. A code-signing certificate and signed manifest are recommended before a public stable release.

## Antivirus false positives

FartClock is built as an ordinary Windows executable. It does not pack, obfuscate, inject into other processes, evade security tools or modify Defender settings. A newly built unsigned executable can still receive a SmartScreen or antivirus warning. Submit a suspected false positive to Microsoft Security Intelligence or the detecting vendor; do not instruct users to disable protection.
