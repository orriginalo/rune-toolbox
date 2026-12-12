# DESIGN.md — Design System & UI Guidelines

## 1. Philosophy & Reference
Desktop system utility hub inspired by **Microsoft PowerToys**, **Linear**, and **Raycast**.
- **Tone:** Calm, utilitarian, high-density, minimalist dark UI.
- **Depth strategy:** Flat surfaces separated by crisp `1px` hairline borders. **No drop shadows**, no decorative glassmorphism, no neon glows. Notification cards alone may use a subtle 8px backdrop blur over near-opaque `#16161B` (0.17.0).
- **Anti-AI-Slop Rules (STRICT):**
  - NO decorative background gradients, radial glows, or animated blobs. Module banner images may use neutral gradient overlays fading into the workspace at the top and bottom for readability.
  - NO oversized padding (`p-8`, `gap-8`) or bloated hero sections.
  - NO overly rounded bubbly cards (`rounded-2xl`, `rounded-3xl`). Max radius is `8px` (`rounded-lg`) for containers and `6px` (`rounded-md`) for inputs/buttons.
  - NO decorative charts, fake metrics, or unnecessary badges.

## 2. Color Palette (Tailwind v4 `@theme`)

```css
@theme {
  /* Surfaces */
  --color-bg-base: #0E0E11;        /* Main workspace background */
  --color-bg-sidebar: #131317;     /* Left navigation rail */
  --color-bg-surface: #16161B;     /* Cards, input fields, panels */
  --color-bg-hover: #1E1E25;       /* Hover state for list items / buttons */
  --color-terminal: #0A0A0D;      /* Console background */

  /* Borders */
  --color-border-subtle: #24242C;  /* Default 1px structural dividers */
  --color-border-strong: #32323E;  /* Focused inputs, active card edges */

  /* Text */
  --color-text-primary: #EDEDEF;   /* Main headings & labels */
  --color-text-secondary: #8E8E98; /* Descriptions, metadata */
  --color-text-muted: #5A5A64;     /* Placeholders, disabled text */

  /* Accent (Muted Indigo) */
  --color-accent: #5E6AD2;         /* Primary buttons, active toggle, focus ring */
  --color-accent-hover: #6C77E0;
  --color-accent-subtle: #5E6AD21F;/* Active sidebar item tint */

  /* Semantics (Strictly for status, never decoration) */
  --color-status-ok: #22C55E;      /* Running service dot, success state */
  --color-status-warn: #EAB308;    /* Warning / pending state */
  --color-status-err: #EF4444;     /* Errors, destructive actions */
}
```

## 3. Typography
- **UI Font:** `IBM Plex Sans`, system-ui, sans-serif. Base size `13px` (`text-[13px]`), line-height `1.45`.
- **Monospace Font:** `JetBrains Mono`, monospace — strictly for logs, file paths, versions, and CLI arguments (`12px`).
- **Weights:** 400 for body text and status captions, 500 for controls and action titles, 600 for the app name and module title. Bundle Latin and Cyrillic font subsets locally.
- **Headings:**
  - Module title: `18px`, `font-semibold`, tight tracking (`tracking-tight`).
  - Section headers: `11px`, `uppercase`, `tracking-wider`, `text-text-secondary`, `font-medium`.

## 4. Window & Layout Structure

- **Window:** Frameless at creation in Wails. Default size 960x640, minimum 760x520. Resizable from all four edges and all four corners, including next to scrollable content and embedded module iframes. On Windows, use WebView2 composition hosting for native resize-border hit testing.
- **Titlebar:** 36px high. Rune Toolbox and v0.1.0 appear at the left, with Minimize, Maximize/Restore and Close to Tray controls at the right. Double-clicking the draggable titlebar area also toggles Maximize/Restore; links and buttons are excluded. Maximization keeps the titlebar and Windows taskbar available. The title and remaining free space form the drag region. Window controls use a separate non-draggable region.
- **Two-Column Layout:**
  1. **Left Sidebar (220px fixed width):**
     - Scrollable module list starts below the titlebar without a redundant section label. Navigation padding is 10px vertically / 8px horizontally.
     - Module rows are 38px high, separated by 2px, with fixed columns: 14px drag handle, 16px Lucide icon, flexible single-line label, 6px status slot; gaps8px. Use optional manifest short_name with name fallback. Ellipsis handles long labels, full name remains in the tooltip and accessible label. Active items use bg-accent-subtle and text-text-primary.
     - Drag handles reserve their width but appear only on row hover, keyboard focus or active drag, with a 120ms opacity transition. Touch devices show them continuously. Footer controls align with the icon/text columns. Reduced-motion disables the fade.
     - Service and hybrid modules show a 6px status dot, green for running, grey for stopped, red for an error.
     - Utility modules show a yellow dot only while a task is executing. Their idle and completed states omit the dot.
     - Pinned bottom controls are «Обновить модули» with RefreshCw and «Настройки» with the Settings gear.
  2. **Right Workspace (fluid width, independently scrollable):**
     - **Module Header:** Module name at 18px and a one-line description. Module identity comes from the title and optional banner. The Lucide module icon belongs in the sidebar.
     - **Banner:** An optional manifest banner covers the combined title, description and section-navigation area. Use object-fit cover, aligned right and vertically centered. Neutral top and bottom gradient overlays fade into the workspace and preserve text readability. Telegram Control uses its supplied Telegram illustration.
     - **Section Navigation:** Compact segmented control with Lucide icons and Russian labels «Действия», «Настройки», «Консоль». Actions appear when the module exposes actions. Active segments use a neutral raised surface and a thin border.
     - **Service Controls:** Status caption and Start/Stop toggle follow the segmented control on the same row, outside its border. The row can wrap when space is limited.
     - **Utility Status:** Task feedback appears in the compact progress area. The module header omits the idle «Готов» indicator.
     - **Content:** 24px horizontal gutters, reduced to 16px for narrow previews. Action and settings rows use 16px horizontal padding.
     - **Workspace Bottom:** The content area extends to the bottom of the window. Routine refresh feedback stays with the refresh control.

The titlebar brand has a 2px downward optical offset to center the IBM Plex Sans / JetBrains Mono glyphs against the window controls. The author link has a local -2px optical offset to align its smaller text with the name/version while preserving the 24px link target. The titlebar brand includes the name and version followed by a quiet `by runedeluxe` link to `https://github.com/orriginalo`. Reveal the link on brand hover or keyboard focus with a 200ms opacity transition, reserving its space to avoid layout shifts. The link opens in the system browser and is excluded from window dragging; reduced-motion disables its transition.

### Module focus mode (0.10.0)

On «Интерфейс» and «Виджет», a small Lucide Maximize button sits at the right of the navigation row. Focus mode collapses the sidebar from 220px to zero and the complete masthead (banner, title, navigation and service status) to zero height over 200ms. The embedded interface fills the workspace below the 36px titlebar. Keep the iframe mounted and its source unchanged throughout the transition. In the titlebar, replace the brand with «← Назад», the module name and an accessible live status dot; retain window dragging and Minimize/Close controls. Return restores the layout and keyboard focus to the expand button. Collapsed controls are inert. Focus mode resets on module/section changes and does not persist across launches; reduced-motion disables its transitions.

## 5. Components & Controls

- **Icons:** lucide-vue-next, stroke width 1.75. Navigation icons are 16px, action icons are 18px.
- **Segmented Control:** Outer radius 8px, inner radius 5px, 3px inset, 2px gap. Segments are 28px high with 12px text and a 6px gap between icon and label. Keyboard navigation supports arrows, Home and End.
- **Status Captions:** Secondary text, IBM Plex Sans, 12px, weight 400, with a 6px semantic dot. Render as plain inline content.
- **Settings Rows:** Label and short hint on the left, input/toggle/select on the right, separated by 1px subtle borders. Settings are generated from the module schema.
- **Settings Save Bar:** Show Save/Cancel only while module settings have unsaved changes. Keep the bar sticky at the bottom of the visible scrolling area with a flat base background and hairline top border; prevent it from clipping controls. Autostart belongs in a separate Launch section and saves immediately.
- **Numeric Slider:** Pair a keyboard-accessible native range input with an exact number field and an optional unit. Use a 4px neutral track, a 14px muted-indigo thumb with 4px radius, no gradients.
- **Settings Categories:** Optional schema categories appear as compact section headings above the existing settings lists, with 24px between groups. One Save/Reset footer applies to the whole form. No extra navigation or collapsible panels.
- **Scrollbars:** Transparent track, 10px native gutter with a 4px visible neutral thumb (3px inset). Thumb uses text-muted, text-secondary on hover and text-primary while dragging; no arrows or shadows. The shell and console share this style; custom module iframes own their CSS.
- **Console:** Full-height terminal surface using #0A0A0D and JetBrains Mono at 12px. Toolbar controls are Clear, Copy and Auto-scroll. Log columns align time, level and message.
- **Progress:** A compact one-line task message and percentage above a 4px bar, directly on the workspace surface. The fill is accent during execution and border-strong after completion. Animate progress with scaleX and a left transform origin.
- **Actions:** Primary action uses muted indigo, secondary actions use neutral surfaces, destructive actions use semantic red and require confirmation when specified by the manifest.
- **Focus:** Visible 2px accent-hover outline with a 2px offset.

## 6. Motion

- Shared easing is cubic-bezier(.2, 0, 0, 1).
- Hover and color feedback use 140ms transitions.
- Toggles, panel entrances and dialogs use 200ms transitions.
- Panel entrances combine opacity with a 3px vertical movement. Dialog entrances use 4px.
- Progress updates use a 320ms transform transition and a 200ms color transition.
- Animate explicit color, background-color, border-color, opacity and transform properties.
- Disable these transitions and animations when prefers-reduced-motion is reduce.

## 7. Development Preview

Keep the application running through wails3 dev during UI work so changes remain visible in the desktop window.

## 8. Rune Overlay — HUD canvas (0.8.0)

The overlay is a transparent fullscreen canvas covering the current monitor, with no central panel, Acrylic, blur, window border or shadow. Native window opacity stays 100%; individual widget content uses CSS opacity. Keep the existing flat palette, IBM Plex Sans and JetBrains Mono. The main Toolbox window is unchanged.

Two modes: editing shows an rgba(0,0,0,0.45) scrim and all enabled widgets; passive HUD shows only enabled pinned widgets over a fully transparent background. Hide the native window if none remain. Editing is toggled by Ctrl + Shift + R; Esc or toolbar close returns to HUD. Focus loss alone does not exit editing.

Toolbar stays at the upper right, 20px from the top and 24px from the edge: Widgets dropdown with per-module toggles, Hide all, Reset layout, shortcut hint and Close. Flat surface #16161B, 6px radius, hairline border, compact 30px controls. Dropdown rows use module icons and labelled toggles. Empty canvas tells the user to add widgets through this menu.

Widgets use absolute monitor-relative content rectangles. Normal interaction shows a compact caption with name, pin and hide. Arrangement adds a 1px dashed rgba(255,255,255,0.18) outline and extends the caption with drag and opacity 30–100%. Caption stays fully opaque even when content is faded. In Arrangement, resize from all eight edges/corners; pointer capture keeps dragging reliable over iframes. Arrow keys move the focused drag handle by 1px (Shift: 10px); the bottom-right resize handle supports the same keyboard increments for size. Keep the widget and caption on-screen when viewport changes.

Passive HUD removes all host captions, outlines and resize handles. Whole-window click-through is mandatory; widget content is inert. A running pinned Timer keeps its compact clock/progress/pause presentation; Notes remains a plain text scratchpad. Never move or resize the native fullscreen window to manipulate a widget. Existing module overlay.transparent controls its content backdrop; overlay.width/height are default content sizes with no extra native titlebar height.

HUD opens without native DWM show/hide animation. Its transparent bootstrap style is applied before Vue loads; repeated state events do not re-show or resize an unchanged native window. The scrim intensity remains 45% black.

Toolbox 0.9.0: normal interactive mode keeps a compact widget caption with name/pin/hide; the Arrangement toggle reveals dashed outlines, drag, resize and opacity. Arrangement is off at every opening. The existing Hub Widget surface fills available height using the established workspace view layout. Rune Notes uses the same HTML: hub has 220px file navigation and editor, overlay has a compact selector/new row, HUD has only filename heading and plain text. All user content renders as text; no Markdown HTML injection. Shared flat palette, 4px control radius, visible keyboard focus and compact save/error status remain in use.


## Hub settings (0.21.1)

The Settings landing page uses four navigation tiles: Updates, Controls and Overlay, Notifications, Development. Tiles use the surface background, one hairline border, a Lucide icon, one live summary and a trailing arrow. Use two equal columns, a 14px gap and a 960px maximum grid width; switch to one column on narrow windows. The header stays outside the scrolling content and holds the existing Install Module menu. Inside a section, show a Back to Settings button, section icon/title and one surface container without nested settings-list borders or duplicate section titles. Preserve all controllers while navigating. Escape returns to the grid unless a dialog/menu is consuming it, and keyboard focus returns to the original tile. Entry motion lasts 160ms and honors reduced motion. Console autoscroll remains in Development.
