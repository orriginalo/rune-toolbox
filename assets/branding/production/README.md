# Rune Toolbox icon assets

Approved mark: option A, regular hexagon with two opposite corner cuts and the original inner T. Master: rune-toolbox.svg (copied from ../tool-core-refinement/01-two-cuts.svg).

Application: app-icon.svg uses the approved geometry with a tighter 216×216 viewBox (20,20), enlarging the mark by 18.5% and leaving ~1.9% vertical clear space. It renders to full-colour transparent appicon.png (1024px), generated Windows ICO / macOS ICNS from build/appicon.png. macOS Icon Composer also uses this mark.
Tray: the same geometry in a single colour, dark for the light system theme and light for the dark system theme; rendered at 64px and resized by the native tray backend. No square tile, shadows or glow.

To regenerate: render these SVGs with the logo-design render_png.py helper (1024 for app-icon.svg, 64 for tray), then run `wails3 task common:generate:icons`. build/appicon.png is the build pipeline source; tray PNGs are embedded by tray_icon.go. Keep the approved geometry in sync if the master is changed.
