# FartClock — Single-Developer Workflow

**Repository:** https://github.com/blobbyofficial/fartclock  
**Default/release-integration branch:** `main`  
**Active development branch:** `development`  
**Active development model:** one sole lead developer with responsibility for the complete product.

## Source of truth

- `main` remains the default branch and release-integration baseline. `development` is the active working branch for ongoing implementation.
- The sole active assignment is [MASTER-DEVELOPER-ASSIGNMENT.md](MASTER-DEVELOPER-ASSIGNMENT.md).
- The sole active progress record is [MASTER-DEVELOPMENT-STATUS.md](MASTER-DEVELOPMENT-STATUS.md).
- Existing project references remain useful: [BRANCH-CONSOLIDATION.md](BRANCH-CONSOLIDATION.md), [PROJECT-READINESS-CHECKLIST.md](PROJECT-READINESS-CHECKLIST.md), [RELEASE-CHECKLIST.md](RELEASE-CHECKLIST.md), [UI-UX-DESIGN-SYSTEM.md](UI-UX-DESIGN-SYSTEM.md), [REPOSITORY-SETUP.md](REPOSITORY-SETUP.md) and [SECURITY.md](../SECURITY.md).

## Working rules

1. Start from the latest `development`; inspect the branch head and working tree before editing.
2. Commit focused, reviewable changes directly to `development` for small tasks. Use a short-lived topic branch from `development` and open a pull request back to `development` for larger or risky changes.
3. Promote a reviewed, CI-passing `development` state into `main` with a pull request when it is ready for release integration. Never force-push shared history or overwrite unrelated work.
4. Inspect existing implementations before replacing them. Preserve integrated functionality.
5. Add or update tests for behavioural changes and run relevant checks before requesting review.
6. Review the complete diff, generated/embedded asset parity and security implications.
7. Do not claim a task is complete until its implementation and appropriate verification are complete.
8. The project owner controls integration and public release approval. Do not publish releases or production deployments without explicit approval.
9. Keep [MASTER-DEVELOPMENT-STATUS.md](MASTER-DEVELOPMENT-STATUS.md) current. Do not create per-developer reports, separate workstream checklists or routine handoff documents.
10. Do not recreate the retired multi-developer branches or workstream model.

## Integration checks

Before a pull request is ready:
- Confirm it is based on current `development`.
- Review all changed files and ensure unrelated work is preserved.
- Run relevant tests, builds and CI workflows.
- Confirm source and embedded copies remain synchronized.
- Document remaining physical Windows or clean-machine checks.
- Preserve the current fail-closed HTTP security boundary: remote pairing and non-loopback controller API access must not be enabled over plain HTTP; host-management APIs remain loopback-only.

After integration into `development`, verify its new head and push-triggered checks. When promoting to `main`, verify the merge commit and its checks as well. Branch cleanup is separate and must never remove `main` or `development`.

## Release boundary

A successful merge or CI run does not itself establish release readiness. Review the project and release checklists, record outstanding physical validation and obtain explicit owner approval before publishing anything publicly.
