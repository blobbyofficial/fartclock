# FartClock — branch consolidation record

**Consolidation date:** 11 December 2026  
**Default/release-integration branch:** `main`  
**Active development branch:** `development`  
**Integration code merge head:** `ce1b83a60c52c1abc0e91f9bff75b5e1bcbcfaf2`  
**Branch ledger first committed:** `d44299d07727874dcc836103a8091c79cebfa468`  
**Repository:** https://github.com/blobbyofficial/fartclock

## Outcome

The accepted implementation from the five former developer workstreams was consolidated into `main`. On 12 December 2026, PR #11 added the host-only alpha hardening and preview-release safeguards to `main` in merge commit `208695add50c1634fea345f9d5d600559daadc1c`. The `development` branch was then created from that exact verified main commit as the active working branch. Keep `main` as the default/release-integration branch and use `development` for ongoing implementation; historical feature/fix branches must not receive new work.

The consolidation was about preserving all accepted code, tests, assets and documentation, not making every old branch tip the new project. Several branch tips were older than 120 commits and contained stale copies of files that had since been changed on `main`; those tips were audited against their merged PRs and current source rather than merged wholesale.

## Integration ledger

| PR | Workstream | Outcome |
|---|---|---|
| [#1](https://github.com/blobbyofficial/fartclock/pull/1) | Windows installer, dashboard security and GitHub Actions reliability | Merged; merge commit `b94afbbf77a78269ba5ad5fbf6c5ec4a5413e015`. |
| [#2](https://github.com/blobbyofficial/fartclock/pull/2) | Release-readiness checklist and flexible scheduler timing | Merged; merge commit `fc2449ee9a99c1cc107245ceb3975be37b8694b0`. |
| [#3](https://github.com/blobbyofficial/fartclock/pull/3) | Runtime reliability and rapid repeated-playback fix | Merged; merge commit `baf713cbc03cfe0f4f2e4c4b20f519c18040307c`. |
| [#4](https://github.com/blobbyofficial/fartclock/pull/4) | Website, installer and separate host/Finder package/release engineering | Merged; merge commit `97269522d37b96c4d2723850ecaa300bc3ce9846`. |
| [#5](https://github.com/blobbyofficial/fartclock/pull/5) | Security, networking, Finder, dashboard and host Devices management | Merged; merge commit `b19fff3826e198db1d1446428ce643036b345063`. |
| [#6](https://github.com/blobbyofficial/fartclock/pull/6) | Host-only Manage devices tray menu shortcut | Merged; merge commit `a983b925fef1800edb8132f9b33e2624f6668a32`. |
| [#8](https://github.com/blobbyofficial/fartclock/pull/8) | Visual design system and original UI icons | Merged; merge commit `f91c51a20250b30b5ee3070460b3ebc784e73bba`. |
| [#9](https://github.com/blobbyofficial/fartclock/pull/9) | Retry-safe, manual-only Pages workflow and release hardening | Merged; merge commit `ce1b83a60c52c1abc0e91f9bff75b5e1bcbcfaf2`. |
| [#10](https://github.com/blobbyofficial/fartclock/pull/10) | Developer 4 integration audit and documentation reconciliation | Merged; merge commit `a7d57b7664545c601d724e8aa4d5ce1434be78de`. |
| [#11](https://github.com/blobbyofficial/fartclock/pull/11) | Host-only dashboard/core hardening, playback reliability, canonical icon parity and preview-release safeguards | Merged on 12 December 2026; merge commit `208695add50c1634fea345f9d5d600559daadc1c`. PR-head Linux and Windows checks passed; post-merge Linux and Windows checks passed on the merge commit. |
| [#7](https://github.com/blobbyofficial/fartclock/pull/7) | Older Developer 4 planning/documentation branch | Closed as superseded, not merged. The visual baseline and icons are in PR #8; the later checklist/report are in PR #10; the multi-chat plan was identical to the current main copy. No unique implementation was discarded. |

## Current branch model

- `main` is the repository default branch and release-integration baseline. The manual release workflow must continue to run from this default branch.
- `development` is the active implementation branch. It was created from verified merge commit `208695a` after PR #11 merged; it is not a replacement for `main`.
- Larger changes should use short-lived topic branches based on `development` and merge back into `development` after review and CI.
- The old developer workstream model remains retired. Do not create multiple permanent developer branches.
- Historical feature/fix refs are not active development bases and should not be deleted unless explicitly authorised and checked against the live remote branch list.

## How conflicts and history were handled

- Every integration was reviewed against the then-current `main`; old branch trees were not copied wholesale over newer files.
- For the security/dashboard integration, only the 17 unique implementation/documentation paths were carried over. The two documentation conflicts were initially kept at their newer main versions rather than replaced by stale branch copies.
- For the Windows Manage devices shortcut, the current `cmd/fartclock/main_windows.go` was edited selectively. The already-integrated tint-settings recovery callback was preserved instead of taking the older branch's version of that file.
- For release hardening, the current branch was refreshed onto the integrated main and only the ten intended workflow/README/checklist/status/report/script paths were overlaid.
- Integration commits used the latest main tree as their first parent and the source branch head as an additional parent where appropriate. Branch refs were advanced without force-pushing. This keeps the integrated mainline content and preserves source-branch ancestry.
- The two post-PR #4 commits on `work/chat-3-release-website` were reconciled into the later PR #9 README/checklist/status/progress updates. The old branch's stale application/workflow snapshots were not reintroduced.
- PR #7 was audited as documentation-only and closed because its design/checklist material was superseded by the merged design-system and later integration documentation.

## Current host-only security boundary

The Windows host currently serves plain HTTP. The integrated server now fails closed for non-loopback remote-controller API requests and both stages of pairing unless the request is TLS; attempts to enable remote control over HTTP are rejected. Host-management APIs remain loopback-only. The Devices view reports remote control as unavailable on the current HTTP-only listener and disables the relevant dashboard controls with an HTTPS-required explanation.

This means remote pairing and phone-as-controller functionality are unavailable in this build. It does **not** mean HTTPS exists or has been validated. A proper HTTPS listener, certificate provisioning/trust for supported devices, Windows trust-store ACL review and physical cross-device tests are future requirements. Finder remains discovery-only and grants no control.

## Verification recorded on the integrated PR heads

| PR | Exact tested head | CI | Windows package |
|---|---|---|---|
| #5 | `ecd45b6850f80d7158f61622224fcab6998bc750` | [48891484645 — passed](https://github.com/blobbyofficial/fartclock/actions/runs/48891484645) | [48891484758 — passed](https://github.com/blobbyofficial/fartclock/actions/runs/48891484758) |
| #6 | `0bb9edd3813977de2ad85fb7f05712d40bed3d40` | [48891855208 — passed](https://github.com/blobbyofficial/fartclock/actions/runs/48891855208) | [48891855236 — passed](https://github.com/blobbyofficial/fartclock/actions/runs/48891855236) |
| #9 | `bfc3224b112c7428ed1db337b1b3f17f13c55282` | [48892279692 — passed](https://github.com/blobbyofficial/fartclock/actions/runs/48892279692) | [48892279721 — passed](https://github.com/blobbyofficial/fartclock/actions/runs/48892279721) |

Earlier PR #10 checks and a successful Pages deployment were verified at the time of that integration. PR #9 now makes Pages deployment manual-dispatch only and uses run-attempt-specific artifact naming; no deployment was manually triggered during this consolidation. No public release was published.

These are hosted GitHub Actions checks. They do not replace physical Windows 11 testing, live tray verification, clean-machine installer/update/uninstall testing, real Wi-Fi/Ethernet discovery tests, final creator-supplied assets, code-signing or Defender/SmartScreen review. The `github-pages` environment's required-reviewer protection is a repository setting and still needs owner verification before a future deployment.

## Historical remote branches audited

The following non-main refs were audited. Their accepted work is present in `main`, or (for the Developer 4 planning branch) was explicitly superseded as described above. They must not be used as a new development base.

- `feature/release-readiness-and-scheduler` — PR #2 merged.
- `fix/reliability-actions-pages` — PR #1 merged.
- `plan/developer-4-ui-ux` — PR #7 closed as superseded.
- `work/chat-1-host-device-menu` — PR #6 merged.
- `work/chat-1-runtime` — PR #3 merged.
- `work/chat-2-network-dashboard` — PR #5 merged.
- `work/chat-3-release-hardening-followup` — PR #9 merged.
- `work/chat-3-release-website` — PR #4 merged; its two later documentation commits were reconciled in PR #9.
- `work/chat-4-integration-audit` — PR #10 merged.
- `work/chat-4-visual-ux` — PR #8 merged.

## Remote branch deletion

Older cleanup notes refer to a previous branch inventory and should not be used as a current delete list. The active `development` branch must be retained. At the PR #11 integration point, the live repository branch inventory contained `main`, `development`, `feature/minimal-fartclock-homepage` and `fix/host-only-dashboard-access`. The last two refs are historical snapshots, not development bases. No branch was deleted during this integration; any future cleanup must first re-read the live remote branch list and must never delete `main` or `development`.


## Final main-branch check

The integration code was verified on the exact refreshed PR heads listed above. The first consolidation-document commit `d44299d07727874dcc836103a8091c79cebfa468` also passed main-branch CI: [run 48892908752](https://github.com/blobbyofficial/fartclock/actions/runs/48892908752). The Windows package workflow was not triggered for that documentation-only commit; the latest code-bearing PR #5, #6 and #9 heads each passed their own Windows package workflow, as listed above. The subsequent checklist/security copy edits changed documentation only and did not modify application source, tests, installer inputs or workflows.
