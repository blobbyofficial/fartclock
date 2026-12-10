# FartClock — four-chat developer plan

**Last reviewed:** 10 December 2026  
**Repository:** https://github.com/blobbyofficial/fartclock  
**Purpose:** split the next development phase across four independent ChatGPT developer chats without duplicate work, conflicting edits or routine inter-developer communication.

This is an execution plan, not a claim that tasks are complete. Each chat has a separate checklist, a defined set of owned paths and a dedicated branch name. Each developer should make independent progress in their assigned area, test it and open a focused pull request.

## The four developer roles

| Chat | Responsibility | Main owned paths | Branch |
|---|---|---|---|
| **Developer 1 — Runtime & Windows** | Playback, scheduling, trigger engine, Windows integration and runtime reliability | `cmd/fartclock/`, `internal/core/`, `internal/config/`, `internal/platform/windows/` and tests in those packages | `work/chat-1-runtime` |
| **Developer 2 — Security, networking & dashboard** | Pairing/authentication, LAN security, discovery, Finder, dashboard structure and behaviour | `internal/server/`, `internal/discovery/`, `cmd/fartclock-finder/`, `web/` (except Developer 4's CSS/icons), generated `internal/server/web/` (except Developer 4's CSS/icons) and tests in those packages | `work/chat-2-network-dashboard` |
| **Developer 3 — Website, installer & release engineering** | Public website content/release logic, packages, installer logic, CI/release workflows and project documentation | `.github/workflows/`, `docs/` (except Developer 4's visual files and `docs/developer-reports/DEVELOPER-4-PROGRESS.md`), `installer/` (except `installer/ui/`), `scripts/`, `assets/`, root `README.md` and `SECURITY.md` | `work/chat-3-release-website` |
| **Developer 4 — Visual UI, icons & UX** | Cosmetic styling, UI icon artwork, visual states, design system and installer presentation resources | `web/dashboard.css`, `internal/server/web/assets/dashboard.css`, UI icon folders, `docs/site.css`, `docs/assets/ui/`, `installer/ui/` and the Developer 4 design/checklist docs | `work/chat-4-visual-ux` |

**Do not edit another developer's owned paths. Developers work independently and must not communicate directly with one another.** The only exception is a genuinely blocking interface/dependency that cannot be resolved within the assigned files: as a last resort, create one concise note in `docs/developer-handoffs/` describing the exact blocker and minimum required decision/action. Do not use handoff notes for routine updates or preferences, and continue all independent work. The repository owner handles any necessary central decisions.

## Current repository facts every chat must preserve

- FartClock is a Go Windows tray application with a locally hosted web dashboard. It is not an Electron app and does not need a cloud account.
- The main application and Finder are separate Go programs. The Finder discovers a local host and opens its dashboard; finding a host must never be treated as permission to control it.
- The dashboard's canonical source is **web/**. Its embedded copy is **internal/server/web/**. After dashboard edits, run **scripts/sync-dashboard.ps1** and verify the copies are identical.
- The dashboard currently listens on TCP **47821**; discovery uses UDP **47822** and mDNS uses UDP **5353**. Do not casually change ports or network assumptions.
- The current dashboard has no individual controller authentication. The current local-subnet restriction is not a substitute for pairing. Until pairing and authorisation are genuinely implemented and tested, do not expose the dashboard outside a trusted private network.
- The scheduler already accepts millisecond through year-scale intervals in source. Real Windows timer and audio behaviour still needs physical-device validation; do not promise that Windows can deliver a distinct completed sound every millisecond.
- Playback is currently single-instance. Scheduler ticks during active playback are skipped. Do not introduce an unbounded queue or uncontrolled overlapping audio.
- The reported rapid-click playback defect is still recorded as **BUG-001** in the main readiness checklist and must be reproduced and resolved.
- The current installer includes both the main app and Finder. The intended public product experience is two distinct roles: **Victim** installs the host app; **Villain** uses Finder to discover a host. The host must approve the Villain before control is granted.
- The bundled sound and icon are still provisional. The creator-supplied final assets were not available in the previous working session. Do not silently replace them with invented assets; record the blocker and request the originals when needed.
- There is no published public alpha. Do not publish a GitHub release, change release manifests to point at nonexistent assets, or bypass the manual release gate.

## Shared working rules

1. Start from the latest **main** branch. Fetch before creating your branch; do not assume another chat has left main unchanged.
2. Use only your assigned branch name. Never commit directly to main.
3. Read the main readiness checklist and development status, then read your own checklist before changing code.
4. Inspect the current implementation before deciding a task is unfinished. The checklist is a work plan, not permission to duplicate code that already exists.
5. Pick a specific highest-priority unchecked task and begin implementing it. Do not stop after producing an audit report.
6. Keep changes scoped and commits understandable. Add or update automated tests with code changes.
7. Run the tests and static checks relevant to your area. Do not claim a Windows-only behaviour passed merely because a non-Windows compile succeeded.
8. Work independently. Do not DM, tag, message or leave coordination comments for another developer. Inspect current repository files, PRs, checklists and reports instead. If a truly blocking interface issue cannot be resolved otherwise, use the rare `docs/developer-handoffs/` exception described above.
9. Before opening a PR, fetch the latest main and rebase or otherwise safely integrate it. Resolve conflicts carefully; never overwrite another chat's changes.
10. Open a PR against **main**. Include the problem, implementation, tests run, physical Windows checks still required, any API/settings contract changes, and remaining checklist items.
11. Do not merge another chat's PR, force-push over another chat's branch, change repository secrets, or trigger a public release.
12. Update the appropriate checklist honestly. A source implementation, passing CI, and successful real-device verification are different kinds of evidence.

## Independent execution and integration order

The developers should make progress independently. Use the committed source, current PRs and checklists as the integration contract. Do not establish routine dependencies between chats or start cross-chat discussions:

- Developers should not wait for another chat or seek direct input. Work from committed code, PR diffs, the checklists and reports.
- If a source-level dependency between Developers 1 and 2 genuinely blocks progress, each should first implement independent portions. Only if unavoidable, create one narrowly scoped repository handoff note under `docs/developer-handoffs/`; do not start a back-and-forth discussion.
- Developer 1 owns runtime trigger/settings behaviour; Developer 2 owns server/API wiring. Their existing documented ownership boundary remains in force.
- Developer 3 owns public-site content, release logic, installer behaviour and CI. Final claims must be based on committed runtime/security evidence, not private messages.
- Developer 4 owns presentation-only styling and assets. It must not modify functional markup/JavaScript or installer logic. Wait until PR #4/#5 have been integrated before restyling their affected surfaces.
- Review and integrate pull requests independently. A successful website deployment is not an application release.

## Starter prompts — copy one into each new chat

### Developer 1

> You are Developer 1 for the FartClock app. Your role is Runtime & Windows integration. Read docs/MULTI-CHAT-DEVELOPMENT-PLAN.md and docs/CHAT-1-RUNTIME-CHECKLIST.md first, then inspect the current main branch and the relevant source files. Work only in your assigned paths: cmd/fartclock/, internal/core/, internal/config/, internal/platform/windows/ and tests in those packages. Create/use branch work/chat-1-runtime. Do not edit main or another developer's owned paths. Do not just report what needs doing: choose the highest-priority unfinished task, implement it and add regression tests. Start with BUG-001, the rapid repeated Play Fart playback issue, unless current source or tests prove it has already been fixed. Continue with independent runtime tasks if something is blocked. Run the relevant Go tests and Windows build checks, update your checklist honestly, and open a PR to main. Do not merge the PR or publish a release.

### Developer 2

> You are Developer 2 for the FartClock app. Your role is Security, networking, Finder and dashboard. Read docs/MULTI-CHAT-DEVELOPMENT-PLAN.md and docs/CHAT-2-NETWORK-DASHBOARD-CHECKLIST.md first, then inspect the current main branch and relevant source files. Work only in your assigned paths: internal/server/, internal/discovery/, cmd/fartclock-finder/, web/ excluding Developer 4's dashboard CSS/icon folders, internal/server/web/ excluding Developer 4's embedded CSS/icon folders, and tests in those packages. Create/use branch work/chat-2-network-dashboard. Do not edit main or another developer's owned paths. Begin with the critical missing pairing/authentication model: local-subnet access alone must not grant control. Design a host-approved pairing flow, authenticate every state-changing endpoint, support immediate revocation and test denied/replayed/expired credentials. Do not silently trust the first LAN device. Do not contact Developer 1 directly. Use the current source and repository docs; only if a genuinely blocking interface decision cannot be resolved, create one concise note under docs/developer-handoffs/ as a last resort. Continue with independent networking/dashboard tasks if blocked. Keep web/ canonical and sync the embedded dashboard copy. Add tests, update your checklist honestly and open a PR to main. Do not merge it or publish a release.

### Developer 3

> You are Developer 3 for the FartClock app. Your role is Website, installer, documentation and release engineering. Read docs/MULTI-CHAT-DEVELOPMENT-PLAN.md and docs/CHAT-3-RELEASE-WEBSITE-CHECKLIST.md first, then inspect the current main branch and relevant files. Work only in your assigned paths: .github/workflows/, docs/ excluding Developer 4's visual styles/assets/design docs, installer/ excluding installer/ui/, scripts/, assets/, README.md and SECURITY.md. Create/use branch work/chat-3-release-website. Do not edit main or another developer's owned paths. Begin by auditing the current site and packaging against the intended Victim/Villain experience. Make tangible improvements to the website, separate package plan, installer and CI without publishing a release or creating fake download links. Preserve the manual release gate and clearly show that no public alpha exists until real assets and validation are ready. Base product/security claims only on current source and committed documentation. Do not contact Developers 1 or 2 directly; a genuinely blocking factual dependency may use the last-resort repository handoff process. Add or update validation where possible, update your checklist honestly and open a PR to main. Do not merge it or publish a release.

### Developer 4

> You are Developer 4 for the FartClock app. Your role is Visual UI, icons and UX. Read docs/MULTI-CHAT-DEVELOPMENT-PLAN.md, docs/NEXT-DEVELOPMENT-ROUND.md and docs/CHAT-4-UI-UX-CHECKLIST.md first. Work only in your assigned presentation files: web/dashboard.css, internal/server/web/assets/dashboard.css, web/icons/, docs/site.css, docs/assets/ui/, installer/ui/, docs/UI-UX-DESIGN-SYSTEM.md and your own checklist/report. Do not edit HTML, JavaScript, Go source, installer logic, build workflows or release manifests. Start by creating a coherent design-system document and original local SVG UI icons without touching files changed in the active Developer 2/3 PRs. Only restyle dashboard/site CSS after the corresponding PRs have merged and the markup is stable. Prepare installer presentation fragments separately; do not wire them into installer/FartClock.iss. Do not replace the provisional mascot/icon or sound. Work independently: do not DM, tag, message or leave coordination comments for other developers. A genuinely blocking dependency may be documented once under docs/developer-handoffs/ as a last resort; keep working on independent tasks. Test responsive layouts, keyboard focus, reduced motion and contrast; use existing browser tests rather than introducing another framework. Update your checklist and progress report and open a focused PR to main. Do not merge or release.

## Definition of done for each developer

A chat is not finished when it has written a list of suggestions. It should provide a focused, reviewable pull request with working changes, relevant automated tests, a clear account of what was not tested on physical Windows hardware, an updated checklist and explicit remaining blockers.

The project-wide release gates in **docs/PROJECT-READINESS-CHECKLIST.md** still take precedence. None of the four developers can declare the product ready for public alpha by itself.


## Current next-round assignments

The generic workstream checklists are supplemented by [docs/NEXT-DEVELOPMENT-ROUND.md](NEXT-DEVELOPMENT-ROUND.md), which records the reviewed PR/CI state and assigns each developer a specific next task. Read that file before beginning the next round.
