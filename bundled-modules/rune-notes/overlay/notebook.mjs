// File-backed editor state shared by the hub/overlay presentation.
export function createNotebook(api, changed, surface = "hub") {
  const state = {
    files: [],
    filename: null,
    content: "",
    updatedAt: "",
    dirty: false,
    saving: false,
    loading: true,
    error: "",
    conflict: false,
    search: "",
    searching: false,
    matches: null,
  };
  const recoveryKey = "notes_recovery_" + surface;
  let serial = Promise.resolve(),
    backupTail = Promise.resolve(),
    timer,
    epoch = 0,
    searchTurn = 0,
    disposed = false;
  const cache = new Map();
  const emit = () => {
    if (!disposed) changed(state);
  };
  function fail(error) {
    state.error = String(error).replace(/^Error: /, "");
    state.conflict = state.error.includes("CONFLICT:");
    emit();
  }
  function enqueue(fn) {
    const result = serial.then(fn);
    serial = result.catch(fail);
    return result;
  }
  function backup() {
    const value = state.dirty
      ? {
          filename: state.filename,
          content: state.content,
          updatedAt: state.updatedAt,
          editedAt: Date.now(),
        }
      : null;
    backupTail = backupTail
      .catch(() => {})
      .then(() => api.setSetting(recoveryKey, value));
    backupTail.catch(fail);
    return backupTail;
  }
  async function refresh() {
    state.files = await api.listTextFiles();
    if (state.search.trim()) await search(state.search);
    else emit();
  }
  async function selectInternal(filename, publish = true) {
    state.loading = true;
    emit();
    try {
      const doc = filename
        ? await api.readTextFile(filename)
        : { filename: null, content: "", updatedAt: "" };
      Object.assign(state, doc, { dirty: false, error: "", conflict: false });
      epoch++;
      if (filename) cache.set(filename, doc);
      if (publish) await api.setSetting("notes_selected", filename);
    } finally {
      state.loading = false;
      emit();
    }
  }
  async function saveInternal(copy = false) {
    if (!state.dirty && !copy) return;
    const content = state.content,
      original = state.filename,
      version = epoch;
    if (!original && !content.trim()) return;
    state.saving = true;
    state.error = "";
    emit();
    try {
      await backupTail.catch(() => {});
      const dir = await api.getSetting("notes_dir");
      const filename = !copy && original ? original : newFilename(content);
      const path = await api.saveTextFile(
        dir,
        filename,
        content,
        !copy && original
          ? { overwrite: true, expectedUpdatedAt: state.updatedAt }
          : {},
      );
      const actual = path.split(/[\\/]/).pop();
      const doc = await api.readTextFile(actual);
      if (doc.content !== content)
        throw Error(
          "CONFLICT: файл изменился во время сохранения. Сохраните копию.",
        );
      state.filename = actual;
      state.updatedAt = doc.updatedAt;
      state.conflict = false;
      state.dirty = epoch !== version;
      cache.set(actual, doc);
      await backup();
      await api.setSetting("notes_selected", actual);
      await refresh();
    } finally {
      state.saving = false;
      emit();
    }
  }
  function edit(content) {
    state.content = content;
    state.dirty = true;
    epoch++;
    emit();
    void backup();
    clearTimeout(timer);
    if (!state.conflict)
      timer = setTimeout(() => {
        void flush().catch(() => {});
      }, 400);
  }
  function flush() {
    clearTimeout(timer);
    return enqueue(() => saveInternal());
  }
  function select(filename) {
    return enqueue(async () => {
      await saveInternal();
      await selectInternal(filename);
    });
  }
  function newNote() {
    return enqueue(async () => {
      await saveInternal();
      await selectInternal(null);
      await backup();
    });
  }
  function saveCopy() {
    return enqueue(() => saveInternal(true));
  }
  function remove() {
    const selected = state.filename;
    return enqueue(async () => {
      if (state.filename !== selected)
        throw Error("Выбрана другая заметка. Повторите удаление.");
      await saveInternal();
      if (state.filename !== selected)
        throw Error("Выбрана другая заметка. Повторите удаление.");
      if (!state.filename) return;
      await api.deleteTextFile(state.filename, {
        expectedUpdatedAt: state.updatedAt,
      });
      await refresh();
      await selectInternal(state.files[0]?.filename || null);
      await backup();
    });
  }
  async function initialize() {
    try {
      if (!api.listTextFiles || !api.readTextFile)
        throw Error("Для блокнота нужен Rune Toolbox 0.9.0 или новее.");
      await refresh();
      // Preserve the original scratchpad as a real file once, without replacing
      // an existing user note or importing twice from simultaneous views.
      const migrated = await api.getSetting("notes_file_migration");
      const legacy = await api.getSetting("draft");
      const text = typeof legacy === "string" ? legacy : legacy?.text;
      if (!migrated && text?.trim()) {
        const dir = await api.getSetting("notes_dir");
        let filename = "Черновик Rune.md";
        try {
          await api.saveTextFile(dir, filename, text, {
            overwrite: true,
            expectedUpdatedAt: "",
          });
        } catch (error) {
          if (!String(error).includes("CONFLICT:")) throw error;
          const existing = await api.readTextFile(filename);
          if (existing.content !== text)
            filename = (await api.saveTextFile(dir, filename, text))
              .split(/[\\/]/)
              .pop();
        }
        await api.setSetting("notes_file_migration", filename);
        await api.setSetting("notes_selected", filename);
        await refresh();
      }
      const selected = await api.getSetting("notes_selected");
      await selectInternal(
        state.files.some((f) => f.filename === selected)
          ? selected
          : state.files[0]?.filename || null,
        false,
      );
      const recovery = await api.getSetting(recoveryKey);
      if (recovery && typeof recovery.content === "string") {
        const same =
          recovery.filename === state.filename &&
          recovery.content === state.content;
        if (!same) {
          state.filename = recovery.filename || null;
          state.content = recovery.content;
          state.updatedAt = recovery.updatedAt || "";
          state.dirty = true;
          state.error = "Восстановлен несохранённый текст";
          epoch++;
          emit();
        } else await api.setSetting(recoveryKey, null);
      }
    } catch (error) {
      fail(error);
      throw error;
    } finally {
      state.loading = false;
      emit();
    }
  }
  async function synchronize(event) {
    if (disposed || state.loading) return;
    try {
      if (event.type === "module" && event.kind === "overlay") {
        if (event.data?.key === "text-files") {
          await refresh();
          if (
            !state.dirty &&
            !state.saving &&
            event.data.value?.filename === state.filename
          ) {
            await selectInternal(
              state.files.some((f) => f.filename === state.filename)
                ? state.filename
                : state.files[0]?.filename || null,
              false,
            );
          }
        }
        if (
          event.data?.key === "notes_selected" &&
          event.data.value !== state.filename &&
          !state.dirty &&
          !state.saving
        )
          await selectInternal(event.data.value, false);
      }
      if (event.type === "context") {
        if (event.interactive === false || event.mode === "hud") await flush();
        if (!event.visible) return;

        await refresh();
        const selected = await api.getSetting("notes_selected");
        if (
          !state.dirty &&
          !state.saving &&
          selected !== state.filename &&
          state.files.some((f) => f.filename === selected)
        )
          await selectInternal(selected, false);
        else if (!state.dirty && state.filename && !state.saving)
          await selectInternal(state.filename, false);
      }
    } catch (error) {
      fail(error);
    }
  }
  async function search(query) {
    state.search = query;
    const turn = ++searchTurn;
    if (!query.trim()) {
      state.matches = null;
      state.searching = false;
      emit();
      return;
    }
    state.searching = true;
    emit();
    const queue = [...state.files],
      matches = new Set(),
      needle = query.trim().toLocaleLowerCase();
    await Promise.all(
      Array.from({ length: 4 }, async () => {
        while (queue.length && turn === searchTurn && !disposed) {
          const file = queue.shift();
          let doc = cache.get(file.filename);
          if (doc?.updatedAt !== file.updatedAt) {
            try {
              doc = await api.readTextFile(file.filename);
              cache.set(file.filename, doc);
            } catch {
              doc = { content: file.preview };
            }
          }
          if (
            (file.filename + "\n" + doc.content)
              .toLocaleLowerCase()
              .includes(needle)
          )
            matches.add(file.filename);
        }
      }),
    );
    if (turn === searchTurn) {
      state.matches = matches;
      state.searching = false;
      emit();
    }
  }
  return {
    state,
    initialize,
    edit,
    flush,
    select,
    newNote,
    saveCopy,
    remove,
    refresh,
    search,
    synchronize,
    dispose() {
      disposed = true;
      searchTurn++;
      clearTimeout(timer);
    },
  };
}
export function newFilename(content = "") {
  const now = new Date(),
    p = (n) => String(n).padStart(2, "0");
  let stem = (content.split(/\r?\n/).find((line) => line.trim()) || "Заметка")
    .replace(/^\s*#+\s*/, "")
    .replace(/[<>:"/\\|?*\x00-\x1f]/g, " ")
    .trim()
    .replace(/^\.+/, "");
  while (new TextEncoder().encode(stem).length > 90)
    stem = Array.from(stem).slice(0, -1).join("");
  return `${stem || "Заметка"}-${now.getFullYear()}-${p(now.getMonth() + 1)}-${p(now.getDate())}-${p(now.getHours())}-${p(now.getMinutes())}-${p(now.getSeconds())}.md`;
}
export function noteTitle(filename) {
  return filename?.replace(/\.(md|txt)$/i, "") || "Новая заметка";
}
