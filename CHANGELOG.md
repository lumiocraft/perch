# Changelog

## 1.3.0 - 2026-12-03

Name cleanup. No behaviour change in perching, flying or chirping.

- Dropped the "Lumio" prefix everywhere: exe and ZIP are `perch`, window title, tray tip and menu say Perch, the command is `cmd/perch`, the autostart value is `Perch`, settings live in `%AppData%\Perch`, and the CI snapshot variable is `PERCH_SNAPSHOT`.
- First run copies settings from the old folder (never overwrites a newer file, never deletes the old one) and moves the old autostart entry. Covered by a test.
- Removed the shop links footer from the README.
- Added an `evidence` workflow that captures real Windows screenshots to a `ci-evidence` branch.

## 1.2.1 - 2026-12-01

Restyle. Perching, flying and chirping are unchanged.

- Birds renamed and recolored, warm or green only: Blue is now Sparrow (brown), Mint is now Olive (green), Plum is now Rose (pink). Raven loses its violet sheen and purple beak. Snow is cream instead of blue-white. A saved old bird name falls back to Robin.
- Music notes are amber instead of indigo.
- Removed the translucent wing shadow and cheek. They are solid colors now.
- README images redrawn on a warm cream stage with an exact-color GIF palette (no dithering). The old real-window screenshot is removed because it showed the old look.

## 1.2.0 - 2026-11-30

- Two darker birds: Raven (black with a violet sheen) and Ember (charcoal firebird). Eight birds now.

## 1.1.0 - 2026-11-30

- Two new birds: Plum (purple martin) and Snow (white dove). Six birds now.

## 1.0.0 - 2026-11-30

First release.

- Four birds: Robin, Blue, Sunny and Mint, all original art drawn in code.
- Perches on the title bar of the foreground window and rides along when the window moves.
- Flies to the new title bar when you switch windows, with an eased arc and flapping.
- Click to chirp: hop, song and floating music notes.
- Idle life: blinking, preening, gentle bobbing, and a nap after a long quiet spell.
- Tray menu: bird, size, move along the title bar, pause, start with Windows, quit.
- Remembers bird, size and position between runs.
- Pure Go, no cgo, no third-party runtime, no network.
