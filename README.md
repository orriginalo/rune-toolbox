# Welcome to Your New Wails3 Project!

Congratulations on generating your Wails3 application! This README will guide you through the next steps to get your project up and running.

## Getting Started

1. Navigate to your project directory in the terminal.

2. To run your application in development mode, use the following command:

   ```
   wails3 dev
   ```

   This will start your application and enable hot-reloading for both frontend and backend changes.

3. To build your application for production, use:

   ```
   wails3 build
   ```

   This will create a production-ready executable in the `build` directory.

## Exploring Wails3 Features

Now that you have your project set up, it's time to explore the features that Wails3 offers:

1. **Check out the examples**: The best way to learn is by example. Visit the `examples` directory in the `v3/examples` directory to see various sample applications.

2. **Run an example**: To run any of the examples, navigate to the example's directory and use:

   ```
   go run .
   ```

   Note: Some examples may be under development during the alpha phase.

3. **Explore the documentation**: Visit the [Wails3 documentation](https://v3.wails.io/) for in-depth guides and API references.

4. **Join the community**: Have questions or want to share your progress? Join the [Wails Discord](https://discord.gg/JDdSxwjhGf) or visit the [Wails discussions on GitHub](https://github.com/wailsapp/wails/discussions).

## Project Structure

Take a moment to familiarize yourself with your project structure:

- `frontend/`: Contains your frontend code (HTML, CSS, JavaScript/TypeScript)
- `main.go`: The entry point of your Go backend
- `app.go`: Define your application structure and methods here
- `wails.json`: Configuration file for your Wails project

## Next Steps

1. Modify the frontend in the `frontend/` directory to create your desired UI.
2. Add backend functionality in `main.go`.
3. Use `wails3 dev` to see your changes in real-time.
4. When ready, build your application with `wails3 build`.

Happy coding with Wails3! If you encounter any issues or have questions, don't hesitate to consult the documentation or reach out to the Wails community.

## Rune Toolbox: интерфейс модуля

Поле `ui` поддерживает два варианта:

- `"ui": "http://localhost:8000"` — модуль раздаёт свой интерфейс; для service/hybrid сначала включите службу.
- `"ui": { "type": "static", "entry": "ui/index.html" }` — Toolbox раздаёт содержимое папки `ui` сам, включая HTML, CSS, JS и изображения. Экран доступен и при выключенной службе. Для utility без действий и автозапуска команда/исполняемый файл не нужны.

Для статики используйте отдельную публичную папку, относительные ссылки на ресурсы и `base: './'` в Vite. Настройки и секреты храните вне этой папки. Прямые строки с путём и `file://` не поддерживаются. Раздача файлов не добавляет API для общения с бэкендом модуля. Полный контракт: `../docs/MODULE_SPEC.md`.

Вкладка «Настройки» доступна для service/hybrid (автозапуск) или при непустом `settings_schema`. Модуль с собственным интерфейсом может размещать свои настройки в нём. Кнопки действий используют `actions[].label` из манифеста.

После загрузки iframe получает сообщение `rune:theme` с объектом `variables`, содержащим CSS-переменные `--color-*` и `--font-*`. Модуль может применить их через обработчик `message`, проверяющий `event.source === window.parent`.

## Оверлей и виджеты — 0.7.0

**Ctrl + Shift + R** открывает панель виджетов. Esc или повторное сочетание прячет её. Хоткей меняется в «Настройки → Оверлей»; открыть панель можно и из меню трея.

В комплекте «Таймер» (5/15/25 минут и своё время, пауза, сброс, уведомление) и «Заметки» (общий сохраняемый черновик, Ctrl+Enter экспортирует Markdown). Папка заметок задаётся в настройках модуля; по умолчанию Documents/RuneNotes. Кнопка закрепления оставляет виджет отдельным окном поверх приложений. При наведении доступны перетаскивание, прозрачность, пропуск кликов и открепление. Если виджет пропускает клики, откройте главный оверлей — управление временно вернётся.

Модули подключаются через overlay в manifest.json: собственный статический HTML либо стандартная карточка из quick_toggle/quick_actions. Встроенные HTML-виджеты получают window.RuneOverlay для настроек, безопасного сохранения текста, действий и уведомлений. Полный контракт — ../docs/MODULE_SPEC.md; расположение кода — docs/MODULE_MAP.md. PC Control 0.4.0 демонстрирует авто-карточку службы с проверкой аудио.

Закрепление и хоткей хранятся в %APPDATA%/RuneToolbox/overlay_state.json. Черновики и состояние таймера — в .data/overlay.json соответствующего модуля. Первичная установка встроенных модулей сохраняет существующие каталоги без перезаписи; обновления их файлов пока применяются отдельно. Обычные topmost-окна не гарантируют отображение поверх exclusive fullscreen.
