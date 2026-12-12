# FartClock UI/UX design system

**Owner:** Developer 4 — Visual UI, icons & UX  
**Status:** working baseline; values are grounded in the current dashboard stylesheet on `main`. This document describes intended conventions, not a claim that every surface currently conforms.

## Design direction

Keep FartClock's warm, dark utility identity: restrained surfaces, muted gold actions and clear typography. The product can be playful in copy without making its controls noisy or ambiguous. Readability, predictable interaction and accessibility outrank decorative effects.

## Foundations

### Colour tokens

The dashboard currently defines these values:

| Token | Value | Use |
|---|---|---|
| `--bg` | `#11110f` | Page background |
| `--panel` | `#1a1a17` | Cards and panels |
| `--panel2` | `#20201c` | Raised/secondary surfaces |
| `--line` | `#30302a` | Borders and separators |
| `--text` | `#f5f1e6` | Primary text |
| `--muted` | `#a5a093` | Secondary text |
| `--dim` | `#777469` | Tertiary text only; not essential instructions |
| `--accent` | `#e8b84f` | Primary action and accent |
| `--accent2` | `#f2cf7b` | Active/highlighted content |
| `--green` | `#82c79a` | Positive status, paired with text/icon |
| `--red` | `#df8276` | Error/danger status, paired with text/icon |

Use semantic warning and neutral tokens only when a real component needs them. Do not assume the existing foreground/background combinations pass WCAG contrast; calculate and verify each rendered pairing before claiming compliance. Do not use colour as the only status cue.

The public site has a related but not identical palette. Prefer aligning its visual intent rather than blindly replacing its existing variables while its owner is still changing the stylesheet.

### Typography

- Use system UI fonts for the dashboard and avoid remote font dependencies.
- Preserve a clear hierarchy: page title, section title, component title, body, helper text.
- Body and instructions must remain comfortably readable at browser zoom and narrow widths.
- Reserve uppercase, tracked micro-labels for short metadata; never use them for paragraphs or critical instructions.
- Avoid relying on font weight or colour alone to communicate state.

### Spacing, shape and elevation

Use a consistent 4 px base spacing rhythm. Common spacing steps: 4, 8, 12, 16, 20, 24, 32 and 40 px. Equivalent components should share padding, radius and border treatment. Prefer a single clear panel boundary over nested decorative cards. Shadows should establish layering, not simulate depth everywhere.

### Interaction states

- **Primary action:** one visually dominant action per view, with a clear text label.
- **Secondary action:** lower emphasis without looking disabled.
- **Destructive action:** explicit wording and distinct treatment; confirmation only when the underlying behaviour already requires it.
- **Form controls:** persistent visible labels, clear focus, and distinguishable disabled/read-only states.
- **Status:** concise text plus an optional consistent icon; colour is supplementary.
- **Loading:** communicate what is loading and avoid indefinite ornamental animation.
- **Success/error:** readable, persistent enough to understand, and never conveyed only through colour.
- **Empty state:** explain what is absent and the next useful action without inventing data.
- **Touch:** controls should have a practical target of at least 40–44 CSS px where layout permits.

### Focus and keyboard

All interactive elements need a clearly visible `:focus-visible` treatment with sufficient contrast against adjacent surfaces. Do not remove browser outlines without a stronger replacement. Preserve DOM focus order and avoid hover-only information. Focus indicators must not be clipped by overflow containers.

## Icon system

Original UI artwork lives in `web/icons/`; public-site UI artwork lives in `docs/assets/ui/`. These are separate from the product/mascot mark in `assets/icon.svg`.

- Use self-contained SVG with `viewBox="0 0 24 24"`, no scripts, external references, embedded raster images or filters.
- Use a consistent rounded-line style, nominal 1.8 px stroke, rounded caps/joins and `fill="none"` unless a purposeful filled state is needed.
- Use `currentColor` so the owning surface controls colour.
- Keep optical size consistent at 16, 20, 24 and 32 px; check small-size legibility.
- Icons supplement visible labels; do not replace the accessible name of a control.
- Decorative icons should be marked `aria-hidden="true"` when the owning developer integrates them into markup.
- Do not introduce third-party icon packs or external icon CDNs.
- Do not replace the mascot, app/Finder brand icon, provisional sound or other creator-supplied assets.

The initial icon set includes: activity, clock, keyboard, mouse, audio, monitor, settings and network. File names are kebab-case and stable; preserve the same artwork across the dashboard and public site where it is reused.

## Motion

- Use short, purposeful transitions for hover, focus and state changes.
- Avoid looping decoration, flashing, shaking, parallax and large motion.
- Never make animation the only indicator of success, danger, connection or selection.
- Under `prefers-reduced-motion: reduce`, remove non-essential transitions/animations and disable smooth scrolling where controlled by the stylesheet.
- Motion must not delay interaction or obscure content.

## Responsive layout

Design from the narrow layout upward. Test at 320, 360 and 390 px, landscape phone, tablet and desktop. At narrow widths:
- Avoid fixed-width content columns and clipped form controls.
- Collapse multi-column grids before labels or controls become cramped.
- Let long addresses, filenames and status text wrap safely.
- Keep navigation reachable without requiring hover.
- Preserve logical reading order and avoid horizontal page scrolling.
- Check browser zoom and text enlargement, not only device emulation.

## Surface roles

- **Dashboard:** efficient local control; dense settings must remain readable and grouped by task.
- **Public website:** clear product/onboarding explanation and release availability; do not imply downloads are available when disabled.
- **Installer:** modest, native-looking setup presentation; avoid extra pages and misleading progress/security claims.
- **Finder and tray:** follow Windows conventions; visual recommendations only. Their owning developers retain implementation.
- **Screen/audio effects:** controls and explanatory text should make settings understandable without changing effect behaviour.

## Ownership and integration

Developer 4 owns presentation-only CSS and UI icon files listed in `docs/CHAT-4-UI-UX-CHECKLIST.md`. HTML, JavaScript, server/runtime behaviour, installer logic and release workflows remain with their existing owners. Do not edit dashboard CSS until PR #5 is merged or website CSS until PR #4 is merged. Keep canonical and embedded dashboard CSS byte-identical after any permitted stylesheet work; do not modify the sync script.

## Verification standard

Record automated checks separately from manual visual checks. At minimum verify viewport widths, keyboard focus, reduced motion, text/control contrast, icon loading, console errors and canonical/embedded CSS equality. A source-level check is not proof of physical Windows behaviour. Never claim a manual check that was not performed.


## Initial palette contrast measurements

WCAG relative-luminance contrast ratios were calculated from the documented hex tokens (rounded to two decimals). These are token-pair measurements, not a complete audit of every rendered component or opacity/overlay combination.

| Foreground | On page `#11110f` | On panel `#1a1a17` | On panel2 `#20201c` |
|---|---:|---:|---:|
| Text `#f5f1e6` | 16.75:1 | 15.45:1 | 14.48:1 |
| Muted `#a5a093` | 7.25:1 | 6.69:1 | 6.27:1 |
| Dim `#777469` | 4.04:1 | 3.73:1 | 3.49:1 |
| Accent `#e8b84f` | 10.26:1 | 9.47:1 | 8.87:1 |
| Accent light `#f2cf7b` | 12.59:1 | 11.62:1 | 10.89:1 |
| Green `#82c79a` | 9.53:1 | 8.79:1 | 8.24:1 |
| Red `#df8276` | 6.83:1 | 6.31:1 | 5.91:1 |

**Confirmed dashboard source uses:** the canonical dashboard stylesheet currently applies `--dim` to `.stat-card small`, `.quick-tile small`, `.hint`, `.sound-meta small` and `.event-time`. Several of these are rendered inside panel/card surfaces, where the measured token is below 4.5:1. The footer also uses `--dim` on the page background (4.04:1), which is still below 4.5:1 for normal-size text. These are concrete source-level findings, not a claim about every runtime state. Dashboard CSS cannot be edited until PR #5 merges; the planned fix is to replace essential small-copy uses with a measured passing token such as `--muted`, then verify the actual rendered surfaces.

**Finding:** the dim token passes the 4.5:1 normal-text threshold on the page background only, and falls below it on both panel surfaces. Do not use `--dim` for essential small/normal-size text on panels. Prefer `--muted` for essential secondary copy; reserve `--dim` for non-essential decoration or large text only after checking its actual background. This does not establish that all other component combinations pass; measure focus rings, borders, disabled controls, icon strokes and translucent states separately.


### SVG colour integration caveat

The supplied SVG files use `stroke="currentColor"` (and selected filled details use `fill="currentColor"`). This inherits the surrounding text colour when SVG markup is inlined in the document, but an SVG loaded as an external image through `<img src="…">` does **not** inherit the host element's CSS `color`. Do not assume that setting `color` on an image's parent will recolour the file.

When the owning HTML developer integrates the artwork, use either:

1. Inline the SVG markup so `currentColor` inherits naturally, retaining an accessible label on the control and `aria-hidden="true"` on decorative artwork; or
2. Use the external SVG as a CSS mask and set the mask element's `background-color: currentColor` (including the `-webkit-mask` equivalent where needed). A mask uses the SVG's alpha silhouette rather than relying on inherited SVG stroke colour.

Do not change SVG strokes to hard-coded colours merely to make an `img` appear correctly. Verify actual browser support and contrast after integration.

## Public homepage reference override — 12 December 2026

The public homepage now follows the project owner's supplied minimal white reference, rather than the earlier dark marketing-page treatment. This is a deliberate surface-specific override and does not change the dashboard's dark utility design system.

- Use a pure white page with black Arial regular text.
- The central single-line question uses a 100 px desktop base size; the two red download words use 120 px.
- Keep the question centred in the available page area. On smaller viewports, scale the type down to prevent horizontal overflow rather than introducing extra sections or cards.
- Use Arial Narrow for the small footer, with a fine full-width top border and the copyright label aligned left.
- Apply the pointer-weight effect per character: the character under the pointer uses weight 700, the two characters either side use 600, the next three either side use 500, and all other characters remain 400. Reset the effect when the pointer leaves; honour reduced-motion preferences.
- Apply the same interaction to the footer text. Keyboard focus on an enabled download link should expose the same weight feedback and a visible focus indicator.
- Keep the two red words visible when releases are unavailable, but do not give either an href or keyboard activation. Enable them only when the latest official release contains the exact host Setup package, Finder ZIP and checksum file from the same release.
- The first-alpha Villain package is FartClock Finder and is discovery-only. The word is a visual role label, not a claim that remote control or pairing is available. Remote control remains unavailable until a secure HTTPS/certificate-trust design is implemented and tested.
