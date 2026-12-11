# FartClock — integrated development workflow

**Repository:** https://github.com/blobbyofficial/fartclock  
**Canonical branch:** `main`  
**Purpose:** keep the complete, integrated project together while allowing developers to work independently on short-lived feature branches.

## Source of truth

- `main` is the single canonical branch and must contain the integrated project: Windows host app, Finder, dashboard, public website, installer, scripts, workflows, assets and documentation.
- A developer branch is temporary work-in-progress only. It is not a separate project or a permanent home for that developer's work.
- All active developers must use the latest `main` as their starting point and open pull requests back into `main`.
- Never assume a PR branch contains another PR's changes just because both PRs are open.

## The five workstreams

| Developer | Responsibility | Primary ownership |
|---|---|---|
| **1 — Runtime & Windows** | Host runtime, scheduler, playback, triggers, tray and Windows integration | `cmd/fartclock/`, `internal/core/`, `internal/config/`, `internal/platform/windows/` and their tests |
| **2 — Security, networking, Finder & dashboard behaviour** | Server/API, pairing/authentication, discovery, Finder behaviour, dashboard HTML/JS and server integration | `internal/server/`, `internal/discovery/`, `cmd/fartclock-finder/`, `web/index.html`, `web/dashboard.js`, embedded equivalents and relevant tests |
| **3 — Release engineering & packaging** | Installer mechanics, CI/release workflows, release loader, manifests, validation scripts and release documentation | `.github/workflows/`, `installer/`, `scripts/`, release-related files in `docs/`, `docs/site.js`, `README.md`, `SECURITY.md` |
| **4 — Visual UI, icons & presentation** | Presentation-only CSS, icons, visual polish and isolated installer UI resources | `web/dashboard.css`, matching embedded CSS, `web/icons/`, matching embedded icons, `docs/site.css`, `docs/assets/ui/`, `installer/ui/` |
| **5 — Public website structure & content** | Public landing-page HTML, role-choice layout and website wording/content | Primarily `docs/index.html`; preserve all hooks required by Developer 3's release loader and Developer 4's CSS |

### Ownership rules

- The ownership table is the default boundary. Do not edit another developer's paths to make a task easier.
- Developer 2 owns dashboard structure and behaviour; Developer 4 owns dashboard presentation. Developer 4 must not change dashboard HTML, JS, API behaviour or security semantics.
- Developer 3 owns release-loader JavaScript and release mechanics. Developer 5 must preserve its existing element IDs, classes and data attributes and must not change release-loader logic.
- Developer 5 owns public homepage HTML/content only. Developer 4 owns its CSS. Developer 3 owns release-state/download logic and release workflows.
- Developer 3 owns installer mechanics; Developer 4 may edit only isolated installer presentation resources under `installer/ui/`.
- If a necessary change crosses ownership, document the exact interface change and ask the project owner to coordinate it. Do not independently edit shared files in parallel.

## Required developer workflow

1. **Before doing anything:** fetch the latest `main`, inspect its current tree and read this file plus your own current checklist and progress report.
2. Create or update your own short-lived feature branch from the latest `main`. Use a descriptive branch name such as `work/chat-2-network-dashboard`. Do not start from an old branch or an old PR head.
3. Work only in your assigned paths. Keep commits focused and include tests for behaviour changes.
4. Before opening or updating a PR, integrate the latest `main` into your feature branch. Prefer a normal merge/rebase with conflict review; never blindly take one side of a conflict. If you cannot safely resolve a conflict, stop and report the exact files and competing intent.
5. Open/update a PR targeting `main`. Include changed paths, implementation summary, tests run, workflow links, known limitations and physical Windows checks still required.
6. Keep the PR branch current while it remains open. If another PR merges first, fetch the new `main` and integrate it before continuing work that depends on it.
7. Do not merge your own PR, merge another developer's PR, force-push over another developer's work, or publish a release. The project owner controls integration and release approval.
8. After the owner merges your PR, stop treating the feature branch as the current project. Fetch `main`, verify your work is present there, and continue from a fresh branch based on that integrated state.
9. Update your checklist and progress report to distinguish implementation, automated verification and physical-device verification. Never claim a task passed just because it compiles.

## Integration and merge policy

The project owner integrates PRs into `main` in dependency order. A PR is not merge-ready merely because GitHub says it is mergeable.

Before merging:
- Review the actual diff and changed-file list.
- Check for overlap with already merged or still-open PRs.
- Confirm the PR is based on current `main` and preserves all prior integrated changes.
- Require relevant CI and Windows package workflows to pass on the exact current PR head after the latest integration update.
- Resolve conflicts deliberately and review the resulting combined files.
- Check generated/embedded copies remain synchronized.
- Preserve security fail-closed behaviour and all release gates.

After merging:
- Verify the merge commit and new `main` head.
- Confirm the expected files and tests are present.
- Check the post-merge workflows.
- Treat branch cleanup as a separate owner-approved operation. Before deleting any branch, compare its full commit/file history with `main`, verify every unique change is present in `main` (or explicitly documented as intentionally abandoned), confirm no open PR or developer still depends on it, and verify the integrated `main` checks. Never delete a branch merely because its PR is mergeable or closed. The owner must obtain explicit agreement before deleting any non-`main` branch.
- Keep one canonical project history on `main`; do not maintain long-lived developer branches as parallel project copies.

## Communication

Developers work independently and must not routinely message, tag or coordinate directly with one another. The project owner coordinates integration. If an actual blocking interface dependency cannot be resolved by the owner from existing code/docs, create one short Markdown handoff under `docs/developer-handoffs/` as a last resort. Do not use handoff documents for routine status updates.

## Historical integration assistance

The temporary assignments in [`docs/INTEGRATION-ASSISTANCE-PLAN.md`](INTEGRATION-ASSISTANCE-PLAN.md) are archived. They record how the owner coordinated the consolidation; they are not active developer tasks. The authoritative outcome, merge ledger, historical branch audit and remaining cleanup action are in [`docs/BRANCH-CONSOLIDATION.md`](BRANCH-CONSOLIDATION.md).

## Consolidated development state

All accepted implementation from the initial developer workstreams is integrated into `main`. The integration queue is closed: PRs #1–#6, #8–#10 were merged, and PR #7 was closed as superseded after its documentation was audited. Do not resume work on the old developer branches. They are historical snapshots, not supported development targets.

For new work:

1. Fetch the latest `main` and create a new short-lived feature branch from it.
2. Stay within the ownership boundaries in this guide.
3. Open a PR to `main`; include tests and exact workflow links.
4. Wait for owner review and integration; do not self-merge or rewrite shared history.
5. Treat branch cleanup as separate from merging. The historical refs are listed in the consolidation ledger; do not recreate them or push new work to them.

## Release and safety boundaries

- A merged branch is not the same as a release-ready product.
- No developer may create a public release, publish a release manifest, or deploy a production release without explicit owner approval.
- The current Windows listener is plain HTTP and now fails closed for remote pairing and non-loopback controller API access. HTTPS/certificate trust is still deferred; physical Windows tests, clean-machine installer validation, final creator-supplied assets, code-signing/Defender review and other project readiness gates remain separate requirements.
- Read `docs/PROJECT-READINESS-CHECKLIST.md`, `docs/RELEASE-CHECKLIST.md` and `docs/DEVELOPMENT-STATUS.md` before making claims about release readiness.
