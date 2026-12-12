import { createNotebook, noteTitle } from "./notebook.mjs";
const api = window.RuneOverlay;
const context = await api.ready;
const surface = context.surface || (context.mode === "hub" ? "hub" : "overlay");
document.body.innerHTML = `
<main class="notebook" aria-label="Блокнот">
 <aside class="note-sidebar" aria-label="Список заметок">
  <div class="list-heading"><span>Заметки</span><button class="new-note" title="Новая заметка · Ctrl+N">+ Новая</button></div>
  <input id="search" type="search" placeholder="Поиск заметок" aria-label="Поиск заметок" autocomplete="off">
  <div id="note-list" class="note-list"></div>
 </aside>
 <section class="note-editor" aria-label="Редактор заметки">
  <div class="compact-toolbar"><select id="note-select" aria-label="Выбрать заметку"></select><button class="new-note" title="Новая заметка · Ctrl+N">+ Новая</button></div>
  <h2 id="note-title">Новая заметка</h2>
  <textarea id="editor" aria-label="Текст заметки" placeholder="Запиши мысль…" spellcheck="true"></textarea>
  <div id="hud-content" class="hud-content"></div>
  <div id="confirm-delete" class="delete-confirm" role="alertdialog" aria-label="Удалить файл заметки?" hidden><span>Удалить файл заметки?</span><button id="delete-yes" class="danger">Удалить</button><button id="delete-no">Отмена</button></div>
  <footer class="editor-toolbar"><span id="save-status" role="status" aria-live="polite"></span><button id="save-copy" hidden>Сохранить копию</button><button id="refresh" title="Обновить список файлов" aria-label="Обновить список файлов">↻</button><button id="delete" title="Удалить заметку" aria-label="Удалить заметку">Удалить</button><button id="save" class="primary" title="Сохранить · Ctrl+Enter">Сохранить</button></footer>
 </section>
</main>`;
const $ = (selector) => document.querySelector(selector),
  editor = $("#editor"),
  list = $("#note-list"),
  selector = $("#note-select"),
  status = $("#save-status");
let deleteTarget = null;
let ready = false,
  searchTimer,
  renderSignature = "";
const notebook = createNotebook(api, render, surface);
async function action(work) {
  try {
    await work();
  } catch {
    /* state owns the visible error and recoverable text */
  }
}
function render(state) {
  const mode = document.body.dataset.mode;
  if (deleteTarget && deleteTarget !== state.filename) {
    $("#confirm-delete").hidden = true;
    deleteTarget = null;
  }
  if (editor.value !== state.content) {
    const start = editor.selectionStart,
      end = editor.selectionEnd;
    editor.value = state.content;
    if (document.activeElement === editor)
      editor.setSelectionRange(
        Math.min(start, editor.value.length),
        Math.min(end, editor.value.length),
      );
  }
  editor.readOnly = mode === "hud" || state.loading;
  $("#note-title").textContent = noteTitle(state.filename, state.content);
  $("#hud-content").textContent = state.content;
  status.textContent =
    state.error ||
    (state.saving
      ? "Сохраняю…"
      : state.dirty
        ? "Не сохранено"
        : state.filename
          ? "Сохранено"
          : "Сохраняется автоматически");
  status.dataset.error = String(Boolean(state.error));
  $("#save-copy").hidden = !state.conflict;
  $("#save").disabled = state.loading || state.saving || !state.dirty;
  $("#delete").disabled = state.loading || !state.filename || state.saving;
  const signature = JSON.stringify([
    state.files,
    state.filename,
    state.search,
    state.searching,
    state.matches && [...state.matches],
  ]);
  if (signature !== renderSignature) {
    renderSignature = signature;
    const focused = document.activeElement?.dataset.filename;
    list.replaceChildren();
    const files = state.files.filter(
      (file) => !state.matches || state.matches.has(file.filename),
    );
    for (const file of files) {
      const button = document.createElement("button");
      button.className = "note-row";
      button.dataset.filename = file.filename;
      button.setAttribute(
        "aria-current",
        String(file.filename === state.filename),
      );
      button.title = file.filename;
      const title = document.createElement("strong");
      title.textContent = noteTitle(file.filename, file.preview);
      const preview = document.createElement("span");
      preview.textContent = file.preview || "Пустая заметка";
      button.append(title, preview);
      list.append(button);
    }
    if (!files.length) {
      const empty = document.createElement("p");
      empty.className = "empty-notes";
      empty.textContent = state.searching
        ? "Ищу…"
        : state.search
          ? "Ничего не найдено"
          : "Здесь появятся твои записи";
      list.append(empty);
    }
    if (focused)
      [...list.querySelectorAll("button")]
        .find((button) => button.dataset.filename === focused)
        ?.focus();
    selector.replaceChildren();
    if (!state.filename) {
      const option = new Option("Новая заметка", "");
      selector.add(option);
    }
    for (const file of state.files)
      selector.add(
        new Option(noteTitle(file.filename, file.preview), file.filename),
      );
    selector.value = state.filename || "";
  }
}
async function focusAfter(work) {
  await action(work);
  if (document.body.dataset.mode !== "hud") editor.focus();
}
editor.addEventListener("input", () => notebook.edit(editor.value));
editor.addEventListener("blur", () => {
  if (ready) void action(() => notebook.flush());
});
selector.addEventListener("change", () => {
  $("#confirm-delete").hidden = true;
  void focusAfter(() => notebook.select(selector.value || null));
});
list.addEventListener("click", (event) => {
  const button = event.target.closest("[data-filename]");
  if (button) {
    $("#confirm-delete").hidden = true;
    void focusAfter(() => notebook.select(button.dataset.filename));
  }
});
document.querySelectorAll(".new-note").forEach(
  (button) =>
    (button.onclick = () => {
      $("#confirm-delete").hidden = true;
      void focusAfter(() => notebook.newNote());
    }),
);
$("#search").oninput = () => {
  clearTimeout(searchTimer);
  searchTimer = setTimeout(
    () => void action(() => notebook.search($("#search").value)),
    120,
  );
};
$("#save").onclick = () => void focusAfter(() => notebook.flush());
$("#save-copy").onclick = () => void focusAfter(() => notebook.saveCopy());
$("#refresh").onclick = () =>
  void action(() =>
    notebook.synchronize({
      type: "context",
      visible: true,
      mode: document.body.dataset.mode,
    }),
  );
$("#delete").onclick = () => {
  deleteTarget = notebook.state.filename;
  $("#confirm-delete").hidden = false;
  $("#delete-no").focus();
};
$("#delete-no").onclick = () => {
  $("#confirm-delete").hidden = true;
  editor.focus();
};
$("#delete-yes").onclick = () => {
  if (deleteTarget !== notebook.state.filename) return;
  $("#confirm-delete").hidden = true;
  void focusAfter(() => notebook.remove());
};
window.addEventListener("keydown", (event) => {
  if (document.body.dataset.mode === "hud") return;
  if (event.ctrlKey && event.key === "Enter") {
    event.preventDefault();
    void action(() => notebook.flush());
  }
  if (event.ctrlKey && event.code === "KeyN") {
    event.preventDefault();
    void focusAfter(() => notebook.newNote());
  }
});
api.onBeforeHide?.(() => notebook.flush());
api.onMessage((event) => {
  if (!ready) return;
  void notebook.synchronize(event);
  if (event.type === "context") {
    $("#confirm-delete").hidden = true;
    if (
      event.mode === "overlay" &&
      event.visible &&
      event.interactive !== false
    )
      editor.focus();
    render(notebook.state);
  }
});
try {
  await notebook.initialize();
  ready = true;
  render(notebook.state);
  if (context.mode === "overlay" && context.visible) editor.focus();
} catch {
  render(notebook.state);
}
