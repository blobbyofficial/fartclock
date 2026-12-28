# FartClock system requirements

**Policy date:** 22 December 2026  
**Applies to:** FartClock Victim and FartClock Villain

This document defines the product's supported Windows target. It is a support policy, not evidence that every hardware combination has passed physical testing. The remaining physical Windows and paired-computer checks are tracked separately in [the two-application completion checklist](TWO-APP-COMPLETION-CHECKLIST.md).

## Supported operating systems

FartClock officially supports **Windows 11 client editions** (Home, Pro, Enterprise and Education) only while the installed Windows release is still within Microsoft's servicing period for that edition. Keep Windows updated and use a currently serviced release; support status changes over time, so the supported-version list is maintained by Microsoft rather than frozen to a particular feature-update number.

- **Windows 11:** supported on a currently serviced release, subject to the processor-architecture limits below.
- **Windows 10:** not a supported FartClock target. Microsoft's standard Windows 10 support ended on 14 October 2025. The installer now requires Windows build 22000 or later, which prevents installation on Windows 10.
- **Windows Server, Windows IoT and other Windows client variants:** not currently supported or validated.

The installer build floor is a compatibility guard, not a guarantee that an old Windows 11 release is still in Microsoft's support window. Users must also keep their installed Windows edition on a serviced release.

## Processor architecture

- **Supported:** native x64 / AMD64 Windows.
- **Not supported:** 32-bit x86 Windows.
- **Windows on ARM64:** not an officially supported target. The release builder currently creates x64 executables only; it does not produce a native ARM64 package, and physical ARM64 testing has not been completed. Windows 11 ARM64 can run some x64 applications through emulation, so the current installer may still be able to launch there; treat this as best-effort only, not a supported configuration.

Both applications must be run on the same supported x64 Windows baseline. The current build and CI configuration explicitly target `GOOS=windows` and `GOARCH=amd64`.

## Minimum computer requirements

FartClock uses the Windows 11 platform baseline rather than defining a separate high-performance hardware tier. The computer must meet Microsoft's current Windows 11 minimum requirements, including:

- A Microsoft-supported compatible x64 processor at 1 GHz or faster with at least two cores.
- At least 4 GB of RAM.
- At least 64 GB of storage for the Windows system device.
- UEFI firmware with Secure Boot capability and TPM 2.0.
- DirectX 12-compatible graphics with a WDDM 2.0 driver.
- A display capable of at least 720p.

These are Windows 11 platform requirements, not a claim that FartClock has been physically benchmarked on the lowest-specification machine. Keep additional free disk space for FartClock's program files, updates and the sounds you choose to store. The sound-library size depends on the user's files and configured library.

## Requirements specific to each application

### FartClock Victim (host)

- A working Windows audio output device is required to hear playback. Playback can fail or be silent when Windows has no usable output device.
- The host installer is per-user and does not require administrator privileges.
- The local dashboard is opened in the system browser. The Victim's local dashboard uses TCP port `47821` and remains host-local.
- Scheduled playback and other local host features do not require an active internet connection after installation. Internet access is needed to download the installer and retrieve online updates.

### FartClock Villain (controller)

- A supported system browser must be configured as the Windows default browser. Villain opens its own bundled interface on a loopback-only local endpoint; it does not bundle a browser or use the Victim's dashboard.
- A network adapter and access to the same local network as the Victim host are required for discovery and remote control.
- Local discovery uses UDP port `47822`; approved remote controller commands use HTTPS on TCP port `47823`. The host's TCP port `47821` is not a remote-controller endpoint.
- The host owner must enable remote control and approve pairing. Network discovery alone does not authorise access.
- Do not configure router port forwarding or expose FartClock ports to the public internet.
- Villain is distributed as a portable ZIP package and runs as the current user; no administrator privileges are required.

## Testing status and support boundaries

Hosted CI builds and tests the Windows x64 applications and exercises installer/package workflows. It does not certify physical audio devices, real tray/session behaviour, display scaling, ARM64 emulation, Wi-Fi isolation, firewall combinations or two-computer pairing. Those checks remain explicit manual QA requirements before a stable release.

This support policy must be revisited before adding a 32-bit, ARM64-native, Windows Server or Windows 10 target. Such support requires a deliberate build, installer, test and documentation change; it must not be inferred from a successful x64 build.

## Microsoft references

- [Windows 11 system requirements](https://support.microsoft.com/en-us/windows/experience/compatibility/windows-11-system-requirements)
- [Windows 11 supported versions and servicing dates](https://learn.microsoft.com/en-us/windows/release-health/supported-versions-windows-client)
- [Windows 10 support ended on 14 October 2025](https://support.microsoft.com/en-gb/windows/deployment/updates-lifecycle/windows-10-support-has-ended-on-october-14-2025)
- [Go minimum requirements for Windows](https://go.dev/wiki/MinimumRequirements)
- [Inno Setup architecture identifiers](https://jrsoftware.org/ishelp/index.php?topic=archidentifiers)
