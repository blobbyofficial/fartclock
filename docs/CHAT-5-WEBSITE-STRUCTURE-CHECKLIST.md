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

## Important starting dependency

The initial public website implementation is currently in Developer 3's PR #4 and is not yet integrated into `main`.

**Do not edit `docs/index.html` until PR #4's website baseline has been merged into `main`.** Before beginning:
1. Fetch the latest `main`.
2. Confirm the PR #4 website implementation is present in `main`.
3. Read the current `docs/index.html`, `docs/site.js` and `docs/site.css` from `main`.
4. Start a fresh short-lived branch from that latest `main`.

If PR #4 has not merged, work only on a written content proposal or audit in a separate Markdown file; do not create a competing homepage implementation.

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
