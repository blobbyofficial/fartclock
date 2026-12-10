# FartClock UI/UX design system

**Status:** initial guidance for Developer 4; values are based on the current dashboard source, not a claim that every surface already conforms.

## Design direction

FartClock currently uses a warm, dark interface with a muted gold accent. Keep that identity: playful copy can sit inside a restrained utility interface. Prioritise readability and predictable interaction over decorative effects.

## Existing palette baseline

| Token | Current value | Intended use |
|---|---|---|
| `--bg` | `#11110f` | Main page background |
| `--panel` | `#1a1a17` | Cards and panels |
| `--panel2` | `#20201c` | Raised/secondary surfaces |
| `--line` | `#30302a` | Subtle borders and separators |
| `--text` | `#f5f1e6` | Primary text |
| `--muted` | `#a5a093` | Secondary text |
| `--dim` | `#777469` | Tertiary text; check contrast before use for essential information |
| `--accent` | `#e8b84f` | Primary action/accent |
| `--accent2` | `#f2cf7b` | Highlighted text and active states |
| `--green` | `#82c79a` | Positive state, paired with a text label/icon |
| `--red` | `#df8276` | Error/disabled state, paired with a text label/icon |

Do not assume the existing combinations automatically pass contrast requirements. Check actual foreground/background pairs before declaring compliance. Add semantic warning and neutral tokens only when a real component needs them.

## Typography and layout

- Prefer the system UI font stack; do not introduce a remote font dependency.
- Use a clear hierarchy: page heading, section heading, component title, body, helper text.
- Avoid very small text for instructions or status. Tertiary text must not contain essential instructions.
- Keep a consistent spacing scale and apply it across dashboard cards, forms, navigation and dialogs.
- Use consistent corner radii and border strengths for equivalent component types.
- Keep responsive layouts fluid. At 320 px, preserve readable labels and functional controls instead of squeezing desktop grids.

## Components

- **Primary button:** reserved for the main action in a view; clear text label, visible hover/focus/pressed states.
- **Secondary button:** lower visual emphasis, but still clearly interactive.
- **Danger action:** distinguish destructive actions by text and visual treatment; do not rely on red alone.
- **Form controls:** labels remain visible; focus is obvious; disabled and read-only are distinguishable.
- **Cards/panels:** group related settings; avoid excessive nested cards and decoration.
- **Status:** pair colour with readable text and, where helpful, a consistent icon.
- **Toast/feedback:** concise, understandable, non-blocking; important errors must remain visible long enough to read.
- **Empty state:** explain what is absent and the useful next action, without pretending that data exists.
- **Loading state:** explain what is happening; avoid indefinite decorative animation.

## Icons

- Prefer original local SVG artwork with consistent viewBox dimensions and stroke style.
- Keep line weight and optical size consistent across navigation/actions.
- Use icons as supplementary cues, not replacements for visible labels on important controls.
- Use decorative SVGs with `aria-hidden="true"` when markup is integrated by its owning developer.
- Avoid mixing filled, outlined and emoji-style glyphs without a clear purpose.
- Keep the FartClock mascot/brand mark separate from the functional icon set.

## Motion and effects

- Use motion only to explain a state change or provide brief interaction feedback.
- Respect `prefers-reduced-motion: reduce` and remove non-essential transitions/animations in that mode.
- Do not use looping, flashing, shaking or large parallax effects.
- Never make an effect the only indicator of success, danger, connection or selection.
- Keep motion short and restrained so that it does not delay controls or reduce accessibility.

## Accessibility and responsive behaviour

- Preserve keyboard access, visible focus, meaningful labels and logical reading/focus order.
- Check contrast of text, icons, borders and controls in their real contexts.
- Do not communicate meaning using colour alone.
- Keep touch controls comfortably usable and avoid tiny icon-only hit areas.
- Test 320 px, 360 px, 390 px, landscape phone, tablet and desktop.
- Check zoom/reflow and avoid horizontal scrolling for ordinary page content.

## Surface consistency

Dashboard, public site and installer should feel like one product, but they have different jobs:

- Dashboard: efficient local control; dense settings must remain readable.
- Public site: explain the product and two roles, then clearly show release availability.
- Installer: straightforward, native setup; avoid marketing copy and unnecessary wizard steps.
- Finder and tray: follow native Windows conventions and clearly explain selection/errors; runtime owners retain implementation.

This document is a baseline, not a reason to restyle everything at once. Make focused, testable changes and update these tokens only when implementation evidence supports the change.
