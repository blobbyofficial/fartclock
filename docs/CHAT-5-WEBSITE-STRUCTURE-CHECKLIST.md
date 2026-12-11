# Developer 5 — Public Website Structure & Content

**Canonical repository:** https://github.com/blobbyofficial/fartclock  
**Canonical branch:** `main`  
**Primary ownership:** `docs/index.html` only, unless the project owner explicitly expands scope.

Read [DEVELOPMENT-WORKFLOW.md](DEVELOPMENT-WORKFLOW.md) first. It is the authoritative source for branch rules, ownership boundaries and integration policy.

## Objective

Build the public FartClock landing page around one clear question:

**Are you the Victim or the Villain?**

- **Victim** — the Windows host application installed on the computer that will play sounds.
- **Villain** — the separate Finder/console application used to discover a FartClock host. Discovery does not grant control; host approval and the actual security model must be described accurately.

The two choices should be the main focus of the page. Keep the page simple, responsive and accessible. Each choice should have a short explanation and a download action whose enabled/disabled state is controlled by Developer 3's release loader.

## Ownership boundary

- **You own:** public landing-page HTML structure, semantic markup, wording and content hierarchy in `docs/index.html`.
- **Developer 3 owns:** `docs/site.js`, release-loader logic, manifests, download validation, release workflows, installer and release engineering.
- **Developer 4 owns:** `docs/site.css`, icons, visual styling, effects and presentation.
- Do not change the release loader, download validation, CSS, icon assets, installer or workflows.
- Preserve every existing ID, class, `data-*` attribute, link relationship and accessibility hook used by Developer 3's JavaScript or Developer 4's CSS. Inspect those files before changing HTML.
- If an HTML change genuinely requires a JavaScript or CSS contract change, document the exact requirement and ask the project owner to coordinate it. Do not make the other developer's changes yourself.

## Integrated website baseline

The initial public website implementation from PR #4 has been merged into `main` (merge commit `97269522d37b96c4d2723850ecaa300bc3ce9846`). The old instructions below that say PR #4 is pending are superseded.

For any future content or structure change:
1. Fetch the latest `main` and create a fresh short-lived branch from it.
2. Read the current `docs/index.html`, `docs/site.js` and `docs/site.css`.
3. Keep ownership to `docs/index.html`; do not edit release-loader code or presentation styles.
4. Preserve existing IDs, classes, `data-*` attributes and accessibility hooks used by the loader and stylesheet.
5. Open a focused PR to `main`; do not create a competing copy of the page or work on a historical developer branch.

## Required page content

- Clearly introduce FartClock in one short sentence.
- Ask the Victim/Villain question near the top of the page.
- Give the two choices equal prominence.
- Explain each role accurately in one or two short sentences.
- Provide a clear download action for each role.
- Make unavailable downloads visibly unavailable without suggesting that a release exists.
- Keep the footer small and useful (documentation, support, version/release status as appropriate).
- Avoid a large navigation system, long feature catalogue or unrelated sections that bury the two choices.

## Download and security rules

- Never invent download URLs or link directly to build artifacts.
- Never bypass or duplicate Developer 3's release-loader validation.
- Never enable a download when the expected release asset is absent or invalid.
- Never imply that Finder discovery automatically grants control.
- Do not claim remote pairing or LAN control is secure unless the current transport and authentication design has actually been validated.
- No public release or deployment is part of this assignment.

## Validation

- Run the existing website checks and browser regression suite after HTML changes.
- Verify both download actions still connect to the existing release loader.
- Check semantic headings, landmarks, accessible link names, keyboard order and visible focus.
- Check the page at mobile, tablet and desktop widths; avoid horizontal overflow.
- Verify no JavaScript console errors, missing assets or broken links.
- Do not edit Developer 3's test scripts or Developer 4's CSS to make tests pass. Report genuine test gaps to the owner.

## Completion report

Update this checklist and create/update `docs/developer-reports/DEVELOPER-5-PROGRESS.md` with:
- exact branch and commit;
- changed files;
- implemented content/structure;
- tests and browser widths checked;
- accessibility checks performed;
- remaining issues and any manual review still needed.

Open a focused PR targeting `main`. Do not merge it yourself, update another developer's branch, or publish a release.
