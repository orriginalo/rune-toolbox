# Rune Toolbox

A Windows desktop hub for personal modules, with a transparent HUD, widgets, full-screen effects and shared module data. Built with Wails v3, Go and Vue 3 / TypeScript.

Download the Windows x64 installer from [Releases](https://github.com/orriginalo/rune-toolbox/releases). It adds Rune Toolbox to Start and installs WebView2 when needed. Update controls are in Hub Settings; downloads can run automatically and restart requires your command.

See [release and signing instructions](docs/RELEASING.md), the [module contract](docs/MODULE_SPEC.md), [design system](docs/DESIGN.md) and [code map](docs/MODULE_MAP.md).

For development, install Go matching go.mod, Node.js and Wails v3.0.0, then run npm ci --prefix frontend and wails3 dev -config ./build/config.yml -port 9245. For a production build run wails3 build BIN_DIR=bin/release; packaging instructions are in the release guide.

## Rune Toolbox: интерфейс модуля

Поле `ui` поддерживает два варианта:

- `"ui": "http://localhost:8000"` — модуль раздаёт свой интерфейс; для service/hybrid сначала включите службу.
- `"ui": { "type": "static", "entry": "ui/index.html" }` — Toolbox раздаёт содержимое папки `ui` сам, включая HTML, CSS, JS и изображения. Экран доступен и при выключенной службе. Для utility без действий и автозапуска команда/исполняемый файл не нужны.

Для статики используйте отдельную публичную папку, относительные ссылки на ресурсы и `base: './'` в Vite. Настройки и секреты храните вне этой папки. Прямые строки с путём и `file://` не поддерживаются. Раздача файлов не добавляет API для общения с бэкендом модуля. Полный контракт: `../docs/MODULE_SPEC.md`.

Вкладка «Настройки» доступна для service/hybrid (автозапуск) или при непустом `settings_schema`. Модуль с собственным интерфейсом может размещать свои настройки в нём. Кнопки действий используют `actions[].label` из манифеста.

После загрузки iframe получает сообщение `rune:theme` с объектом `variables`, содержащим CSS-переменные `--color-*` и `--font-*`. Модуль может применить их через обработчик `message`, проверяющий `event.source === window.parent`.

## Оверлей и виджеты — 0.9.0

**Ctrl + Shift + R** открывает полноэкранный HUD-холст на текущем мониторе. Esc или повторный хоткей возвращает в HUD: остаются только закреплённые виджеты, клики проходят в приложение под ними. Если закреплённых виджетов нет, окно скрывается. Хоткей сохранён прежним; он меняется в настройках хаба.

В правом верхнем углу: «Виджеты» с тумблерами видимости, «Скрыть всё», «Сбросить макет» и выход из редактирования. Включите «Расстановка» для перемещения, resize и прозрачности. В обычном режиме остаются название, закрепление и скрытие. Перетаскивайте виджеты за подпись, меняйте размер за любой край/угол, закрепляйте кнопкой Pin. Прозрачность применяется только к контенту. Стрелки на drag-ручке перемещают виджет, на нижнем правом resize-контроле меняют размер; Shift увеличивает шаг до 10px.

В комплекте «Таймер» и «Заметки»; PC Control показывает авто-карточку службы с проверкой аудио. Ctrl+Enter в заметках сохраняет Markdown в notes_dir. По умолчанию это Documents/RuneNotes. Настройки раскладки хранятся в %APPDATA%/RuneToolbox/overlay_state.json; старый формат отдельных окон переносится автоматически. Тексты заметок — обычные .md/.txt в notes_dir. Выбор заметки, аварийное восстановление черновика и состояние таймера — в .data/overlay.json соответствующего модуля.

Модули используют прежний manifest.overlay: HTML либо quick_toggle/quick_actions. window.RuneOverlay добавляет context.interactive/pinned, чтобы контент реагировал на режим без перезагрузки. Полный контракт — ../docs/MODULE_SPEC.md; карта кода — docs/MODULE_MAP.md. Встроенный установщик не перезаписывает существующие каталоги модулей. Окно HUD не внедряется в игры; отображение поверх exclusive fullscreen не гарантируется.

## Запуск из меню «Пуск»

Ярлык текущего пользователя «Rune Toolbox» запускает production-сборку в корне RuneEcosystem, с её иконкой и рабочей папкой рядом с modules. Vite и wails3 dev для такого запуска не нужны. Нажмите Win и введите Rune Toolbox; ярлык можно закрепить через контекстное меню Windows.

Обновить сборку и создать/восстановить ярлык:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File ./scripts/install-start-menu.ps1 -Build
```

Скрипт собирает bin/release/rune-toolbox.exe, копирует его в ../rune-toolbox.exe и создаёт Rune Toolbox.lnk в пользовательской папке Programs. Без -Build он только обновляет ярлык существующего exe. Администраторские права не нужны; автозапуск Windows не включается.

## Репозитории Rune

| Репозиторий | Каталог установленного модуля |
|---|---|
| [rune-pc-control](https://github.com/orriginalo/rune-pc-control) | modules/pc-control |
| [rune-telegram-relay](https://github.com/orriginalo/rune-telegram-relay) | modules/tg-relay |
| [rune-timer](https://github.com/orriginalo/rune-timer) | modules/rune-timer |
| [rune-notes](https://github.com/orriginalo/rune-notes) | modules/rune-notes |

Имя каталога модуля должно совпадать с manifest.id. При клонировании PC Control и Telegram Relay задавайте имя каталога из таблицы. Таймер и заметки доступны и в bundled-modules; bootstrap не перезаписывает существующие установки.

Контракт модулей: [docs/MODULE_SPEC.md](docs/MODULE_SPEC.md). Дизайн: [docs/DESIGN.md](docs/DESIGN.md). Эти файлы включены в репозиторий; в локальной RuneEcosystem рабочие оригиналы также хранятся в ../docs.

Rune Notes 0.2.0 использует один HTML в трёх режимах: hub — список файлов, полный поиск и редактор; overlay — селектор и компактный редактор; hud — заголовок и текст. Автосохранение через 400 мс, Ctrl+Enter сохраняет сразу. Перезапись атомарная, изменения другого редактора защищены проверкой updatedAt; при конфликте доступно «Сохранить копию». Удаление файла требует подтверждения. Старый scratchpad импортируется в .md один раз, исходный draft сохраняется.


## Shared data and recovery (0.13.0)

Personal data lives in `%LOCALAPPDATA%/runedeluxe/data/<module-id>`, runtime programs in `programs/`, temporary source builds in `cache/builds/`. Set `RUNE_HOME` to override the root. Legacy files are copied once and retained. Backup archives keep their configured external location.

In Rune Backup → **Переустановка**, choose a new directory on an external disk and create a recovery kit. On a fresh Windows installation run **Восстановление.cmd**: the same Go binary provides verification, installation and restore without WebView. Read the kit README before restoring; it contains private credentials and is not encrypted.

In Toolbox → **Настройки → Установка модулей**, paste a GitHub repository URL, inspect the pinned commit and module.build.json, install missing tools yourself, then build/install. Requires GitHub CLI authentication for private repositories. Build recipes run trusted repository code under your account. No SDK manager or marketplace is implied.


### ZIP import and manual modules (0.14.0)

Open Settings → Установка модулей and select/drop one ZIP. Toolbox finds one Rune manifest at any wrapper depth and installs its containing directory under `%LOCALAPPDATA%/runedeluxe/programs/modules/<id>`. Packages must contain ready runtime files; static widgets need no build recipe. Private configs/data are excluded from distribution import, existing settings survive updates, and malformed archives leave the active module intact. For source builds, keep using GitHub + module.build.json.

Manual installation: copy a module directory named exactly like manifest.id into the same programs/modules directory and refresh the module list. Its data/<id> folder is created automatically. Development uses this same installed catalog; source checkouts bootstrap missing modules, then require explicit deployment for updates. Full package rules and limits are in docs/MODULE_SPEC.md.
