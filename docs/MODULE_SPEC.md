# MODULE_SPEC.md — Architecture & Module Contract

Current contract: **Rune Toolbox 0.22.0**, checked against the core on **2026-12-13**. This document describes implemented features. Older version labels indicate when a feature appeared; they do not override the current paths and behavior below.

## Delivery requirements for module authors and AI agents

**Unless the user explicitly requests sources or GitHub installation, deliver the finished module as ONE ready-to-import `.zip` file.** Attach/provide that ZIP as the final artifact, not only code blocks, individual files, a project folder or build instructions. The user should be able to drop it on the Toolbox sidebar and install it.

1. Use a stable `manifest.id`; name the archive `<id>-<version>.zip` (for example `rune-example-0.1.0.zip`). For native binaries the default target is Windows x64, unless another platform is requested.
2. Put exactly one Rune `manifest.json` in the archive. Prefer it at ZIP root. A single enclosing module folder or extra outer release folders are also accepted; Toolbox finds the manifest and removes outer wrappers. The destination directory is determined by `manifest.id`, not by the ZIP filename.
3. Include **all runtime files** referenced by the manifest: compiled executable, built UI/assets, `overlay.entry`, `overlay.fx`, banner and runtime resources, as applicable. Preserve their relative paths.
4. **ZIP installation extracts and validates; it does not compile Go/TypeScript/Vue, run npm install, execute module.build.json or install SDKs.** Build before packaging. A Go-only source archive or raw Vue/TypeScript frontend is not a ready module. For Python, include runtime `.py` files, `pyproject.toml` and `uv.lock`; `command: "uv"` / `default_args: ["run", "main.py"]` may perform uv's normal environment synchronization on launch. Tell the user if uv or another external runtime is required.
5. Exclude credentials, live `config.json`, `.toolbox.json`, `.data/`, `.git/`, local virtual environments, caches and development-only dependencies. Put initial settings in `settings_schema[].default`. Bundle application dependencies/build assets needed at runtime; do not assume the user's source checkout exists.
6. Do not pack several modules into one ZIP, even if they belong to the same project. Do not substitute RAR, 7z, TAR or a ZIP that merely contains another ZIP. If a runnable package cannot be built, clearly label the result as source-only rather than claiming it is installable.
7. Check the final ZIP contents, manifest paths and target architecture. Report its filename, module ID/version and any runtime prerequisites. Updating an installed module uses the same ID and a new version; private settings/data are preserved.

Canonical ready-to-import package (a module may omit unused entries):

```text
rune-example-0.1.0.zip
  manifest.json
  rune-example.exe           # built native backend, if used
  banner.png                 # optional
  ui/index.html              # optional static Interface
  ui/assets/...
  overlay/index.html         # optional compact widget
  overlay/fx.html            # optional full-screen, noninteractive effects
  overlay/style.css
  overlay/app.js
```

For a pure HTML widget, the ZIP needs no executable or build recipe. For a service/hybrid, include its runnable backend. `module.build.json` describes the **alternative GitHub source-installation** route; it is not a substitute for runtime files in a ZIP. Full import rules and limits are in section 11.

## Current core capabilities

| Area | Available behavior |
|---|---|
| Install/update | One ZIP via sidebar drop or Settings → Установить модуль → Локальный архив; alternatively HTTPS GitHub repository + module.build.json. Manifest validation, progress/cancellation, runtime swap/rollback, separate persistent data |
| Host updates | Public GitHub stable releases; automatic check/download, Ed25519-verified EXE and explicit restart after widget save hooks. Host updates preserve installed modules/data; module ZIP updates remain separate |
| Uninstall | Module header → Delete → confirmation. Running services are stopped; active actions block removal. Shared data/config stay available for reinstall. Retired code is kept under programs/modules/.uninstalled/<id>/runtime-* for manual recovery; built-in/legacy bootstrap does not resurrect explicit removals. Explicit installation of the same ID works normally |
| Module metadata | utility/service/hybrid/widget, optional short_name for the one-line sidebar, Lucide icon, banner, declared actions and confirmations |
| Settings | Categories; text/password/number/toggle/select/path/list; select pills, numeric sliders, native path picker, Save/Reset and independent service autostart preference |
| Interfaces | Local HTTP(S) URL (including configured port) or host-served static HTML. Focus mode expands Interface/Widget without reloading its iframe |
| Processes/IPC | Managed services and actions, config/data/payload environment, hidden Windows child processes, streamed stdout/stderr, progress/status/notify/fx messages |
| Overlay/HUD | One full-monitor transparent window, configurable Ctrl+Shift+R shortcut, normal interaction or Arrangement, drag/resize to monitor edges, pin/opacity/visibility persistence, passive click-through, separate FX frames |
| Widget SDK | Durable settings, scoped text-file operations, own declared actions, core alarms, notifications, emitFx/onFx/fxDone, hub/overlay/hud context and hidden-widget pause/flush hooks |
| Notifications | Upserts by module/id, up to4 cards, operation progress, expiry, sound/volume, mute/DND and silent events; passive display without taking focus |
| Shared data/export | LOCALAPPDATA/runedeluxe with separate programs/data/cache, authenticated coordinated data snapshot for recovery. Settings → Разработка модулей → Скопировать файл copies this bundled contract as an actual file on Windows |

The host/module boundary matters: module HTML does not gain arbitrary host bindings, cross-module management, unrestricted filesystem access or new native windows. Use the supported SDK or the module's own backend. Core services remain Go/Wails-owned; module logic stays inside the module.

## 1. Overview
The Hub discovers installed modules in `%LOCALAPPDATA%/runedeluxe/programs/modules/<id>/manifest.json`, in both dev and production. `RUNE_HOME` overrides the runedeluxe root. A legacy sibling `modules/` directory is only an initial bootstrap source for missing installations; editing a source repository does not update installed code.
Modules are completely decoupled from the Hub's codebase and can be written in any language (Go, Python via `uv`, PowerShell, compiled `.exe`, etc.).

## 2. Directory Structure
Runtime code and persistent data live in separate folders. Never store user data alongside an installed executable:

```text
%LOCALAPPDATA%/runedeluxe/
  programs/rune-toolbox/rune-toolbox.exe
  programs/modules/<id>/
    manifest.json        # installed metadata and runtime contract
    banner.png           # optional, 5:1 panoramic artwork
    <executable/assets>  # built backend, UI, overlay/FX and runtime resources
  data/<id>/
    config.json          # Hub-managed settings, not part of a distribution ZIP
    .toolbox.json        # user autostart override
    .data/               # module-owned durable data; overlay.json for SDK settings
  data/rune-toolbox/     # HUD layout, notification preferences, module ordering
  cache/                # source builds, staging and shared contract attachments
```

## 3. `manifest.json` Schema

Optional `short_name` (Toolbox 0.19.0+) provides a compact label for the main sidebar only. Omit it to use `name`. It is trimmed, must be one line of at most64 Unicode characters, and never changes the module ID, full header name, notifications or process identity. Sidebar rows remain single-line with ellipsis; the tooltip and accessible label retain the full name.

```json
{
  "id": "backup-manager",
  "name": "System Backup",
  "short_name": "Бэкапы",
  "description": "Modular backup for Obsidian, game saves, and configs",
  "version": "1.0.0",
  "icon": "hard-drive",
  "banner": "banner.png",
  "type": "utility",
  "command": "./backup.exe",
  "default_args": [],
  "autostart": false,
  "ui": null,

  "actions": [
    {
      "id": "backup_base",
      "label": "Backup Base (Obsidian + Configs)",
      "description": "Fast incremental sync (<100MB)",
      "args": ["--task", "base"],
      "style": "primary"
    },
    {
      "id": "restore_all",
      "label": "Restore on Clean Windows",
      "args": ["--task", "restore"],
      "style": "danger",
      "confirm": "This will overwrite local configs. Continue?"
    }
  ],

  "settings_schema": [
    {
      "key": "obsidian_path",
      "label": "Obsidian Vault Path",
      "type": "path",
      "mode": "dir",
      "default": ""
    },
    {
      "key": "target_remote",
      "label": "Backup Destination",
      "type": "select",
      "options": ["home_server", "google_drive", "local_disk"],
      "default": "home_server"
    },
    {
      "key": "auto_sync_minutes",
      "label": "Auto-sync interval (min)",
      "type": "number",
      "default": 60
    },
    {
      "key": "include_screenshots",
      "label": "Include Screenshots",
      "type": "toggle",
      "default": false
    },
    {
      "key": "api_token",
      "label": "Server Token",
      "type": "password",
      "default": ""
    }
  ]
}
```

### Field Reference
- **`type`**:
  - `"service"`: Long-running background daemon (shows Start/Stop toggle in header).
  - `"utility"`: Short-lived CLI tasks triggered via `actions` buttons.
  - `"hybrid"`: Runs in background AND exposes manual `actions`.
  - `"widget"`: Static `overlay.entry` and/or `overlay.fx`, no executable, actions or autostart. FX-only modules do not create an empty Widget tab or layout rectangle.
- **`autostart`**: Default startup preference for `service` / `hybrid`. The module Settings tab always includes a **Запуск → Автозапуск модуля** switch, even with an empty `settings_schema`. It applies when Toolbox starts, not when Windows starts. The user choice is saved immediately to `data/<id>/.toolbox.json` (`{"autostart": true}`), overriding the manifest default; it does not start/stop the current process or restart it. Do not distribute that private override. Utilities/widgets have no autostart switch. The host API is `SetAutostart(moduleID, enabled)`; snapshots expose the effective value in `manifest.autostart`.
- **`icon`**: Any valid Lucide icon name in kebab-case (e.g., `bot`, `hard-drive`, `layout-grid`).
- **`command`**: Executable path relative to the runtime module directory (e.g., `./bot.exe`) or installed system tool (e.g., `uv`). No shell expansion: use `default_args` and action `args` arrays. May be omitted for `widget`, or a UI-only `utility` with static ui/overlay.entry/overlay.fx, no actions and autostart:false. Otherwise required.
- **`ui`** *(Level 3)*: Optional custom interface. Omit or set `null` to hide the Interface tab. Two forms are supported:
  - **URL (unchanged):** `"ui": "http://localhost:8000"`. Only absolute HTTP(S) URLs with `localhost` or a loopback IP are accepted; URL credentials are forbidden. The module serves its own UI. For `service` / `hybrid`, enable the service first; the Hub probes readiness before loading the iframe.
  - **Static (Toolbox 0.5.0+):** `"ui": { "type": "static", "entry": "ui/index.html" }`. The Hub serves HTML and its assets itself; no module web server is required. Static UI is available even when the module's service is stopped.
  - Bare filesystem strings, absolute paths and `file://` URLs remain unsupported. Use the explicit static descriptor for files.
  - Both forms render in the Interface iframe. After load, the Hub sends `{ type: "rune:theme", variables: { ... } }` through `postMessage` with `--color-*` and `--font-*` CSS variables. Check `event.source === window.parent` before applying variables; use CSS fallbacks for standalone rendering.
- **Configurable URL port:** `"ui": { "type": "url", "url": "http://localhost:8000", "port_setting": "port" }`. The host replaces the URL port with the integer value of the named setting (1–65535) when opening/probing the interface. Declare that setting in `settings_schema` as a number with matching bounds and step 1. The module reads the same port from `TOOLBOX_CONFIG`.
- **Supported `settings_schema` types**:
  - `text`, `password`, `number`, `toggle`, `select` (requires `options`), `path` (`mode`: `"file"` | `"dir"` — triggers native OS picker), `list` (array of strings).

### Static interface packaging

```text
modules/my-notes/
├── manifest.json
└── ui/                 # Dedicated public directory
    ├── index.html
    ├── style.css
    └── assets/
        └── main.js
```

Minimal interface-only manifest:

```json
{
  "id": "my-notes",
  "name": "My Notes",
  "description": "Local notes interface",
  "version": "0.1.0",
  "icon": "notebook-pen",
  "type": "utility",
  "autostart": false,
  "ui": { "type": "static", "entry": "ui/index.html" },
  "actions": [],
  "settings_schema": []
}
```

- `entry` is a module-relative path using `/`, ending in `.html` or `.htm`. Its parent directory becomes the public root. A dedicated subdirectory is required; `index.html` in the module root is rejected to avoid exposing config/executables. Absolute paths, `..`, backslashes, colon and hidden path components are rejected. The entry must exist as a regular file when the Interface tab opens; errors show a Retry button.
- Everything in the public directory is public. Keep tokens, configs and private data outside it. Requests cannot traverse out of this root, including through symlinks. No directory listing, file writes or automatic SPA fallback is provided; missing paths return 404.
- Use relative asset URLs: `./style.css`, `./assets/main.js`, and relative ES-module imports/fetches. For Vite, build with `base: './'`; use hash routing if needed. Absolute `/assets/...` URLs do not point at the module's public root. No automatic rewriting of HTML or JS is performed.
- Toolbox assigns a separate loopback HTTP origin and an unguessable path prefix to each opened static module, with a stable URL for that module during its current session. URLs/ports are internal and must not be hardcoded; replacing a UI descriptor or restarting Toolbox can change them. Responses use `Cache-Control: no-store`; a server closes on module removal, UI descriptor change or Hub shutdown.
- Static frames allow scripts, same-origin asset access, forms and downloads, but not popups or top-level navigation. Separate origins prevent direct access to the Hub DOM and other modules' browser storage. Install only trusted modules; this is not an OS security sandbox or a guarantee against access to every Wails runtime facility.
- Static serving provides files and theme delivery only. It adds no Go bindings, config API or command bridge to module HTML. Backend communication, persistent application data and permissions need an explicitly implemented module API; any HTTP backend used from the static origin must account for CORS. Browser storage is tied to the temporary origin and should not be used as durable notes storage.
- A standalone HTML file with inline CSS/JS works; a built Vue/React interface works too. Raw `.vue`/TypeScript source must be compiled first.

### Numeric controls and sliders (Toolbox 0.6.0+)

`type: "number"` uses numeric input by default. Set `display: "slider"` for a native range slider paired with exact numeric input:

```json
{
  "key": "request_delay_seconds",
  "label": "Задержка между командами",
  "type": "number",
  "display": "slider",
  "min": 0,
  "max": 10,
  "step": 0.1,
  "unit": "с",
  "default": 1,
  "category": "Telegram"
}
```

- Sliders require finite `min` and `max`, with `min < max`. `step` defaults to 1 for sliders and must be positive. `unit` is an optional presentation label. Normal numeric inputs may also specify these numeric constraints.
- The backend checks defaults, loaded config and saved values against bounds/step. Step alignment uses min (or 0 if omitted) as its base. Without explicit step, ordinary number input accepts any finite value.
- Both controls edit the same numeric value; keyboard arrows and direct typing are supported. Changes follow the ordinary Save/Reset flow. A sticky action bar appears at the bottom of the visible settings area only when the form is dirty; Cancel discards drafts, Save persists and restarts a running service/hybrid. Autostart is a separate host preference saved immediately.

### Settings categories
Each entry in `settings_schema` may include an optional `category` string. The Hub groups fields by this label on the same Settings page, in order of the category's first appearance; field order within each category follows the schema. Whitespace around labels is ignored. Missing or blank categories go into **Основное** when other categories exist; a fully uncategorized schema keeps the original **Настройки модуля** list.

```json
"settings_schema": [
  { "key": "bot_token", "label": "Токен бота", "type": "password", "default": "", "category": "Telegram" },
  { "key": "allow_lock", "label": "Блокировка ПК", "type": "toggle", "default": true, "category": "Разрешённые функции" },
  { "key": "proxy_enabled", "label": "Использовать прокси", "type": "toggle", "default": false, "category": "Прокси" }
]
```

Categories affect presentation only. Setting keys remain globally unique, values stay in one flat `config.json`, and Save/Reset apply to the entire form. Older manifests without categories remain valid. Supported since Rune Toolbox 0.4.0.

## 4. Configuration Passing (`config.json`)
1. When the user clicks **Save Settings**, the Hub writes a flat JSON object (`key: value`) to `%LOCALAPPDATA%/runedeluxe/data/<id>/config.json`. Missing config uses schema defaults; the host creates private directories automatically.
2. **Never pass secrets as CLI flags.** Whenever the Hub executes a module (either as a service or via an action), it injects the environment variable:
   - `TOOLBOX_CONFIG=<absolute_path_to_config.json>`
   - `TOOLBOX_MODULE_DIR=<absolute_path_to_module_folder>`
   - `TOOLBOX_DATA_DIR=<absolute_path_to_shared_data/id>` — put databases, notes, session state and other persistent files here, typically under `.data/`.
   - `TOOLBOX_PAYLOAD=<JSON>` — supplied for SDK runAction payloads (max8 KiB); do not assume it exists for ordinary action buttons.
3. The Hub also sets the process working directory (`cwd`) to the module's folder.
4. Saving settings restarts a currently managed running service/hybrid. Saving is refused while the module has an active action. Autostart is a separate immediate preference; other form edits require Save.

## 5. IPC Protocol (Stdout JSON-Lines)
Modules communicate progress, status badges, and structured logs back to the Hub by printing single-line JSON prefixed with `@@HUB:` to `stdout`. All other lines printed to `stdout`/`stderr` are treated as standard raw console logs.

### Supported Messages
- **Progress update:**
  ```text
  @@HUB:{"type":"progress","percent":45,"message":"Syncing Obsidian vault..."}
  ```
- **Status badge (persisted on module header/card):**
  ```text
  @@HUB:{"type":"status","state":"ok","text":"Synced 2 min ago"}
  ```
  *(valid `state`: `"ok"`, `"warn"`, `"err"`, `"idle"`)*
- **Toast notification:**
  ```text
  @@HUB:{"type":"notify","level":"info","title":"Backup Complete","body":"14 files synced"}
  ```
- **Full-screen FX:**
  ```text
  @@HUB:{"type":"fx","payload":{"effect":"wisdom","phase":"warning","seconds":30}}
  ```
  Requires `overlay.fx`. The payload routes to that module's onFx subscription, including when its widget is hidden/absent. See section 13. Use progress/notify `id` for updates to one notification; options and limits are in section 12. Valid structured messages do not pollute raw console logs. Print protocol messages to stdout and flush; stderr remains raw error logging.

## 6. Lifecycle & Process Management (Hub Core Responsibilities)
- **Discovery:** Scan `programs/modules/*/manifest.json` on startup and on manual reload; folder name must match manifest.id. Source checkouts are not the live installation.
- **Process isolation:** On Windows, spawn child processes with `CREATE_NO_WINDOW` flag so no black console windows flash on screen.
- **Clean shutdown:** When the Hub exits completely (from Tray -> Quit), terminate all spawned child processes (and their process trees).
- **Tray behavior:** Closing the main window hides it to the System Tray; clicking the tray icon restores it.

## 7. Banner Artwork Guidelines (`banner.png`)
The Hub renders `banner.png` as a full-bleed background behind the module header (Title, Description, and Tabs). To prevent visual clutter and text overlap, every banner MUST follow these strict rules:

- **Dimensions & Aspect Ratio:** Wide panoramic strip, recommended `1200x240` or `1000x200` (5:1 aspect ratio).
- **NO TEXT OR UI ELEMENTS (STRICT):** Never put the module name, subtitles, badges, logos with text, or fake buttons into the image. The Hub renders all text dynamically.
- **Left Safe-Zone (0% – 55% width):** Must be completely empty solid dark background (`#0E0E11`) with zero graphics, grids, or bright elements. This area is reserved exclusively for the Hub's title, description, and navigation pills.
- **Right Focal Zone (55% – 100% width):** Place all visual artwork strictly on the right side. Graphics should smoothly fade into `#0E0E11` toward the center/left.
- **Palette & Style:** Dark minimalist aesthetic matching `#0E0E11` background with subtle muted indigo (`#5E6AD2`) accents. Avoid bright backgrounds or high-contrast noise.
## 8. Overlay and widgets (Toolbox 0.8.0; introduced in 0.7.0)

The overlay is a second, pre-created Wails window owned by the Toolbox core. Modules never create native windows or host a web server for this feature. Default shortcut: **Ctrl + Shift + R**; it can be changed in Hub settings. The previous proposal Win + Shift + R conflicts with Windows on the target machine. Escape or the shortcut exits editing into passive HUD; focus loss does not close editing. Closing the main Toolbox window still hides it to tray; Quit ends all windows and managed processes.

### Manifest descriptor

```json
"overlay": {
  "entry": "overlay/index.html",
  "fx": "overlay/fx.html",
  "width": 340,
  "height": 220,
  "pinnable": true,
  "transparent": true,
  "quick_toggle": false,
  "quick_actions": ["check"]
}
```

All descriptor fields are optional, but `entry`, `fx` or at least one quick control is required. Width/height default to 340/220; allowed content dimensions are 180–1200 / 100–1000 px. These are content dimensions on the HUD canvas; pinning does not create another native window or add titlebar height. Boolean defaults are false; quick_actions defaults to an empty list. Action IDs must reference declared `actions`; quick_toggle is allowed only for service/hybrid. FX-only modules have no widget rectangle, Widget tab or menu toggle; their effects render on demand (see section 13).

Three modes:

- **UI-only:** `type: "widget"`, a local overlay.entry and/or overlay.fx, no command, actions or autostart. Existing utility can also omit command when it has static UI or overlay.entry/overlay.fx and no actions/autostart. Widget modules never start a child process.
- **Auto card:** omit entry and declare quick_toggle and/or quick_actions. The host renders status, service toggle and selected action buttons, with confirmations for destructive actions.
- **Backend + custom UI:** service/hybrid/utility with command and overlay.entry. Custom HTML owns its layout; quick controls are for auto cards and are not appended over custom content.

`overlay.entry` follows the same validation as static ui: relative `.html`/`.htm` entry in a dedicated public subdirectory. Absolute paths, URL entries, traversal and serving the module root are rejected. Only the entry's directory is served on a separate random loopback origin. Assets must use relative paths. Secrets/configs stay outside this directory. Existing `ui` URL and static forms remain supported and independent of overlay.

`overlay.fx` uses the same path rules and confined static serving, with its own loopback origin and the injected RuneOverlay bridge. It may share a public directory with the widget, but must not contain configs or secrets.

### Injected style and bridge

The host injects base dark CSS, bundled IBM Plex Sans / JetBrains Mono fonts and `window.RuneOverlay` before widget scripts. The theme defines `--bg`, `--surface`, `--accent`, `--text`, `--muted`, plus host color/font variables. No network font dependency. Use external deferred scripts or wait for DOMContentLoaded; wait for `RuneOverlay.ready` before bridge calls.

```js
const api = window.RuneOverlay;
const context = await api.ready; // {mode: 'hub'|'overlay'|'hud', surface: 'hub'|'overlay', visible, interactive, pinned, paused, variables}
const draft = await api.getSetting('draft');
await api.setSetting('draft', {text: 'Remember this', updated: Date.now()});
const off = api.onMessage(event => console.log(event));
```

RPC methods return Promises; errors reject. `onMessage`, `onBeforeHide` and `onFx` return unsubscribe callbacks.

| Method | Contract |
|---|---|
| `emitFx(payload)` | Sends JSON (max64 KiB) to this module's overlay.fx; also works from the Hub Widget tab. Rejects if overlay.fx is absent. Available to ordinary widget frames |
| `onFx(callback)` | FX-frame subscription; callback receives `(payload, eventId)`. First payload waits for a subscription; returns unsubscribe |
| `fxDone(eventId?)` | Completes the current FX batch, unloading an on-demand frame. Defaults to latest received eventId. Older completions cannot discard newer events. Persistent frames remain mounted |
| `runAction(actionId, payload?)` | Runs a declared action of this module; payload is JSON (max 8 KiB), passed as `TOOLBOX_PAYLOAD` environment variable. Existing config/module-dir env and process lifecycle apply. Host confirms danger/confirm actions |
| `getSetting(key)` | Reads schema-backed config first, otherwise durable widget data; missing key returns null |
| `setSetting(key, value)` | Schema keys use SaveConfig validation and restart rules. Other keys persist in `data/<id>/.data/overlay.json`. Keys: letters/digits/underscore/dot/hyphen, start with letter/digit, max100 chars. JSON value max1 MiB. Path settings must be changed in Toolbox settings, not through this bridge |
| `saveTextFile(dirPath, filename, content, options?)` | Writes UTF-8 `.md`/`.txt`, max1 MiB, inside a directory approved by a path/dir setting. Environment expansion includes `%TOOLBOX_DATA_DIR%`. No traversal/path separators. Default creates a suffixed filename on collision; `{overwrite:true, expectedUpdatedAt?}` enables editing/conflict checks (section 9). Resolves to the saved absolute path |
| `listTextFiles()` | Lists immediate .md/.txt files in approved notes_dir as filename/updatedAt/preview records |
| `readTextFile(filename)` | Reads a scoped note as filename/updatedAt/content; max1 MiB |
| `deleteTextFile(filename, options?)` | Deletes a scoped note; optional expectedUpdatedAt rejects stale writes/deletes |
| `notify(title, message, key?, options?)` | Rune notification on the passive HUD. Title max256 bytes, body max4096. Optional nonempty key deduplicates delivery across surfaces/restarts (last128 remembered). options supports id, level, silent, sound and progress. Resolves to whether delivered |
| `scheduleNotification(key, deadline, title, message)` | Optional core-backed alarm for UI timers, survives hidden webviews/restart. Deadline is Unix milliseconds, at most7 days ahead. Replaces same module/key alarm |
| `cancelNotification(key)` | Cancels the module/key alarm |
| `onBeforeHide(callback)` | Registers an async flush hook; returns unsubscribe. Explicit widget hide/Hide all waits for hooks and pending RPCs (20s host timeout). Failed flush retains the widget |
| `onMessage(callback)` | Receives context updates, module events and notification events for this module |

Event shapes:

```js
{type: 'context', mode: 'overlay', visible: true, interactive: true, pinned: false}
{type: 'module', moduleID: 'rune-notes', kind: 'overlay', data: {key: 'draft', value: {text: '...', updated: 123}}}
{type: 'module', moduleID: 'example', kind: 'state', state: {/* ordinary module state */}}
{type: 'notification', moduleId: 'rune-timer', key: '...', title: 'Таймер', message: 'Время вышло', soundMode: 'native'}
```

The bridge uses source/origin-checked postMessage to the host frame. The host supplies the module ID from the selected manifest, not from widget requests. Storage is durable on disk; browser localStorage is tied to a temporary origin and must not be used as the sole durable store. These are trusted installed modules, not an OS security sandbox. Ordinary static `ui` keeps its existing theme-only API; this bridge is injected only into overlay entry/fx files.

### HUD window, layout and persistence (0.8.0)

The core owns exactly one frameless, transparent, always-on-top HUD window, hidden on the taskbar. It is pre-created hidden, sized to full monitor bounds in DIP (including the taskbar area), and moved to the foreground application's monitor when entering editing. Cursor/primary monitor are fallbacks. Widget coordinates are CSS/DIP pixels relative to this monitor, not desktop coordinates. Layout is shared between monitors and clamped to fit on a smaller display.

- **Interactive:** Ctrl + Shift + R or Open Overlay enters editing, removes WS_EX_TRANSPARENT/WS_EX_NOACTIVATE, focuses the canvas, shows a 45% black scrim, toolbar and all widgets with visible=true. Widgets can be dragged/resized in Vue; host controls provide pin, opacity and hide.
- **HUD:** Esc, repeated shortcut or toolbar close exits editing. Remove the scrim/toolbar/outlines/host controls and hide all non-pinned widgets. Leave visible && pinned content, active FX and notifications. Apply WS_EX_TRANSPARENT | WS_EX_LAYERED plus WS_EX_NOACTIVATE to the single window, so mouse input reaches the application below; restore previous focus when appropriate. Native opacity stays 100%; per-widget opacity is CSS. Hide the window only when no visible pins, FX or notification surfaces remain.
- **Widgets menu:** toggles visible without forgetting pinned/layout. Hide all clears visible and pinned for every widget. Reset layout restores factory coordinates and manifest dimensions while keeping visible/pinned/opacity. Changing pin status does not launch/stop a module service.

Window preferences use schemaVersion=2 in `%LOCALAPPDATA%/runedeluxe/data/rune-toolbox/overlay_state.json` (or the equivalent RUNE_HOME path):

```json
{
  "schemaVersion": 2,
  "hotkey": "Ctrl+Shift+R",
  "widgets": {
    "rune-timer": {"moduleId":"rune-timer","x":32,"y":112,"width":260,"height":150,"pinned":true,"visible":true,"opacity":1}
  },
  "alarms": {},
  "delivered": {}
}
```

interactive is transient and always starts false; persisted pins restore in passive HUD. Layout saves on drag/resize completion and keyboard edits; opacity and visibility/pin updates save immediately. State writes are atomic. The old pins map migrates automatically: preserve pinning, dimensions/position/opacity, set visible from pinned, subtract the obsolete 32px toolbar from height, clamp to current monitor. Per-pin clickThrough is retired; passive HUD always passes clicks through. Hotkey, alarms, notification dedup and module data remain intact.

Host binding changes at 0.8.0: old native-window Pin/Unpin/SetPinnedOptions are replaced by SetWidgetVisible, SetWidgetPinned, SetWidgetOpacity, SaveWidgetLayout, HideAll, ResetLayout and RefreshWidgets. Snapshot exposes interactive, visible and widgets. Manifest descriptors and existing RuneOverlay calls remain compatible. The overlay context adds pinned and interactive flags; widgets should not autofocus when interactive=false. mode='pinned' is retained only as a legacy bridge input; the HUD uses one persistent iframe per widget with mode='overlay', updating context without remounting. No standalone surface=pinned windows remain.

Ordinary topmost desktop windows do not guarantee display over exclusive fullscreen games. This is a desktop HUD, without game-process injection. Window-wide click-through/opacity integration is Windows-specific; other platforms have a basic mouse-event fallback.

First-party rune-timer and rune-notes ship in bundled-modules and are copied into the active modules directory only when their directory does not already exist. Existing user files and settings are never overwritten by the bootstrap installer. Timer uses wall-clock state and a core alarm; Notes uses durable scratchpad storage and Markdown export. Updating installed widget assets is separate from bootstrap; notes 0.1.1 understands the interactive HUD context. Browser localStorage is not the durable store.

## 9. Arrangement and file-backed widgets (Toolbox 0.9.0)

The native overlay/HUD architecture and the Hub Widget tab stay in place. Arrangement is a frontend-only toggle, off by default and reset when leaving/reopening the interactive overlay. Normal interaction shows a minimal name/pin/hide caption; Arrangement additionally enables the dashed outlines, drag, all eight resize handles and opacity control. Passive HUD has no host controls.

### Presentation context

Every custom overlay entry receives the same bridge in all three presentations:

| mode | Meaning |
|---|---|
| hub | The existing Widget tab in the main Toolbox window |
| overlay | The interactive overlay |
| hud | Passive HUD; content is not interactive |

Before widget initialization and on every context change the bridge sets body.dataset.mode to hub, overlay or hud. RuneOverlay.ready resolves with context; RuneOverlay.context exposes its current updated object. onMessage receives context events. The stable surface field is hub or overlay, independent of presentation changes; use it for owner-specific notifications, not the changing mode. The same iframe remains mounted when switching overlay/hud. Internal legacy workspace/pinned names are normalized; module code should use the three public modes above.

### Text file API

These methods operate only on immediate regular .md/.txt files in the module's approved notes_dir (declared as type:path, mode:dir). No recursive listing, hidden files, path separators, traversal, device names, symlink entries or arbitrary filesystem access. notes_dir is changed only in Toolbox settings. Read/save use UTF-8 and a 1 MiB content limit. An absent directory lists as an empty array. Listing preview is at most 180 characters from the first 4 KiB. updatedAt is UTC RFC3339 with nanoseconds.

```js
await RuneOverlay.listTextFiles();
// [{ filename: 'Idea.md', updatedAt: '2026-12-11T00:00:00.000000000Z', preview: '...' }]

const doc = await RuneOverlay.readTextFile('Idea.md');
// { filename, updatedAt, content }

const dir = await RuneOverlay.getSetting('notes_dir');
await RuneOverlay.saveTextFile(dir, doc.filename, 'Updated text', {
  overwrite: true,
  expectedUpdatedAt: doc.updatedAt
});
await RuneOverlay.deleteTextFile(doc.filename, {expectedUpdatedAt: doc.updatedAt});
```

saveTextFile retains its original three arguments and absolute-path return value. The optional fourth options object enables overwrite:true; default behavior creates a unique suffixed filename on collision. Overwrites write/sync a temporary file inside the approved root and atomically rename it over the destination. Existing symlinks/non-regular entries are rejected. The original generic save method continues to support approved path/dir settings for modules without notes_dir; when notes_dir is declared, saves are restricted to it.

expectedUpdatedAt is optional, recommended for editors. It rejects a stale write/delete with a CONFLICT error if the modification timestamp no longer matches; an empty expectedUpdatedAt requires the destination to be absent. Read the file again after a successful save to obtain its new timestamp. Timestamp checks serialize Toolbox operations; external programs are outside the Toolbox lock, so this is not a transactional filesystem lock against arbitrary external writers.

Saved/deleted files emit a module:event of kind overlay with data {key:'text-files', value:{filename, operation:'save'|'delete'}}. This lets multiple presentations refresh their lists and clean editors. Direct edits from an external program are picked up when reopening/refreshing; there is no filesystem watcher.

### Rune Notes 0.2.0

First-party Rune Notes uses one overlay/index.html in the Widget tab, interactive overlay and passive HUD. Hub uses list/search + editor columns; overlay uses a compact select/new row + focused editor; HUD hides all selectors/buttons/toolbars and displays filename heading and plain text through CSS. This is a Notes presentation example, not a mandatory layout for other modules.

The directory is the source of truth; .md and .txt are editable, new notes use .md. Save after 400 ms inactivity, on blur, Ctrl+Enter and when leaving interactive mode. Serial writes keep subsequent typing dirty until persisted. Selection changes flush the old note first. A failed save keeps the editor and recovery text, and a timestamp conflict offers Save copy. Delete is permanent and requires inline confirmation.

notes_selected stores the shared selected filename. notes_recovery_hub and notes_recovery_overlay retain unsaved text per editor surface in module .data/overlay.json. The legacy draft is imported once into a real Markdown file and preserved; notes_file_migration records the import. Search reads full contents on demand with up to four concurrent reads and caches by filename/updatedAt. Changing modes does not remount the iframe or clear text.


## 10. Shared storage and source installation (Toolbox 0.13.0)

This section supersedes earlier references to persistent files beside a module's manifest.

```
%LOCALAPPDATA%/runedeluxe/
  data/rune-toolbox/           # overlay_state.json
  data/<manifest.id>/          # config.json, .toolbox.json, module-owned files
  programs/rune-toolbox/       # production host
  programs/modules/<id>/       # manifest, runtime assets, executable
  cache/builds/                # temporary source checkouts
```

`RUNE_HOME` overrides the runedeluxe root for portable installations/tests. Backup archives stay in the configured backup_dir, outside these runtime/data directories. Both development and production read programs/modules as of Toolbox 0.14.0. On startup, a legacy sibling modules directory bootstraps modules that are not installed yet; later source changes are deployed explicitly, not overlaid on installed code. No SDK is installed automatically.

Processes receive `TOOLBOX_MODULE_DIR` (code/cwd), `TOOLBOX_CONFIG` (absolute shared config.json), and `TOOLBOX_DATA_DIR` (absolute data/<id>). Persistent files must use TOOLBOX_DATA_DIR, never cwd. First-party Go/Python modules keep their private files under TOOLBOX_DATA_DIR/.data, separate from the Hub-owned config.json. The fallback without a host remains the legacy module directory. Do not copy tokens or snapshot authorization variables into subprocess build logs.

Toolbox migrates config.json, .toolbox.json and .data once, preserving existing central files and all legacy originals. A .migration-v1.json marker prevents deleted files from being imported again. Rune Notes also copies the configured notes directory into its shared notes/ directory and updates notes_dir to `%TOOLBOX_DATA_DIR%/notes`. This placeholder is expanded per module by the file bridge; it remains portable across users.

### module.build.json, schema version 1

Every source-installable repository contains manifest.json and module.build.json at its root. Example:

```json
{
  "schema_version": 1,
  "requires": [{"command": "go", "args": ["version"]}],
  "steps": [{"command": "go", "args": ["build", "-trimpath", "-o", "module.exe", "."]}],
  "artifacts": [{"from": "module.exe", "to": "module.exe"}]
}
```

Command fields: command is an installed tool name, args is an argv array, cwd is an optional repository-relative directory. No implicit shell interpolation. On Windows npm is run through Node's npm-cli.js, avoiding cmd quoting. Requires are checked before installation; missing tools are shown to the user. Empty requires/steps are valid for static HTML widgets. Artifacts copy only declared runtime files/directories; paths must stay relative, and symlinks are refused. manifest.json and module.build.json are always included. Private config and .data must not be artifacts. Python modules include source, pyproject.toml and lockfile, plus built UI assets; uv recreates their environment on launch.

The Settings installer accepts an HTTPS github.com/owner/repo URL. GitHub CLI handles authentication, including private repositories. Preparation clones the current default branch into cache, records the commit, reads the recipe and shows build steps. It does not execute build steps until the user chooses Install. Builds execute repository code with the current user's rights: this is a trusted-source installer, not a sandbox.

Builds run away from the active installation. Failed builds leave the installed module intact. After successful build and manifest validation, Toolbox stops the affected service, atomically swaps the runtime directory, rescans and restarts it if previously running. Older runtime code remains in a hidden .previous-* directory for rollback; personal data remains separate. Git source checkouts are never overwritten by the installer. Cancellation terminates the build process tree on Windows. SDK installation, GitHub releases/binary downloads and a module marketplace are not part of schema v1.

### Recovery snapshot integration

The host supplies an ephemeral authenticated loopback snapshot endpoint to Rune Backup. The module must not persist its authorization token. The host serializes module operations, refuses a snapshot during active module actions, stops other managed services, copies shared data, then restarts exactly those services. This provides a consistent SQLite snapshot for managed Telegram Relay. Independently launched external module processes must be stopped before export; the host cannot pause processes it does not own. Do not run two independent hosts writing the same module data during export.

### Rune Backup recovery kits (0.4.0)

The Pереустановка tab exports into a **new** chosen directory, outside the data/program/backup trees. Optional fresh backup runs all profiles and installed Ludusavi first. The kit includes one latest non-safety ZIP per available profile, the full Ludusavi store, shared data, runtime programs, module inventory, programs.json/programs.html and available winget export, rune-backup.exe, Восстановление.cmd and README.txt. Missing profile backups and unavailable WinGet are reported as kit warnings, not silently fabricated. Profile ZIPs are validated before publication.

recovery.json version 1 lists every kit file with relative path, byte size and SHA-256; it excludes itself. Verification rejects missing, changed, extra, linked or traversing files. These checks detect damage; they do not authenticate an untrusted kit. Export uses a sibling temporary directory and publishes only after full verification. Kits contain credentials and are not encrypted; store privately.

`rune-backup.exe --recover <kit>` opens a console menu without HTTP, WebView or Toolbox. `--recover-command verify|install|profile|extract|games|program`, `--recover-id <id>` and `--recover-destination <path>` support explicit scripted recovery. The menu requires YES before modifications. Install restores programs/data/archives, offers an archive destination, saves an existing installation under recovery-safety, disables service autostart and automatic backups for review, and creates a Start Menu shortcut. Profile restore uses the same validated engine and current-user path mapping as the web UI; pre-restore safety files go outside the immutable kit. Extract writes to a separate destination. Games use existing Ludusavi restore redirects. In-place recovery refuses to run while an updated Toolbox holds its shared host-data lease.

Program inventory includes visible Windows uninstall-registry entries and, where available, WinGet-exported package IDs. The console installs only an individually selected exported package via winget --id --exact. It does not claim that every installed app is matched, that installers are bundled, or that application licences and data are restored by reinstalling apps. Portable/unregistered programs may need manual addition. Files inside backups are not rewritten to replace usernames in their contents; only restore destinations are remapped.


## 11. ZIP packages and manual installation (Toolbox 0.14.0)

### One module per ZIP

Minimal complete widget manifest for `rune-example-0.1.0.zip` (include `overlay/index.html` and any relative assets beside it):

```json
{
  "id": "rune-example",
  "name": "Rune Example",
  "short_name": "Пример",
  "description": "A compact widget for Rune Toolbox",
  "version": "0.1.0",
  "type": "widget",
  "icon": "notebook-pen",
  "autostart": false,
  "ui": null,
  "overlay": {
    "entry": "overlay/index.html",
    "width": 340,
    "height": 220,
    "pinnable": true,
    "transparent": true
  },
  "actions": [],
  "settings_schema": []
}
```

This widget needs neither a backend executable nor `module.build.json`. For FX, add `overlay.fx` and include that file too. For a service, use service/hybrid and supply its executable/runtime command instead of reusing this widget type.

A ready-to-run ZIP contains exactly one valid Rune manifest.json. Any number of outer folders is allowed (up to 32 path components). Toolbox locates the manifest by its module id/name/type, selects its parent directory as the module root, and ignores files outside that directory. The archive filename and outer directory names do not determine the installation folder.

Example package:

```
weather-release/download/rune-weather-main/
  manifest.json                # id: rune-weather
  overlay/index.html
  overlay/style.css
```

Result:

```
%LOCALAPPDATA%/runedeluxe/programs/modules/rune-weather/
  manifest.json
  overlay/index.html
  overlay/style.css
%LOCALAPPDATA%/runedeluxe/data/rune-weather/
  .migration-v1.json
  config.json                  # created when settings are saved or a process starts
```

Use Settings → Установка модулей → Установить модуль → Локальный архив, or drop one ZIP anywhere on the **left module sidebar** (its drop hint appears during file drag) or the installation area. The same button offers Удалённый репозиторий for the GitHub preview/build flow. Only these marked targets in the main window accept drops; other regions and the HUD do not import files. ZIP is supported; RAR/7z/TAR are not handled by this importer. Multiple module manifests produce an explicit ambiguity error instead of guessing which module to install. Non-module web manifests are not candidates.

A ZIP is a runtime package, not an instruction to run a build. Include any relative executable declared by command, built frontend assets, static ui entry, overlay.entry and overlay.fx. Static HTML/widget packages need no executable or module.build.json. Python modules may include their runtime source, pyproject.toml, lockfile and built frontend and use uv. For Go sources without an executable, use GitHub + module.build.json or build before packaging; ZIP import never executes build steps. Normal service/autostart behavior is controlled by the manifest and existing user preference. ZIP is the default final deliverable when an AI builds a module for the user; GitHub source installation is an explicit alternative.

Root config.json, .toolbox.json, .data and .git from the package are not imported. Settings defaults belong in settings_schema; private files are not distribution artifacts. Existing personal data remains in data/<id> when updating runtime code. Source repositories outside the installation directory remain untouched.

### Validation and activation

ZIP names may use forward or back slashes. Absolute paths, traversal, Windows device names/ADS, symlinks, special files and duplicate case-insensitive file paths are rejected. Limits: 50,000 ZIP entries, 2 GiB archive/file size, 4 GiB total uncompressed bytes. ZIP headers are checked before extraction; CRC, declared size and cancellation are checked while streaming files into an empty staging directory. A corrupt, ambiguous, cancelled or incomplete package does not replace the active module.

The shared installer validates the manifest and declared local executable/static UI/widget/FX entries before activation, then uses the same service stop, atomic directory swap, rescan, restart and runtime rollback behavior as GitHub installation. Previously installed runtime code is retained under .previous-*; module data is separate. Git checkouts inside the runtime directory are protected from replacement. A running action blocks installation; stopping/restarting the affected service belongs to the host.

ModuleManager.ImportModuleArchive(path) starts the asynchronous import; GetModuleInstall returns operation_id/busy/phase/log/error/plan, and CancelModuleInstall cancels extraction. operation_id distinguishes repeated fast installations, so frontend completion triggers a catalog reload even when successive phases are both Установлен. The original source-prepare/build API remains supported.

### Manual folder installation

Copy a ready module directory into programs/modules/<manifest.id>/ and use Обновить модули (or restart Toolbox). manifest.id must match the directory name. Do not copy code into data/<id>. The scanner creates data/<id> before migration/preferences/config work even if the package has no private files. Atomic JSON writers also create missing parent directories, including when a data directory disappears between discovery and saving. Missing config.json uses schema defaults; users do not need to create empty configs or data folders by hand.

RUNE_HOME continues to override the complete runedeluxe root. Both dev and production use the same installed catalog; sibling source repositories are only the initial bootstrap source for missing modules. Rebuilding source code alone does not update an already installed runtime module.

### Recent recovery UI (Rune Backup 0.4.1)

The recovery tab now presents four compact contents rows, an accessible export toggle and full-width action. Profile bytes represent latest valid non-safety ZIPs, not the whole archive history. Game-store size loads independently through GET /api/recovery-storage with a bounded background request when the tab opens, so a large store does not block status polling or profile loading. Recovery instructions are collapsed by default and expand once after each successful export; manual collapse is preserved on subsequent polls. Export requests, validation and console recovery behavior remain unchanged.

### Windows file transport (Toolbox 0.14.1)

The main composition-hosted window explicitly registers DragAcceptFiles after runtime readiness. Its WM_DROPFILES handler releases the HDROP handle, converts client coordinates to CSS pixels using the window DPI, and forwards paths through Wails DOM target detection. Only module-archive-drop and module-sidebar-drop accept installation; the HUD and other regions remain excluded. Browser/WebView2 drops still use the standard Wails transport.

Toolbox 0.14.2 also accepts ZIP drops anywhere on the left sidebar, with a temporary file-drag hint. An accepted native drop opens Settings to show installation progress and errors. Existing IDs replace installed runtime code while preserving separate module data/configuration; a failed replacement rolls back.

### Toolbox 0.15.0 transport and presentation

Windows Explorer file drag/drop now uses a registered OLE IDropTarget on the main composition-hosted HWND. Native drag enter/leave drives the sidebar hint; CF_HDROP content is extracted and released through the OLE protocol. Screen coordinates are converted to client CSS coordinates before the existing marked-target check. WM_DROPFILES remains a fallback. Only the two documented import targets accept a package.

Install status adds source, processed_bytes and total_bytes. ZIP progress measures actual uncompressed bytes of selected module files (excluded data and wrapper files do not count). Activation remains a distinct phase. Repository download/build uses indeterminate feedback because there is no reliable common percentage. Failed imports never render a successful completion.

The main sidebar supports pointer drag sorting from the left-hand grip with SortableJS (0.15.1), or Alt+Up/Down on a focused module. Order persists by module ID in shared data/rune-toolbox/module_order.json, independently from manifests; new modules append, absent IDs are ignored. Reordering does not move module files or affect overlay layout.

### Overlay canvas bounds (Toolbox 0.15.3)

Widget content may touch all four monitor edges and fill the complete overlay viewport. No toolbar/header safe area or 1600x1200 maximum is reserved; positions and sizes are clamped to the current monitor in CSS/DIP pixels. Near the upper edge the interactive widget controls move inside its content bounds; passive HUD still shows content only. Saved full-screen dimensions survive reopening and adapt to the active monitor.

### Widget lifetime and pause (Toolbox 0.16.0)

Disabled widgets (visible=false in overlay_state.json) are unmounted, including their iframe. Closing interactive overlay retains enabled non-pinned iframes but hides them and sets context.paused=true. Pinned visible widgets keep running in HUD. Reopening retains the same iframe and sets paused=false. Catalog refresh with unchanged module ID/HTML entry does not reload the iframe or erase its local state (0.18.2). Hub presentation is not paused by overlay visibility. Durable state must still be stored through the backend/SDK because explicit disable, updates and host exit unload frames.

The injected bridge suspends window.setTimeout, setInterval and requestAnimationFrame while paused, retaining pending delays and resuming without replaying missed ticks. CSS animations and already running Web Animations are paused. Backend services, wall-clock deadlines and core alarms continue. RPC replies and their native 15s deadlines are not suspended, so pending writes can finish. Hidden frames receive no logs/notification audio; at most 64 latest non-log module updates are coalesced and replayed after the resume context. This is UI scheduling suspension, not a complete JavaScript engine freeze: in-flight requests, Promise callbacks, workers and external sockets need module cooperation. Modules may inspect context.paused / context events to stop such work.

RuneOverlay.onBeforeHide(callback) registers an async flush hook and returns an unsubscribe function. Explicit widget hide and Hide all wait for hooks and outstanding bridge calls before unmounting (20s host timeout). A failed save keeps the widget enabled and reports the error. This hook does not cover OS/process termination. Persist durable content, running timer deadlines and recoverable drafts in backend storage, not only in iframe memory. Notes 0.2.2 uses this hook; timer deadlines/notifications already belong to the core.

## 12. Rune notifications (Toolbox 0.17.0)

0.17.1 presentation correction: the lifetime strip derives its fraction from updatedAt/expiresAt and a shared wall clock; it never restarts due to unrelated card changes. The stack clears the monitor's bottom work-area reservation by 16 DIP, with a minimum 64 DIP inset. This changes only notification placement, not full-screen widget bounds.

All module IPC notifications, progress, process failures, core alarms and installation results share a single center. Windows system toasts and the old in-hub toast list are replaced. Cards use the existing transparent AlwaysOnTop HUD; passive mode remains click-through and NOACTIVATE. Native Show preserves the Wails/WebView2 visibility path. No new hotkey or focus transfer is introduced. This is a desktop compositor overlay, not injected rendering for exclusive-fullscreen games.

At most four cards are visible. Notification IDs are scoped by module; updating an ID replaces its content in place, without another card or repeated sound. Progress remains until completion; 100% becomes success, and a following notify with the same ID updates that card. info/success expire after 4s, warn after 6s, error after 9s. Expiration belongs to Go, not a browser animation. Evicted active progress does not repeatedly return on every tick; its completion can appear normally. Dismiss buttons are available only in interactive overlay mode.

```text
@@HUB:{"type":"progress","id":"backup-projects","percent":12,"title":"Создание бэкапа","message":"Профиль Проекты","silent":true}
@@HUB:{"type":"progress","id":"backup-projects","percent":64,"message":"Архивация файлов","silent":true}
@@HUB:{"type":"notify","id":"backup-projects","level":"success","title":"Бэкап завершён","body":"Проекты · 1,4 ГБ · 14 315 файлов","silent":true}
```

Supported levels: info, success, warn, error. id is optional (max128 bytes); titles max256 bytes, body/message max4096. Old modules without IDs remain supported: progress is one active operation per module, followed by its legacy completion notification. Use explicit IDs for independent operations. silent=true disables sound but keeps the visual card. sound selects info/success/warn/error/timer; warn/error share a soft double tone. Windows audio uses synthesized PCM in the host, so WebView autoplay policy and hidden widget state do not prevent an alarm sound. Non-Windows currently has a no-op sound adapter.

`RuneOverlay.notify(title, message, key, {id, level, silent, sound, progress})` exposes the same options. key is legacy once-only delivery dedup; id is an ephemeral upsert key. Leave key empty when repeatedly updating a card. Module names/icons come from the manifest, not from caller-provided identity. Core timer alarms retain durable dedup and use the timer gong; iframe notifications use soundMode=native so legacy first-party timer UI does not beep again.

NotificationCenter bindings: Snapshot(), SaveSettings({volume,muted,dnd}), Dismiss(id), Preview(level). volume is 0..1. Settings live in data/rune-toolbox/notifications.json and are included in normal Rune data export. Muted disables audio only; DND clears visible cards and suppresses new cards and sounds, including timer alerts. There is no deferred notification burst after DND. These settings never stop module processes, timers, scheduled work or backend logs. Hub settings include volume, mute, DND and a preview. Overlay toolbar provides mute/DND shortcuts.

## 13. Full-screen FX (Toolbox 0.18.0)

`overlay.fx` is an optional local HTML entry for full-monitor visual effects. It works alongside a compact custom widget/auto-card or alone, without overlay.entry or quick controls. Keep the interactive widget's dimensions compact; do not enlarge it to draw effects. FX uses a separate transparent iframe in the existing HUD window, with fixed inset:0, pointer-events:none!important, inert and tabindex=-1. It cannot cover another widget's hit area or take keyboard focus. Layer order: widgets → FX → Arrangement controls → toolbar/notifications/dialogs. FX does not change module service lifetime, layout, pinning or the hotkey.

### Event sources

From an ordinary widget (including its Hub Widget tab):

```js
await RuneOverlay.emitFx({effect: 'jackpot', amount: 1500});
```

From the module's process, write one stdout line:

```text
@@HUB:{"type":"fx","payload":{"effect":"jackpot","amount":1500}}
```

The host supplies module identity and forwards only to that module's FX iframe. Valid FX IPC is not copied into raw console logs. Payload may be any JSON value, max64 KiB; overlay.fx must be declared. Invalid messages are logged as warnings. FX is delivered through the dedicated onFx channel, not onMessage/module:event inside widgets.

### Receiving and completing effects

The host injects the SDK before module scripts. A minimal overlay/fx.html:

```html
<!doctype html>
<html><head><meta charset="utf-8">
<style>
html,body { margin:0; width:100%; height:100%; overflow:hidden; background:transparent }
#effect { position:fixed; inset:0; display:grid; place-items:center; color:#EDEDEF }
</style></head>
<body><div id="effect"></div>
<script>
addEventListener('DOMContentLoaded', async () => {
  const api = window.RuneOverlay;
  await api.ready;
  const element = document.querySelector('#effect');
  // Queue animations so completion means this whole batch is finished.
  let chain = Promise.resolve();
  api.onFx((payload, eventId) => {
    chain = chain.then(async () => {
      element.textContent = payload.effect === 'jackpot' ? `Jackpot: ${payload.amount}` : '';
      try {
        await element.animate([{opacity:0},{opacity:1,offset:.2},{opacity:0}],
          {duration:1800,easing:'ease-out'}).finished;
      } finally {
        element.textContent = '';
        await api.fxDone(eventId);
      }
    });
  });
});
</script></body></html>
```

onFx(callback) returns unsubscribe; callbacks receive payload and a monotonically increasing eventId. Registration signals readiness. The host retains the first event and any following events until the iframe actually subscribes, even if HTML load or async initialization takes time. Delivery preserves per-module order. Repeated state snapshots do not replay acknowledged events. This is an in-memory animation queue, not durable messaging across process restarts.

fxDone() completes the latest received batch; optional fxDone(eventId) captures a particular event for queued/async animations. A completion older than the newest event cannot remove its frame. For concurrent animations, coordinate their completion or serialize them as above. FX frames are display-only: runAction, emitFx and scheduleNotification calls from FX are rejected; trigger work from the ordinary widget/process.

### Mounting and safety limits

- A visible ordinary widget keeps its FX iframe mounted in interactive mode; visible pinned widgets keep it mounted in passive HUD. fxDone clears the current lease/payloads but leaves such a persistent iframe loaded. Clear the visual animation yourself when it finishes.
- If the widget is disabled, hidden on overlay close, or absent (FX-only), a new FX event mounts its frame on demand. The hidden regular widget is not enabled or resumed. FX itself stays unpaused during playback.
- fxDone unloads a demand-only frame. A safety lease expires 30 seconds after the last accepted event, including while waiting for onFx. Queue limits: 32 active FX modules, 32 unacknowledged events per module, 128 total. Overflow rejects SDK calls or logs stdout routing warnings.
- Pending/playing FX keeps the native HUD visible even with no pinned widgets or notifications. Passive playback uses the existing NOACTIVATE/click-through path; completion/timeout hides the window if nothing else needs it. In interactive mode only the FX iframe is click-through; compact widget controls continue receiving input. Native window limitations for exclusive-fullscreen games still apply.
- data-mode remains hub/overlay/hud; FX receives mode=hud, surface=overlay, visible=true and interactive=false. data-role=fx distinguishes FX from widget content. HTML/body backgrounds are forced transparent. Use relative assets and keep any private module files outside the public directory.

Host implementation: GetFXView, EmitFx, AckFx, FinishFx on OverlayService; snapshot.fx holds bounded sessions with moduleId/token/lastEvent/events. These bindings are transport details; module HTML should use RuneOverlay SDK methods.
