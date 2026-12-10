> **Current workflow — supersedes the historical branch instructions below:** The integrated project lives on `main`. All five developers use short-lived feature branches created from the latest `main`, open PRs back to `main`, and must integrate new `main` changes before their PR can be merged. The project owner performs all merges and release actions. The current role boundaries, path ownership and integration rules are in [DEVELOPMENT-WORKFLOW.md](DEVELOPMENT-WORKFLOW.md). The three-chat plan below is historical context for the original workstreams; do not follow its old "three-chat" branch instructions where they conflict with the current workflow.

# FartClock — three-chat developer plan

**Last reviewed:** 6 December 2026  
**Repository:** https://github.com/blobbyofficial/fartclock  
**Purpose:** split the next development phase across three ChatGPT developer chats without letting them duplicate work, overwrite one another's changes or make conflicting design decisions.

This is an execution plan, not a claim that the tasks are complete. Each chat has a separate checklist, a defined set of owned paths and a dedicated branch name. All three chats should make real progress: they should inspect their area, select the highest-priority unfinished task, implement it, test it and open a pull request.

## The three developer roles

| Chat | Responsibility | Main owned paths | Branch |
|---|---|---|---|
| **Developer 1 — Runtime & Windows** | Playback, scheduling, trigger engine, Windows integration and runtime reliability | `cmd/fartclock/`, `internal/core/`, `internal/config/`, `internal/platform/windows/` and tests in those packages | `work/chat-1-runtime` |
| **Developer 2 — Security, networking & dashboard** | Pairing/authentication, LAN security, discovery, Finder and the control dashboard | `internal/server/`, `internal/discovery/`, `cmd/fartclock-finder/`, `web/`, generated `internal/server/web/` and tests in those packages | `work/chat-2-network-dashboard` |
| **Developer 3 — Website, installer & release engineering** | Public website, packages, installer, CI/release workflows, assets and project documentation | `.github/workflows/`, `docs/`, `installer/`, `scripts/`, `assets/`, root `README.md` and `SECURITY.md` | `work/chat-3-release-website` |

**Do not casually edit another developer's owned paths.** If a task genuinely crosses the boundary, describe the exact interface or code change needed in your pull request and coordinate it before editing the other developer's files. Do not create competing implementations in two chats.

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
8. If blocked by a decision or another developer, state the exact dependency and continue with independent tasks.
9. Before opening a PR, fetch the latest main and rebase or otherwise safely integrate it. Resolve conflicts carefully; never overwrite another chat's changes.
10. Open a PR against **main**. Include the problem, implementation, tests run, physical Windows checks still required, any API/settings contract changes, and remaining checklist items.
11. Do not merge another chat's PR, force-push over another chat's branch, change repository secrets, or trigger a public release.
12. Update the appropriate checklist honestly. A source implementation, passing CI, and successful real-device verification are different kinds of evidence.

## Dependencies and recommended order

The runtime and security/dashboard streams can make progress in parallel, but pairing approval may need a small bridge between the Windows tray process and the dashboard server:

- **Developer 2** should write down the pairing, session and revocation API contract early. A remote pairing request must receive approval through a genuinely host-controlled action. Do not make the first device on the LAN trusted automatically.
- **Developer 1** should provide or implement any required Windows-side host approval surface requested by Developer 2. Agree the event/interface contract before both chats edit the same code.
- **Developer 1** owns new runtime trigger settings. **Developer 2** owns the dashboard UI and server API wiring for those settings. Agree field names and behaviour before either side changes the contract.
- **Developer 3** can work on the site, installer and CI in parallel, but final download links and release copy must reflect the actual package outputs and security model delivered by Developers 1 and 2.
- Integrate and review the runtime and security pull requests before treating the release-engineering work as alpha-ready. A successful website deployment is not an application release.

## Starter prompts — copy one into each new chat

### Developer 1

> You are Developer 1 for the FartClock app. Your role is Runtime & Windows integration. Read docs/MULTI-CHAT-DEVELOPMENT-PLAN.md and docs/CHAT-1-RUNTIME-CHECKLIST.md first, then inspect the current main branch and the relevant source files. Work only in your assigned paths: cmd/fartclock/, internal/core/, internal/config/, internal/platform/windows/ and tests in those packages. Create/use branch work/chat-1-runtime. Do not edit main or another developer's owned paths. Do not just report what needs doing: choose the highest-priority unfinished task, implement it and add regression tests. Start with BUG-001, the rapid repeated Play Fart playback issue, unless current source or tests prove it has already been fixed. Continue with independent runtime tasks if something is blocked. Run the relevant Go tests and Windows build checks, update your checklist honestly, and open a PR to main. Do not merge the PR or publish a release.

### Developer 2

> You are Developer 2 for the FartClock app. Your role is Security, networking, Finder and dashboard. Read docs/MULTI-CHAT-DEVELOPMENT-PLAN.md and docs/CHAT-2-NETWORK-DASHBOARD-CHECKLIST.md first, then inspect the current main branch and relevant source files. Work only in your assigned paths: internal/server/, internal/discovery/, cmd/fartclock-finder/, web/, internal/server/web/ and tests in those packages. Create/use branch work/chat-2-network-dashboard. Do not edit main or another developer's owned paths. Begin with the critical missing pairing/authentication model: local-subnet access alone must not grant control. Design a host-approved pairing flow, authenticate every state-changing endpoint, support immediate revocation and test denied/replayed/expired credentials. Do not silently trust the first LAN device. Coordinate any required Windows tray approval interface or runtime settings contract with Developer 1 before changing their files. Continue with independent networking/dashboard tasks if blocked. Keep web/ canonical and sync the embedded dashboard copy. Add tests, update your checklist honestly and open a PR to main. Do not merge it or publish a release.

### Developer 3

> You are Developer 3 for the FartClock app. Your role is Website, installer, documentation and release engineering. Read docs/MULTI-CHAT-DEVELOPMENT-PLAN.md and docs/CHAT-3-RELEASE-WEBSITE-CHECKLIST.md first, then inspect the current main branch and relevant files. Work only in your assigned paths: .github/workflows/, docs/, installer/, scripts/, assets/, README.md and SECURITY.md. Create/use branch work/chat-3-release-website. Do not edit main or another developer's owned paths. Begin by auditing the current site and packaging against the intended Victim/Villain experience. Make tangible improvements to the website, separate package plan, installer and CI without publishing a release or creating fake download links. Preserve the manual release gate and clearly show that no public alpha exists until real assets and validation are ready. Coordinate with Developer 2 before describing the final security/pairing model, and with Developer 1 before claiming runtime features are complete. Add or update validation where possible, update your checklist honestly and open a PR to main. Do not merge it or publish a release.

## Definition of done for each chat

A chat is not finished when it has written a list of suggestions. It should provide a focused, reviewable pull request with working changes, relevant automated tests, a clear account of what was not tested on physical Windows hardware, an updated checklist and explicit remaining blockers.

The project-wide release gates in **docs/PROJECT-READINESS-CHECKLIST.md** still take precedence. None of these three chats can declare the product ready for public alpha by itself.


## Current next-round assignments

The generic workstream checklists are supplemented by [docs/NEXT-DEVELOPMENT-ROUND.md](NEXT-DEVELOPMENT-ROUND.md), which records the reviewed PR/CI state and assigns each developer a specific next task. Read that file before beginning the next round.
