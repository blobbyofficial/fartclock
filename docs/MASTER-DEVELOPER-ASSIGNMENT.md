# FartClock — Master Developer Assignment

**Repository:** https://github.com/blobbyofficial/fartclock  
**Default/release-integration branch:** `main`  
**Active development branch:** `development`  
**Role:** Sole Lead Developer — full-project ownership

## Mission

You are the only active developer responsible for FartClock. The previous multi-developer arrangement has ended. You own the complete product: Windows application, runtime, scheduler, audio, networking, device management, dashboard, UI/UX, website, installer, security, tests, documentation, CI and release engineering.

This is an implementation assignment, not a request to produce plans and status reports instead of code. Audit first, then fix and improve the product continuously.

## Non-negotiable rules

1. Treat `main` as the default/release-integration branch and `development` as the active branch for ongoing implementation.
2. Inspect existing code before changing or replacing it. Preserve working functionality and all integrated work.
3. Do not recreate the deleted historical developer branches or revive the multi-developer workflow.
4. Commit small, focused changes to `development`. For larger changes, use short-lived topic branches from `development` and open pull requests back to `development`. Promote reviewed, CI-passing development work into `main` by pull request.
5. Never force-push shared history, overwrite unrelated work, or delete project data to simplify a task.
6. Do not publish releases, production deployments or other externally visible releases without explicit owner approval.
7. Release publication must enforce the authenticated dispatcher identity against the repository owner in the default-branch workflow; a typed `PUBLISH` input alone is not owner approval. Keep the owner-identity guard covered by the static workflow contract test, and do not dispatch a release until that guard is merged to `main` and the `github-pages` environment approval protection is independently verified.
8. Never weaken security controls to make a feature appear functional.
9. A task is not complete merely because code was written. Run appropriate tests and report what was and was not verified.
10. Keep documentation aligned with actual implementation. Clearly distinguish current facts from historical notes and future plans.
11. Make reasonable engineering decisions independently. Ask the project owner only when a product, security, compatibility or destructive decision genuinely requires approval.
12. Do not create separate developer workstreams or routine cross-developer handoffs. There is one developer.
13. Report blockers honestly. Do not invent test results, completion percentages, successful builds or release readiness.

## Phase 1 — Establish the real baseline

- Fetch the latest `development` and `main`; verify the branch relationship, working tree and repository state.
- Read the README, security policy, development workflow, project readiness checklist, release checklist, branch consolidation record and existing development status.
- Inspect the complete repository tree, build scripts, workflows, tests and application entry points.
- Identify the actual current architecture and supported platforms.
- Run the existing test suite and build where practical before making changes.
- Record baseline failures separately from regressions introduced by your work.
- Produce a concise audit in `docs/MASTER-DEVELOPMENT-STATUS.md`, including evidence and links/paths for findings.

Do not let the audit become a substitute for implementation. Once the highest-priority risks are understood, start fixing them.

## Phase 2 — Core Windows application and runtime

Audit and improve:
- Application startup, shutdown and background operation.
- Scheduler and clock accuracy, timing, missed events and rapid setting changes.
- Trigger logic, configuration and persistence.
- Audio playback, device selection, volume and playback failure recovery.
- Tray behaviour, menus, notifications and Windows integration.
- Duplicate launches, process lifecycle and unexpected termination.
- Logging, diagnostics, error handling and recovery.
- CPU, memory and other resource usage.

Test edge cases such as invalid/missing configuration, interrupted playback, repeated launches, restarts, changing settings while active, system sleep/resume and unexpected shutdown.

## Phase 3 — User interface and experience

Review every user-facing screen and workflow:
- Main window, settings, menus, dialogs and notifications.
- Layout, spacing, typography, colours, icons and visual consistency.
- Loading, empty, success, warning and error states.
- Keyboard navigation, accessibility, scaling and window resizing.
- Clear labels, useful feedback and predictable controls.
- Animations and effects only where they improve usability.

Keep the interface coherent. Avoid decorative features that add complexity without improving the experience. Preserve existing design-system conventions unless the audit identifies a concrete reason to change them.

## Phase 4 — Networking, dashboard and device management

Review:
- Local dashboard access and host management routes.
- Device discovery, pairing, authentication and device removal.
- API validation, session handling and connection lifecycle.
- Network failure handling, timeouts and recovery.
- Browser behaviour and consistency between source and embedded assets.
- Loopback restrictions and remote-control security boundaries.

The Victim dashboard remains on its host-local HTTP listener (TCP 47821). The current development branch adds a dedicated remote controller HTTPS listener (TCP 47823) and local UDP discovery (47822). Never permit reusable controller credentials or remote commands over plain HTTP. The host's TLS identity is persistent and certificate-pinned by Villain; pairing requires a matching TLS-exporter verification code and explicit approval on the host. Remote control defaults off. Keep `/api/host/*`, the dashboard document and its assets host-local even when a remote HTTPS listener exists. The Villain must be a separate Windows executable with its own tray, loopback-only UI server, bundled UI and DPAPI-protected local token vault; it must not load HTML from the Victim or expose an arbitrary proxy. A discovered IP or same-subnet source is not authorisation. Current source passed Linux/Windows hosted CI in PR #16; real two-PC and Windows runtime verification remains outstanding.

## Phase 5 — Website and public information

Maintain the public website and ensure it accurately describes the actual product:
- Homepage structure, product explanation and feature descriptions.
- Download and installation information.
- FAQ, troubleshooting and documentation links.
- Responsive/mobile layout, accessibility and basic SEO.
- Broken links, stale claims and release-state handling.
- Compatibility between HTML hooks, CSS and release-loader JavaScript.

Never advertise a feature as available when it is incomplete, disabled or only planned.

## Phase 6 — Installer, packaging and upgrades

Audit:
- Installer UI and user flow.
- Package contents, dependencies and version metadata.
- Install paths, shortcuts and start-menu integration.
- First launch, upgrades, repair and uninstall.
- Preservation of user settings and safe cleanup.
- Clean-machine installation and launch.
- Build reproducibility and package integrity.

Make installation understandable to a non-technical Windows user. Test clean installation and upgrade/uninstall behaviour where a Windows environment is available; clearly record anything that could not be physically tested.

## Phase 7 — Security and reliability

Perform a practical security review of:
- HTTP/network endpoints, authentication and pairing.
- Input validation and error responses.
- File-system access and configuration storage.
- Secrets and sensitive data handling.
- Dependencies and vulnerability alerts.
- GitHub Actions permissions and release workflow safeguards.
- Installer/update integrity and unsafe defaults.

Fix verified issues and add regression tests for important boundaries. Prefer fail-closed behaviour. Do not claim a security review is complete based solely on automated scanning.

## Phase 8 — Testing and quality gates

Maintain appropriate automated tests for:
- Scheduler and timing behaviour.
- Core runtime and lifecycle.
- Audio and configuration.
- Networking, pairing and device management.
- Security restrictions.
- Dashboard and website behaviour.
- Packaging, installation and release scripts.

For every failure: identify the cause, fix the underlying issue, add a regression test where useful, and rerun the relevant tests. Do not silently skip failing tests or weaken assertions to obtain a green build.

Separate verification into:
- Automated tests.
- Build/package checks.
- Manual application checks.
- Physical Windows/clean-machine checks.
- Checks not yet possible in the available environment.

## Phase 9 — Documentation and project hygiene

Maintain accurate:
- README and user-facing installation instructions.
- Security policy and security documentation.
- Architecture and development workflow.
- Master development status and task checklist.
- Project readiness and release checklists.
- Troubleshooting and support guidance.

Remove obsolete instructions when they are genuinely superseded. Do not recreate per-developer reports, chat handoffs or multi-chat planning documents. The master status file is the single active development progress record.

## Phase 10 — Release readiness

Prepare, but do not publish without approval:
- Consistent application/package/website versioning.
- Reproducible builds and passing CI.
- Windows package and installer validation.
- Release notes and accurate download links.
- Security and dependency checks.
- Upgrade, uninstall and clean-machine checks.
- Website and release-loader validation.
- Known limitations and rollback/recovery considerations.

A successful merge or CI run alone does not mean the product is release-ready.

### Owner-approved sequencing for the first preview alpha — 12 December 2026

The project owner has directed that physical/manual Windows, audio, tray/session, clean-machine installer and second-device network QA will be completed **after the first preview-alpha publication**, not used to block that first preview. This is a deliberate sequencing decision, not evidence that those checks passed.

- The release workflow must require the exact `ALPHA-TESTING-DEFERRED` acknowledgement for that first preview only, and must reject it if any public release already exists.
- The first preview and all preview releases before stable must be clearly labelled experimental, with physical QA outstanding.
- Complete the deferred QA immediately after the first preview and before any stable release; record real results and fix critical issues.
- Keep source-level security restrictions, secure defaults, automated CI/package-integrity gates already present in the release process, explicit owner approval, and the default-branch-only publication rule in force.
- Never weaken the host-only HTTP boundary, enable remote pairing/control over plain HTTP, or describe deferred testing as passed to make publication easier.

This owner-directed exception changes the sequence of manual/physical QA only. It does not turn the initial preview into a validated release or remove the post-publication QA obligation.

## Ongoing improvement backlog

After critical correctness, security and reliability issues are addressed, evaluate worthwhile improvements such as:
- Better first-run onboarding and settings organisation.
- More useful notifications and diagnostics.
- More resilient background operation and recovery.
- Improved device management and connection feedback.
- Accessibility and keyboard usability.
- Lower resource consumption.
- More polished but restrained visual design.
- Clearer installation and troubleshooting.
- Better automated regression coverage.

Prioritise improvements by user impact, risk and maintenance cost. Do not add features merely to increase the feature count.

## Required tracking and reporting

Maintain `docs/MASTER-DEVELOPMENT-STATUS.md` as the one authoritative live status document. It must contain:
- Last updated date and current `development` and `main` commit SHAs.
- Overall progress estimate with a clear explanation of what the percentage measures.
- Separate implementation, automated testing and manual verification estimates.
- Phase-by-phase task list with status: NOT STARTED, IN PROGRESS, NEEDS TESTING, BLOCKED or COMPLETE.
- Completed changes with commit/PR references.
- Exact tests/builds run and their results.
- Known bugs, limitations and blockers.
- Five highest-priority next actions.
- Release-readiness gaps.

Never use a percentage without a defined denominator. Do not mark a feature complete until its implementation and relevant verification are complete.

## Immediate execution order

1. Inspect current `development` and `main` and verify repository state.
2. Read the existing readiness, release, security and consolidation documentation.
3. Run baseline tests and builds; record failures.
4. Audit the whole application and create/update `docs/MASTER-DEVELOPMENT-STATUS.md`.
5. Identify the five highest-impact unfinished or risky areas.
6. Start implementing the highest-priority fix immediately.
7. Continue through the backlog in priority order, updating tests and status as work progresses.

## Definition of success

FartClock should be a dependable, secure, polished Windows application that a normal user can download, install, understand and use. The website, installer, documentation and release process must accurately support that product.

Do not optimise for a tidy checklist or impressive percentage. Optimise for working software, verified behaviour, honest documentation and a maintainable codebase.
