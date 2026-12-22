# FartClock — Manual orientation, zoom and DPI QA

**Status:** Not yet physically verified. This procedure is deliberately separate from the automated Chromium viewport and device-pixel-ratio tests.

## Scope

Run this on supported Windows versions with both FartClock Victim and FartClock Villain installed. The Chromium tests emulate CSS viewport dimensions and device-pixel ratios; they do not prove how native browser zoom, Windows display scaling, monitor changes or physical rotation behave on a real desktop.

## Test setup

Record the Windows version/build, monitor make/model and native resolution, display scale, browser name/version, and whether Victim or Villain is under test. Use a clean test profile where practical. Keep the dashboard open while changing each setting so live resize/DPI transitions are exercised as well as fresh launches.

## Orientation and window resizing

For both apps:

1. Set the display to landscape and open every dashboard section.
2. Change Windows display orientation to portrait, apply the change, and check that navigation and controls remain visible and usable.
3. Return to landscape.
4. Resize the browser window repeatedly across narrow, medium and wide dimensions, including a short landscape window and a tall portrait window.
5. Move the window between monitors with different resolutions or scale factors, where available.
6. Confirm there is no clipped navigation, unreachable page, horizontal page overflow, overlapping controls, or content that requires an unintended zoom-out.

## Browser zoom

At each zoom level, repeat the checks for Overview, Triggers, Schedule, Sound Library, Screen & audio, Startup, Updates, Activity and (on the host) Devices:

- 100%
- 125%
- 150%
- 175%
- 200%

Confirm text remains readable, inputs/selects remain usable, buttons remain reachable, and important warnings or error messages are not clipped. Verify that horizontal scrolling is limited to intentional strips (such as the compact navigation) rather than the whole page.

## Windows display scaling / DPI

Repeat the same checks with Windows **Settings → System → Display → Scale** at each scale available on the test hardware, aiming to cover:

- 100%
- 125%
- 150%
- 175%
- 200%

After changing scale, check both an already-open dashboard and a newly opened dashboard. If multiple monitors have different scales, move the window between them and check again. Confirm the browser reports sensible dimensions and text/control sizes; do not infer this from Chromium's emulated `devicePixelRatio` alone.

## Text enlargement and accessibility

Use Windows text-size/accessibility settings to enlarge text, then check headings, labels, field descriptions, warnings, dialogs, toasts and long device/sound names. Confirm controls do not overlap and that keyboard focus remains visible. Run a keyboard-only pass and, where available, a screen-reader pass.

## Recording results

For every test run, record:

- Victim or Villain
- Windows version/build
- Monitor resolution and orientation
- Windows scale percentage
- Browser and version
- Browser zoom percentage
- Test date
- Pass/fail for navigation, page overflow, control visibility, text readability, form operation and keyboard access
- Screenshot or a clear description for each failure

Do not mark the physical DPI/zoom checklist item complete until both applications have been checked on actual Windows displays at the scales and zoom levels above. Automated viewport/DPR checks are supporting evidence only.
