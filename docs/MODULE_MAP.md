# Карта модулей Rune Ecosystem

Toolbox 0.24.0: Hub Settings live search indexes hub controls and installed module settings_schema labels, categories and descriptions through frontend/src/modules/settingsSearch.ts. Search uses manifest metadata only. HubSettings opens and focuses hub controls, while App routes module results to the Settings tab and focuses the selected field. The query stays in App while navigating.

Toolbox 0.23.0: HubAutostart.vue adds the Windows sign-in switch in Controls and Overlay. ModuleManager reads/writes the current user Run entry through hub_autostart_windows.go and targets the installed executable when called from dev. main.go handles --start-in-tray by starting the main window hidden while initializing the tray and module services normally. The NSIS uninstaller removes the Run entry.

Toolbox 0.22.0: ModuleHeader exposes a removal button and ModuleRemoval confirms it. ModuleManager.RemoveModule serializes against installer activity, core RemoveModule refuses active actions/source checkouts, stops the service tree, closes UI/widget/FX static roots and atomically retires runtime files to programs/modules/.uninstalled/<id>/runtime-*. Shared data is retained. WasUninstalled suppresses bundled/legacy bootstrap so removed modules stay removed; explicit archive/GitHub/manual reinstall remains possible. Overlay alarms/timers and FX are cleared, layouts reconciled; modules:changed refreshes each useModuleHub catalog (queued if a scan is in flight). Recovery copies follow the existing .previous-* installer policy.

Toolbox 0.21.1: HubSettings.vue replaces the hub settings column with four live-summary tiles, retained section components, Esc/back navigation with focus restoration, reduced-motion transitions and a fixed header install action. UpdateSettings/OverlaySettings/NotificationSettings emit presentation summaries and accept embedded headers; their RPC/save behavior is unchanged. ModuleInstaller teleports its existing menu controls to the header; the native module-archive-drop target follows them, while progress/dialogs remain in the page. Console autoscroll remains under Development.

Toolbox 0.21.0: UpdateService owns persisted update preferences, monotonic snapshots, scheduled checks/downloads and explicit restart. internal/updates/github.go selects the exact stable Windows x64 EXE, fetches bounded checksum/signature sidecars and delegates verified staging/replacement to Wails pkg/updater. assets/update-public.pem is the pinned Ed25519 public key; the private key only lives in Actions secrets and an external DPAPI backup. main calls updater.HandleHelperMode before storage locks or module startup. WidgetFrame registers for update:prepare save/ack before restart; Manager.UpdateSession refuses active actions and snapshots running services. UpdateSettings.vue appears in Hub Settings; development permits manual checks only. .github/workflows/windows.yml runs CI, builds/signs EXE and NSIS, and publishes tag releases. scripts/package-windows.ps1 and build/windows/nsis/project.nsi provide per-user installation, WebView2 bootstrap and Start shortcut while retaining shared data on uninstall. See docs/RELEASING.md for release/key operations.

Toolbox 0.20.1: MODULE_SPEC.md now begins with explicit AI deliverables: one ready-to-import ZIP by default, compiled runtime/assets inside, no build during ZIP import, one Rune manifest, nesting rules, supported formats and user data exclusions. Added a current-capabilities summary and a complete minimal widget manifest. Removed conflicting canonical paths/mode/API claims in earlier sections: shared data, widget/FX-only type, public hub/overlay/hud SDK context, text overwrite/list/read/delete/flush, native sounds and FX/notification window lifetime. GitHub + module.build.json remains an explicit alternative. The shared docs mirror and embedded copy ship together; spec updates require rebuilding/redeploying the host.

Toolbox 0.20.0: Hub Settings adds ModuleDocumentation.vue (Разработка модулей / Скопировать файл). ModuleManager.CopyModuleSpec in module_spec.go exports embedded docs/MODULE_SPEC.md to content-addressed cache/shared-docs/<hash>/MODULE_SPEC.md, then copies the actual file through native CF_HDROP plus Preferred DropEffect=COPY. No path/text substitute. Fully rendered clipboard data and the cached file survive host exit. file_clipboard_windows.go owns HGLOBAL allocation/transfer and bounded clipboard-open retry on the UI thread; other platforms return an explicit unsupported error. module_spec_test.go checks bundled export/cache repair; file_clipboard_windows_test.go checks Unicode DROPFILES encoding and an opt-in real Windows clipboard test (RUNE_CLIPBOARD_INTEGRATION_TEST=1), which leaves the persistent contract on the clipboard. Updating the bundled contract requires rebuilding the host.

Toolbox 0.19.0: optional manifest short_name is validated in internal/modules/types.go and used only by ModuleSidebar; full name remains in headers, notifications, accessible label and tooltip. Sidebar uses 38px single-line rows, fixed handle/icon/status columns and opacity-only grip reveal on hover/focus (always on touch). Footer icons align with rows. Installed dota-meta/rune-backup/rune-slots have Dota 2/Бэкапы/Слоты labels; PC Control retains its English name. Test utep-schedule was removed from the runtime catalog into runedeluxe/cache/removed-modules and its source moved from modules to RuneEcosystem/archive/modules, preventing bootstrap reimport; shared data remains preserved.

Toolbox 0.18.2: WidgetFrame watches module ID, frame role and HTML entry as separate primitive watch sources. Catalog refresh on each overlay open replaces manifest objects but no longer clears/reloads an unchanged iframe. Enabled non-pinned and pinned widget state both survive repeated open/close; actual entry/role changes still reload. scripts/widget-frame-refresh.test.mjs compiles the real SFC and renders it with Vue's host renderer to verify identity and local draft retention without new test dependencies.

Toolbox 0.18.0: optional overlay.fx is a separately served, transparent full-screen FX iframe. internal/overlay/fx.go owns bounded payload queue/leases; overlay_fx.go routes widget EmitFx and stdout FX to snapshot.fx, extends native passive visibility and expires demand frames after30s. FxLayer.vue mounts by visible/pinned regular widget or queued session, waits for onFx subscription, acknowledges deliveries and handles fxDone. WidgetFrame verifies source/origin, adds inert/tabindex=-1 and display-only FX restrictions. SDK uses emitFx/onFx/fxDone; FX-only modules have no dummy widget/Widget tab. Widget stacking context stays below FX, Arrangement above it. Install/rescan/removal invalidate the dedicated FX static view. See MODULE_SPEC section13 for examples and queue limits.

Toolbox 0.17.1: ToastStack runs one deadline-based requestAnimationFrame clock only while expiring notices exist. lifetime.ts computes remaining fraction from updatedAt/expiresAt, so fresh snapshots, neighbour removal and delayed mounting cannot restart a bar. CSS lifetime animation is removed; real operation progress remains separate. fitMonitor exports toastBottomInset from monitor WorkArea (minimum64 DIP, otherwise reserved bottom area +16); widget geometry still uses the full monitor.

Toolbox 0.17.0: `internal/notice/` owns bounded notification state (4 items), upserts, expiry, DND/mute/volume persistence and original PCM cues. `notification_center.go` binds settings/preview/dismiss, routes metadata-bearing module progress/notify/error events and keeps the existing passive HUD visible while toasts or exit animation remain. `notification_sound_windows.go` plays in-memory WAV without system alert fallback or WebView autoplay. `frontend/src/notifications/` renders ToastStack/ToastCard and hub settings. Overlay toolbar toggles mute/DND; previous hub-only toasts and native Windows NotificationService are removed. `overlayShowPassive` preserves NOACTIVATE while using Wails.Show to restore its WebView2 controller after Hide. Core timer dedup remains; overlay:message.soundMode=native prevents widget-local duplicate audio. Successful/failed module installation also publishes system notifications.

Toolbox 0.16.0: OverlayRoot mounts enabled widgets with v-if and retains them with v-show on overlay close. Injected overlay_lifecycle.js pauses managed timers, requestAnimationFrame and animations only for invisible overlay iframes; bridge RPC deadlines remain native. WidgetFrame gates hidden events, coalesces up to 64 latest non-log module updates and replays them on resume. Before explicit hide/HideAll, prepareHide propagates through HudWidget/ModuleOverlay/WidgetFrame and waits for RuneOverlay.onBeforeHide callbacks plus pending RPCs; failure keeps the widget mounted. Notes 0.2.2 flushes through that hook (source, bundled and installed assets).

Toolbox 0.15.3: overlay geometry.ts and internal/overlay/layout.go use the entire monitor without edge insets. Legacy 1600x1200 caps are removed from geometry, SaveWidgetLayout and store loading. HudWidget controls move inside near the top edge, keeping them reachable without reserving canvas space.

Проверено по исходникам 10 декабря 2026 года. Это навигатор для работы: сначала выбери нужный участок по карте, затем прочитай только его актуальный код и diff. Карта не заменяет проверку кода перед изменением. После изменения структуры, контрактов или запуска обновляй соответствующий раздел.

Пульс-Радар — тестовый материал; по указанию пользователя исключён из активной архитектуры и дальнейшего планирования.

## Рабочее пространство и границы

Корень экосистемы: `C:/Users/orriginalo/Documents/Coding/RuneEcosystem`.
Все пути в таблице ниже отсчитываются от него.

| Путь | Назначение и владелец |
|---|---|
| `rune-toolbox/` | Wails-хост: окно, трей, управление процессами, общий UI. Отдельный Git-репозиторий |
| `modules/pc-control/` | PC Control: Go service, Telegram inline-пульт, Windows-адаптеры. Отдельный Git-репозиторий |
| `modules/tg-relay/` | Самостоятельный Python + Vue модуль. Отдельный Git-репозиторий |
| `docs/MODULE_SPEC.md` | Общий контракт модулей; находится вне Git-репозитория Toolbox |
| `docs/DESIGN.md` | Общие правила оформления; находится вне Git-репозитория Toolbox |
| `rune-toolbox/modules/` | Резервный каталог модулей для dev, сейчас не основной |
| `rune-toolbox.exe` | Отдельный исполняемый файл в корне экосистемы; изменения исходников сами его не обновляют |

**Где хост ищет модули (0.14.0):** dev и production используют `%LOCALAPPDATA%/runedeluxe/programs/modules` (либо `RUNE_HOME/programs/modules`). `module_root_dev.go` и `module_root_prod.go` вызывают `installedModuleRoot`: соседние исходные `modules` используются только для первоначального переноса отсутствующих модулей. Обновления исходников нужно отдельно собирать и развёртывать; пользовательские модули вручную кладутся в установленный каталог. `data/<id>` — отдельное хранилище, которое создаётся автоматически. Dev-хост по-прежнему запускается из `bin/dev` через `wails3 dev`.

**Граница ответственности:** Toolbox читает манифест, управляет процессами и показывает общие вкладки. Специфичная логика Telegram или телеметрии живёт в соответствующем модуле. Общая схема настроек и собственный веб-интерфейс — два доступных способа настройки модуля.

## Режим фокуса Хаба (0.10.0)

`frontend/src/App.vue` хранит локальный флаг `focused`, доступный только для View/Overlay; смена модуля, вкладки или переход в настройки Хаба сбрасывает его. Кнопка Maximize находится справа в строке WorkspaceTabs. CSS в `style.css` схлопывает колонку sidebar и grid-обёртку masthead за 200 мс, без перемещения или пересоздания iframe. `Titlebar.vue` получает имя/статус модуля и показывает «Назад» вместо бренда. Скрытые sidebar/masthead inert; при возврате фокус восстанавливается на Maximize. Нативное окно, HUD, контекст iframe и контракты модулей не меняются.

## Toolbox: куда идти за изменением

Все пути этого раздела относительно `rune-toolbox/`.

| Задача | Файлы / точки входа |
|---|---|
| Окно, трей, регистрация сервиса и событий | `main.go`, `tray_icon.go`, `frontend/src/desktop.ts`. На Windows включён WebView2CompositionHosting: нативный hit-test всех границ/углов работает и поверх iframe модулей |
| Иконки приложения и трея | `assets/branding/production/rune-toolbox.svg` — утверждённый мастер A. `assets/branding/production/app-icon.svg` — увеличенная компоновка иконки; `build/appicon.png` → Windows ICO / macOS ICNS; `tray_icon.go` встраивает светлый и тёмный монохромные PNG из `assets/branding/production/` |
| API между Vue и Go | `modulemanager.go`: `ScanModules`, `SaveConfig`, `SetAutostart`, `StartService`, `StopService`, `RunAction`, `PickPath`, `ClearLogs`, `GetModuleView` |
| Обнаружение модулей, конфиг, автозапуск, shutdown | `internal/modules/manager.go`: `Manager`, `ScanModules`, `SaveConfig`, `Shutdown`, `readConfig`, `writeConfig`; `autostart.go` — user override в `.toolbox.json` через `SetAutostart` |
| Поля манифеста, схема настроек и валидация | `internal/modules/types.go`; соответствующие UI-типы — `frontend/src/modules/types.ts` |
| Команда, аргументы, env, stdout/stderr, завершение | `internal/modules/process.go`: `start`, `readOutput`, `stop`, `moduleEnvironment` |
| Дерево процессов Windows | `internal/modules/process_windows.go`: Job Object, скрытый приостановленный запуск, attach/resume, остановка дерева |
| Дерево процессов Unix | `internal/modules/process_unix.go` |
| IPC, логи, уведомления, ревизии состояния | `internal/modules/events.go`: `consume`, `publishStateLocked`, `logLocked` |
| Интерфейс модуля | `internal/modules/ui.go`: string/static JSON-контракт и валидация; `view.go`: `GetModuleView` и URL-readiness; `static_view.go`: отдельный loopback origin на модуль, os.Root для публичной папки, очистка серверов при removal/change/shutdown |
| Состояние Vue и вызовы Go | `frontend/src/modules/useModuleHub.ts`: `reloadModules`, `perform`, `toggleService`, обработчик `module:event` |
| Сборка экрана и выбор модуля | `frontend/src/App.vue` |
| Какие вкладки доступны | `frontend/src/modules/navigation.ts`: `moduleTabs`; отображение — `components/WorkspaceTabs.vue` |
| Встроенный веб-интерфейс | `frontend/src/components/ModuleView.vue`: ожидание сервера, iframe, передача темы |
| Действия и подтверждения | `frontend/src/components/ModuleActions.vue` — текст кнопки берётся из `action.label` |
| Настройки из схемы | `frontend/src/components/ModuleSettings.vue`, `SettingsField.vue`, `ToggleSwitch.vue`; необязательный `settings_schema[].category` группирует поля, один sticky Save/Reset для всей формы при dirty; отдельный немедленный автозапуск. Number/display:slider + min/max/step/unit |
| Консоль / шапка / список модулей | `frontend/src/components/ConsolePanel.vue`, `ModuleHeader.vue`, `ModuleSidebar.vue` |
| Цвета, шрифты, компоновка | `frontend/src/style.css` |
| Синхронизация версии приложения | `scripts/version.mjs`; источник — `frontend/package.json` |

`frontend/bindings/` генерируется Wails из Go API. Менять исходный Go-контракт и перегенерировать bindings, не поддерживать их вручную.

### Потоки данных

1. `ScanModules` → `manifest.json` + `config.json` → snapshots → `useModuleHub` → список модулей и рабочая область.
2. Тумблер → `StartService` / `StopService` → `Manager` → дерево процесса. Кнопка действия → `RunAction` → тот же executable с `default_args + action.args`.
   Для служб с URL-интерфейсом начальный статус — warn «Запускается». Модуль передаёт ok через IPC после готовности сервера, поэтому создание процесса само по себе не включает зелёный индикатор.
3. Процесс получает cwd модуля, `TOOLBOX_CONFIG` (путь к JSON) и `TOOLBOX_MODULE_DIR`. Обычные строки → консоль; `@@HUB:` JSON → progress/status/notify.
4. Go отправляет `module:event` с `moduleID` и `revision`. Vue отсекает устаревшие ревизии и буферизует события во время сканирования.
5. Сохранение формы → `SaveConfig` → JSON; работающий service/hybrid перезапускается.
6. `ui` → локальный HTTP(S)-URL с ожиданием сервера или `{type: "static", entry: "ui/index.html"}` с раздачей публичной папки через Toolbox → iframe. После загрузки сообщение `rune:theme` передаёт `--color-*` и `--font-*`; модуль сам применяет переменные.

Вкладки: «Интерфейс» при наличии `ui`, «Действия» при непустых actions, «Настройки» для service/hybrid или непустой settings_schema, «Консоль» всегда. Для URL-интерфейса service/hybrid нужен запущенный процесс; статический интерфейс доступен независимо от службы. Голые строки с HTML-путями и `file://` не поддерживаются. Статическая utility без actions/autostart может не иметь command. Статическая раздача не добавляет IPC/API и постоянное хранилище для HTML.

## Telegram Relay (`modules/tg-relay`)

Тип `hybrid`. Настройка `port` в config.json задаёт порт сервиса (по умолчанию 8000). Дескриптор UI `{type: "url", url: "http://localhost:8000", port_setting: "port"}` привязывает встроенный интерфейс к этому значению через `ui.go` и `view.go`. Сохранение настроек перезапускает службу. Порт читается в `backend/relay/config.py`. Статус службы содержит «Доступен», адрес остаётся в уведомлениях и MCP Config.

Запуск из манифеста: `uv run --project backend --locked python -u -X utf8 -m relay`. Без флага действия поднимает сервер; действия `--open` и `--check` открывают браузер и проверяют готовность соответственно.

| Участок | Файл относительно модуля |
|---|---|
| CLI, резервирование порта 127.0.0.1:8000, Uvicorn, Hub IPC | `backend/relay/__main__.py` |
| FastAPI, REST `/api/*`, WebSocket `/ws`, локальный доступ, раздача собранного UI, MCP | `backend/relay/api.py` |
| Оркестрация, белый список, agent/manual, очередь обновлений и журнал | `backend/relay/service.py`: `Relay` |
| Telegram-соединение, авторизация, прокси | `backend/relay/telegram.py`: `Telegram` |
| SQLite, настройки и журнал; пути DATA и DIST | `backend/relay/store.py`: `Store` |
| Типы, сообщения, кнопки, ошибки | `backend/relay/models.py` |
| MCP-инструменты и аудит вызовов | `backend/relay/mcp.py` |
| Основной UI, чат, WS/reconnect, диалоги, обработка темы хоста | `frontend/src/App.vue` |
| Настройки Telegram и прокси | `frontend/src/RelaySettings.vue` |
| Общая оболочка диалогов | `frontend/src/RelayDialog.vue` |
| REST-клиент, заголовок X-TG-Relay, клиентские типы | `frontend/src/api.ts` |
| Самостоятельный стиль / зависимости и команды | `frontend/src/style.css`, `frontend/package.json`, `backend/pyproject.toml` |
| Подробный сценарий настройки и MCP | `README.md` |

Данные: `.data/relay.sqlite3` (Telegram-сессия, настройки, ключ MCP, белый список, журнал). Каталог можно переопределить через `TG_RELAY_DATA_DIR`. Секреты и содержимое базы в карту не копировать, состояние при правках сохранять.

Два независимых переключателя: тумблер Toolbox управляет процессом; **Agent Active / Paused** внутри Relay управляет доступом MCP. После запуска агент на паузе. Порт задаётся в общей форме Toolbox, настройки Telegram открываются в интерфейсе Relay.

Известная причина конфликта: отдельно запущенный Relay занимает порт 8000 и принадлежит своему launcher. Toolbox не управляет чужим процессом. Текущий launcher заранее резервирует порт и сообщает конкретную ошибку через IPC; хост сохраняет этот текст при аварийном выходе.

## PC Control (`modules/pc-control`)

Версия `0.4.0`, тип `service`, запуск `./pc-control.exe`, без `ui`; действие `audio_status` (`--diagnose`) читает аудио. `overlay.quick_toggle` и `quick_actions` дают авто-карточку. Основной сценарий: заполнить настройки Toolbox → включить тумблер → `/start` в личном чате с ботом.

Реализованы громкость/±10%/mute, блокировка Windows, скриншот основного монитора. Один текстовый пульт: `/start` всегда отправляет новый пульт; `/panel` и `/newpanel` убраны; `/lock` и `/screen` доступны командами. Фото отправляются отдельно, с кнопками замены через editMessageMedia и удаления. Текущий аудиовыход показан по имени; переключение выходов пока только предусмотрено портом AudioOutputs.

Задержка единая для действий и refresh (0 отключает), `/start` и `/help` не ограничены. Разрешения работают после сохранения формы; цепочка false → config → core проверена.

Шапка модуля: `banner.png`, подключена через поле `banner` в манифесте.

Категории в манифесте: Telegram, Разрешённые функции, Прокси. Значения по-прежнему сохраняются плоско.

Настройки: bot_token, owner_id, request_delay_seconds (slider 0–10 с, шаг 0.1), allow_volume, allow_lock, allow_screenshot, proxy_enabled/type/host/port/username/password. HTTP CONNECT и SOCKS5 поддерживают авторизацию и подключение без неё. Все запросы Bot API, включая фото, используют этот транспорт.

Слои: `internal/control` (команды/порты) → `internal/app` (авторизация/исполнение), реализации в `internal/platform/windows`, Telegram в `internal/telegram`. `cmd/pc-control/main.go` собирает зависимости. Будущий мобильный транспорт вызывает тот же app.Service после собственной аутентификации. Telegram не является зависимостью core.

Подробная карта файлов: [ARCHITECTURE.md](../../modules/pc-control/docs/ARCHITECTURE.md). Настройка/сборка: [README.md](../../modules/pc-control/README.md). Зафиксированный объём и будущие функции: [PC_CONTROL_PLAN.md](PC_CONTROL_PLAN.md).

Диагностика: Bot API выдаёт код и очищенное описание ошибки, токен маскируется. Widgets удалены: `sendMessage` / `editMessageText` / `answerCallbackQuery`, inline callbacks. Startup настраивает callback_query_mode=default и меню команд. Требуется Bot API 10.5+.

Важное: `config.json` с секретами и `.data/telegram.json` не коммитятся. Store хранит offset, один текущий panel_id и последние 32 ID фото под mutex; миграция игнорирует старый массив panels виджетов. После правок Go нужно остановить модуль и пересобрать exe; Hub не компилирует установленные модули. Реальный бот проверяется владельцем, автоматические проверки используют fake OS и локальный Bot API.

## Быстрая диагностика

| Симптом | С чего начать |
|---|---|
| Нет модуля в списке | Выбранный module root → manifest id совпадает с именем каталога → `ScanResult.issues` → `validateManifest` |
| Непонятная кнопка действия | `actions[].label/args/style/confirm` → `ModuleActions.vue` → `RunAction` |
| Нет настроек | Непустая `settings_schema`? Если настройки собственные — открыть интерфейс модуля |
| Тумблер не запускает службу | Консоль и IPC status → команда/env → занятый порт → дерево процессов |
| Не грузится интерфейс | URL: loopback HTTP(S), служба и ответ GET. Static: descriptor → HTML в отдельной публичной папке → относительные assets → `GetModuleView` → iframe; ошибки дают Retry |
| Статус расходится с процессом | `process.go`, `events.go`, `running` против `status`, ревизии событий во Vue |
| UI изменился только в dev | Проверить, какая копия exe запущена; dev не обновляет корневой production-exe |

## Проверки и актуализация

Из `rune-toolbox/`: `go test ./...`, `go vet ./...`, `npm --prefix frontend run build`, `node scripts/version.mjs --check`.
Из `modules/pc-control/`: `go test ./...`, `go vet ./...`, `powershell -ExecutionPolicy Bypass -File ./build.ps1`, `./pc-control.exe --diagnose` (read-only).
Из `modules/tg-relay/`: `uv run --project backend --locked python -m unittest discover -s backend/tests -v`, `npm --prefix frontend run build`.


После правок обновлять владельца логики, пути, точки входа, запуск, порты и известные ограничения. При расхождении карты и кода уточнить карту по коду. Не хранить здесь PID, временные сессии, реальные токены, содержимое config.json или SQLite.

## Overlay HUD (Toolbox 0.8.0)

| Ответственность | Файлы |
|---|---|
| Единственное прозрачное окно, монитор, хоткей Ctrl+Shift+R, interactive/HUD, команды макета | overlay_service.go; регистрация сервиса/tray — main.go |
| RPC моста, core-backed alarms и dedup уведомлений | overlay_bridge.go |
| Windows HWND, WS_EX_LAYERED/TRANSPARENT/NOACTIVATE, возврат фокуса и выбор монитора | overlay_native_windows.go; другие платформы — overlay_native_other.go |
| Preferences v2, миграция pins → widgets, атомарное сохранение | internal/overlay/store.go, %APPDATA%/RuneToolbox/overlay_state.json |
| Координаты относительно монитора, дефолтная раскладка, clamp и политика видимости | internal/overlay/layout.go |
| Манифест overlay, тип widget, ограничения | internal/modules/types.go |
| Раздача HTML, инжекция CSS/bridge, widget data, notes files, action payload | internal/modules/overlay.go, overlay_bridge.js, overlay-fonts; static_view.go использует origin namespace overlay:ID |
| Каталог для HUD без повторного сканирования | Manager.OverlayManifests; RefreshWidgets синхронизирует раскладку после ScanModules |
| Первичная установка UI-only модулей | bundled_modules.go, bundled-modules/rune-timer (0.1.0) и rune-notes (0.1.1); только отсутствующие каталоги |
| Vue-поверхность и toolbar/picker | main.ts → overlay/OverlayRoot.vue по surface=overlay; surface=pinned больше не используется |
| Свободный виджет: host controls, pointer capture, 8 resize-ручек, keyboard | overlay/HudWidget.vue; геометрия — geometry.ts |
| Авто-карточка и custom iframe | overlay/ModuleOverlay.vue, WidgetFrame.vue; source/origin checks и подтверждение опасных действий |
| Хоткей и стиль | overlay/OverlaySettings.vue, overlay.css; shared DESIGN.md раздел HUD canvas |

Нативных окон на каждый pin больше нет. Snapshot: interactive, visible, widgets. Политика видимости окна: interactive || есть visible && pinned. HUD всегда пропускает клики целиком; opacity отдельных виджетов — CSS. Манифесты и JS-методы модулей сохранены, bridge context дополнен interactive/pinned. Смена режима не пересоздаёт iframe. Focus loss не закрывает редактор; Esc/хоткей/кнопка закрытия переводят в HUD.

Состояние макета: x/y/width/height/pinned/visible/opacity на модуль. HideAll выключает и открепляет, ResetLayout сбрасывает только координаты/размеры. Старые pins мигрируют с удалением 32px toolbar из высоты; per-window clickThrough больше не применяется. Хоткей, alarms/dedup и .data модулей сохраняются. Обычный static ui остаётся theme-only; overlay.entry получает RuneOverlay. Полный контракт — shared MODULE_SPEC.md.

Проверки: go test ./...; go vet ./...; npm --prefix frontend run build; node scripts/overlay-geometry.test.mjs; version --check. Тесты состояния покрывают миграцию/atomic persistence, режимы, скрытие/закрепление, reset, invalid input, viewport bounds, alarms и dedup. Headless браузер с настоящим Go-сервисом проверил Vue drag/resize → диск, opacity, picker, HUD без chrome/scrim и hide-all. Нативная проверка остановлена физическим Esc пользователя; WinAPI display/click-through/focus и несколько мониторов не считать проверенными браузерным стендом.

## Ярлык меню «Пуск» (0.8.1)

scripts/install-start-menu.ps1: с -Build собирает production в bin/release, обновляет ../rune-toolbox.exe и создаёт пользовательский Programs/Rune Toolbox.lnk через WScript.Shell. TargetPath/IconLocation указывают на production-exe, WorkingDirectory — корень RuneEcosystem. Это сохраняет соседний modules и не зависит от dev-сервера. Без -Build переустанавливает только ярлык; опциональный ExecutablePath задаёт другой путь. Не добавляет автозапуск Windows и не требует elevation.

## Первые кадры HUD (0.8.2)

Окно HUD отключает собственные DWM show/hide transitions (DWMWA_TRANSITIONS_FORCEDISABLED), системные настройки анимации не меняются. DisableFramelessWindowDecorations + dark theme относятся только к overlay. fitMonitor не вызывает SetBounds на тех же координатах; applyWindow вызывает Show/Hide лишь при реальной смене видимости. overlayAppearance меняет ExStyle только при отличии и инициализирует native alpha 255 только при добавлении WS_EX_LAYERED. Это убирает лишние fullscreen redraw/composition resets при каждом хоткее и RPC-обновлении. Сам scrim остаётся rgba(0,0,0,.45).

frontend/index.html выбирает overlay-surface и прозрачный фон до загрузки модулей/CSS, а main.ts только монтирует Vue. Проверка с заблокированным main.ts подтверждает прозрачность html/body/#app до запуска Vue и тёмный bootstrap основного окна. Визуальный DWM-эффект требует проверки на целевой Windows; браузерный тест не подтверждает отсутствие субкадровой вспышки.

Справка DWM: https://learn.microsoft.com/en-us/windows/win32/api/dwmapi/ne-dwmapi-dwmwindowattribute

## GitHub-репозитории (0.8.3)

Все пять репозиториев находятся под orriginalo: rune-toolbox, rune-pc-control, rune-telegram-relay, rune-timer, rune-notes. Установленные каталоги сохраняют manifest.id: pc-control, tg-relay, rune-timer, rune-notes. Заметки и таймер имеют собственные Git-репозитории в ../modules, а их встроенные исходники остаются в bundled-modules. config.json, .data и .toolbox.json не публикуются.

docs/DESIGN.md и docs/MODULE_SPEC.md — копии общих ../docs для самостоятельного клонирования Toolbox. При обновлении общего контракта/дизайна синхронизировать копии в той же задаче. Telegram Relay 0.1.2 включает накопленные до публикации изменения входа, повторного запроса кода и баннер.

## File notebook and Arrangement (0.9.0)

- OverlayRoot.vue owns a transient arranging toggle, false on entry/exit. HudWidget.vue gates drag/resize/outline/opacity with interactive && arranging; pin/hide stay available during normal interaction.
- WidgetFrame.vue sends public mode hub/overlay/hud and stable surface hub/overlay. overlay_bridge.js updates body[data-mode] and live RuneOverlay.context on init/context changes. ModuleOverlay and the existing Hub Widget tab stay in use; the tab reuses workspace-view CSS to fill available height.
- internal/modules/text_files.go: notes_dir-scoped list/read/delete + backward-compatible SaveOverlayText(...TextSaveOptions). Root/os.Root boundaries, strict basenames/extensions, regular files, UTF-8/1MiB, atomic overwrite, optional expectedUpdatedAt conflict guard; text-files change events. overlay_bridge.go routes the RPC, normalizes old alarm surface names.
- Rune Notes 0.2.0: overlay/notebook.mjs owns file state, serialized writes/recovery/migration/search; widget.js owns DOM and actions; style.css owns 3 presentations. Installed repo is ../modules/rune-notes; mirror runtime files in bundled-modules/rune-notes. User notes/config/.data are excluded from Git.
- Rune Timer 0.1.1 uses stable context.surface for sound ownership after hub/overlay/hud changes; fallback preserves older hosts.
- Tests: Go text_files_test.go covers actual filesystem CRUD/conflicts/invalid paths/links/size/collision compatibility. Node tests in rune-notes/tests/notebook.test.mjs cover migration, save/retry/recovery, stale writers/copy, full-text search and delete. Headless browser against the real Go bridge checked the unchanged Hub Widget tab, all three contexts without remount, autosave/new/delete/search and Arrangement toggle. Test data uses temporary directories; no real user notes are read in probes.

## Rune Backup (`modules/rune-backup`)

Версия 0.3.0, hybrid: один Go-бинарник `rune-backup.exe` со встроенными `web/` через embed. Собственный IPv4 loopback HTTP-сервер, по умолчанию 18420; `ui` использует `{type:"url", url:"http://127.0.0.1:18420", port_setting:"port"}`. Общие настройки Toolbox: backup_dir, port, auto_backup. Без Node/Vite и сборки фронтенда.

- `main.go` — запуск службы/CLI действий, HTTP API, проверка Host/Origin и заголовка X-Rune-Backup для мутаций, асинхронные jobs.
- `internal/backup/store.go` — `.data/profiles.json`, настройки, атомарные записи и валидация. Toolbox владеет корневым config.json; модуль владеет `.data/config.json` с excluded_games и расписанием сейвов. Разделение предотвращает потерю исключений при сохранении настроек Хаба.
- `archive.go` — ZIP с backup_meta.json и numbered sources, подсчёт размеров, исключения, ротация keep_last. Restore сверяет исходные пути с текущим профилем, проверяет CRC и пути всех файлов, создаёт pre-restore без исключений перед заменой; отдельная распаковка не перезаписывает существующие файлы. Страховочные архивы не ротируются.
- `engine.go`, `lock_windows.go`, `scheduler.go` — общий межпроцессный OS lock для службы и быстрых действий, job.json для UI и stdout @@HUB: progress/status/notify; планировщик каждые 30 с, last_run/last_attempt в state.json.
- `ludusavi.go` — GitHub Releases, проверка размера/digest при наличии, безопасная установка в bin/ludusavi.exe, приватный --config .data/ludusavi, --api. Каждый бэкап заново сканирует игры, вычитает excluded_games, отправляет имена через stdin. Пустая выборка не превращается в «все игры».
- `web/index.html`, `web/style.css`, `web/app.js` — навигация «Профили / Игры / Восстановление», заголовок «Сохранения игр», сетка профилей в 2 колонки, независимая прокрутка списка игр и закреплённые действия, поиск без изменения выбора, двухколоночное восстановление. Прогресс 2px виден только при running. Ререндер чекбоксов сохраняет scroll/focus; счётчики запросов отсекают устаревшие ответы. `web/icons.js` — локальные Lucide SVG с ISC-лицензией. Диалоги, polling job и локальные шрифты сохраняются. API не выставляет произвольную раздачу пользовательских файлов.

Actions `backup_auto`, `backup_saves`, `backup_all` запускаются с `--action` и вынесены в overlay.quick_actions. Для Интерфейса нужен запущенный сервис; CLI-действия работают отдельно. Бинарник собирается scripts/build.ps1. Исходники — отдельный локальный репозиторий; конфиги, .data, bin и exe исключены. Первое использование: выбрать папку в Настройках → сохранить → включить службу → создать профиль либо скачать Ludusavi и просканировать игры. Подробные правила восстановления и ограничения находятся в README.md модуля.

Rune Backup 0.2.2: `web/loading.js` разделяет pending/ready/error, рисует статические скелетоны и отсекает устаревшие ответы. `app.js` запускает независимые загрузки сводки/профилей, игр, Ludusavi и начального статуса; снимки зависят от загрузки профилей. Фоновое обновление сохраняет данные; смена контекста показывает скелетон. Ошибка первичной загрузки даёт Retry, связанные действия заблокированы до готовности данных.

Rune Backup 0.3.0: `internal/backup/paths.go` нормализует личные пути профилей в USERPROFILE/APPDATA/LOCALAPPDATA, переносит старые Windows Users-пути, хранит исходные known folders в необязательном metadata.path_roots. `GET /api/restore-plan/{id}?filename=...` отдаёт исходные/итоговые пути и token; HTTP restore_profile на место требует plan_token и проверяет его до изменений. `archive.go` пишет в сопоставленные папки текущего пользователя и оттуда делает pre-restore; защита профиля/ZIP-путей/коллизий сохраняется. `ludusavi_paths.go` добавляет restore redirects во временную копию YAML-конфига для игровых путей Windows Users, сохраняет порядок ручных правил и удаляет временный каталог. `web/app.js` показывает план со скелетоном, блокирует действия до готовности и включает конечные пути в существующее подтверждение. Содержимое восстанавливаемых файлов не переписывается.


## Shared data, recovery and module installation (0.13.0)

- `internal/storage/`: Layout (RUNE_HOME or LOCALAPPDATA/runedeluxe), no-overwrite migration, deployable program copy, host-data lease.
- `internal/modules/manager.go`: NewWithData separates record.dir (code) and dataDirectory() (shared config/private data); legacy New is retained for isolated tests. Config/autostart/overlay persistence use dataDirectory. Notes migrates files to shared notes/; bridge expands %TOOLBOX_DATA_DIR%.
- `internal/modules/recovery.go` + `recovery_snapshot.go`: authenticated ephemeral loopback data snapshot; managed service writers pause/resume, active actions refuse snapshot.
- `module_root_prod.go`, `module_install_root.go`: production programs/modules, bootstrap from legacy sibling modules when present. As of 0.14.0, development and production share the installed programs/modules root; source siblings only bootstrap missing modules.
- `internal/installer/`, `module_install_service.go`, `internal/modules/install.go`: GitHub CLI clone → pinned commit/recipe preview → tool checks → isolated argv build → validated atomic runtime swap/rollback; cancel/log polling; existing Git source checkouts are protected.
- `frontend/src/components/ModuleInstaller.vue`: installer in Hub Settings; generated ModuleManager bindings expose prepare/start/cancel/status.
- Backup `internal/backup/recovery.go`, `programs*.go`, `recovery_lock.go`, root `recover*.go`: kit export/hash verification, Windows registry + WinGet inventory, standalone console recovery using existing archive/Ludusavi engine. `web/` adds Pереустановка tab. Private data at data/rune-backup/.data, config at data/rune-backup/config.json; binary remains programs/modules/rune-backup.
- Every maintained module now has module.build.json; no automatic SDK provisioning. Relay source/runtime needs uv; Go exes are usable without Go after kit installation.
- Migration retains old source data intentionally. Archives remain in backup_dir (currently on a separate disk), not in module code or cache. No tokens/session contents belong in this map.

Developer deployment: `go run ./cmd/install -exe bin/release/rune-toolbox.exe -modules ../modules` stages runtime files, preserves previous code under cache/previous, verifies the host executable hash and refuses deployment while a host data lease is held. `scripts/install-start-menu.ps1 -Build` calls it. Development can resume previously running services through the session-only `RUNE_RESUME_MODULES` comma-separated IDs; no autostart preferences are changed.

Wails SingleInstance is keyed by the shared data root: a repeated Start Menu launch raises the existing main window instead of starting another writer (dev and production share this identity). Separate RUNE_HOME roots remain independent.


## Archive import and manual data creation (0.14.0)

- `internal/installer/archive.go`: bounded ZIP reader, one nested Rune manifest, wrapper flattening, path/type/CRC/size checks, private distribution-file exclusion, cancellable streaming into staging.
- `module_install_service.go`: ImportModuleArchive + existing cancel/status API; operation_id makes repeated fast completions observable. `main.go` enables native file drop for the single marked installer target in the main window.
- `frontend/src/components/ModuleInstaller.vue`: native file picker and ZIP drop zone; successful import refreshes the catalog through the existing installed event. GitHub build preview remains available.
- `internal/modules/install.go`: validates local executable/static UI/widget entries before touching the active runtime, then performs the existing swap/rollback.
- `internal/modules/manager.go`: ScanModules creates shared data/<id> before migration; writeJSONFile recreates parents before atomic writes. This fixes config-*.tmp failures for manually added modules with no prior private files.
- `module_root_dev.go`: now shares production's programs/modules catalog via installedModuleRoot; missing legacy/source siblings bootstrap once, existing installed code is not overwritten by source scans. Data/settings remain centralized.
- Tests: archive traversal/collisions/symlinks/ambiguity/cancellation, nested import and replacement, existing settings preserved, broken ZIP leaves old code, first manual scan/save without a data directory.
- Backup 0.4.1: recovery UI uses latest profile ZIP bytes from the profiles response and independent read-only GET /api/recovery-storage. The latter counts actual Ludusavi store files; large stores keep only that card loading. Creation/export engine is unchanged.

### Installer transport and entry point — Toolbox 0.14.1

- ModuleInstaller.vue exposes one installation button with local ZIP / remote GitHub choices, a keyboard-accessible menu and a focused repository dialog. Wails owns DOM drop handling; no competing Vue drop.prevent handler.
- module_drop_windows.go registers DragAcceptFiles on main runtime readiness, intercepts WM_DROPFILES for that HWND only, converts DPI coordinates and delegates to Wails DOM hit-testing. module_drop_other.go is the non-Windows no-op. Existing marked-target validation remains in main.go.
- Validation includes Windows native-message delivery to the ZIP importer, DPI conversion tests, and menu/picker/remote-dialog flows.

Toolbox 0.14.2: ModuleSidebar is a permanent native drop target (module-sidebar-drop); file drags show a temporary overlay above its contents. Both accepted targets route to the same importer. module:archive-drop opens Hub Settings for progress/errors and catalog refresh via ModuleInstaller.

### Toolbox 0.15.0 — Explorer transport, installation progress, ordering

- `module_drop_ole_windows.go` registers an IDropTarget with RegisterDragDrop on the main HWND/UI thread after OleInitialize. CF_HDROP is requested with DVASPECT_CONTENT / lindex=-1; ReleaseStgMedium releases borrowed data. Enter/leave emits module:file-drag, motion and drop route through existing Wails DOM hit-testing after screen/client/DPI conversion. WM_DROPFILES remains a fallback, not the Explorer hover transport. Composition hosting and HUD behavior remain unchanged.
- `internal/installer/archive.go` optionally reports real selected-package uncompressed bytes while reading; `module_install_service.go` exposes source/processed_bytes/total_bytes and the separate activation phase. `InstallProgress.vue` renders progress in either installer surface; repository preparation/build is indeterminate rather than a fabricated percentage.
- `ModuleSidebar.vue` uses SortableJS fallback pointer sorting (180ms, reduced-motion aware), avoiding the native file-drop channel. Alt+Up/Down also reorders focused module rows. `module_order.go` stores the ID list atomically in data/rune-toolbox/module_order.json; newly discovered modules append to the current order. Save errors remain visible.

Toolbox 0.15.1: SortableJS only starts pointer reordering from .module-drag-handle (GripVertical at the left of each module row); clicking the handle does not open the module. Alt+Up/Down remains available on focused rows.

Toolbox 0.15.2: internal/modules/install_rename_windows.go retries directory swaps for up to 5s only on Windows access/sharing/lock failures; other platforms retain a single rename. Activation and rollback both use this helper; failed rollback is reported with the preserved previous-version directory instead of being ignored. No destination is deleted to force replacement.

## Dota Meta — wisdom FX (Toolbox 0.18.1, dota-meta 2.4.0)

Source is now tracked separately in modules/dota-meta (local Git repository), captured from the manually installed v2.3.0. Runtime remains programs/modules/dota-meta; data remains data/dota-meta. main.py LiveGSIState.ingest feeds wisdom_fx.py under its existing lock. WisdomAlerts uses GSI game clock and matchid, emits stdout type:fx for the 30s warning and spawn, deduplicates paused/repeated frames and skips stale catch-up after reconnect. Toggle wisdom_fx is independent from compact HUD timers. overlay/fx.html + fx.css + fx.js render a click-through Dota-styled card at horizontal center /42% viewport height, use onFx/fxDone and finish in5/6.5s. No widget needs to be enabled. dota_fonts.py imports Reaver/Radiance from the local Dota installation at service startup; font binaries stay ignored/local, game files are read only. module.build.json includes both Python helpers and the overlay directory. test_wisdom_fx.py covers clock boundaries, dedup, new matches, config disable and actual stdout ingest.