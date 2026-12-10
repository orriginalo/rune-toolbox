(async () => {
  const api = window.RuneOverlay,
    context = await api.ready;
  document.body.innerHTML =
    '<main class="notes"><textarea aria-label="Черновик заметки" placeholder="Запиши мысль…" spellcheck="true"></textarea><p id="status" role="status"></p><footer><button id="save">Сохранить в .md</button><button id="clear">Очистить</button><span class="hint">Ctrl + Enter</span></footer></main>';
  const text = document.querySelector("textarea"),
    status = document.querySelector("#status"),
    save = document.querySelector("#save");
  let pending = Promise.resolve(),
    saving = false,
    stamp = 0;
  function apply(value) {
    if (typeof value === "string") value = { text: value, updated: 0 };
    if (
      value &&
      typeof value.text === "string" &&
      (value.updated || 0) >= stamp
    ) {
      stamp = value.updated || 0;
      if (text.value !== value.text) text.value = value.text;
    }
  }
  apply(await api.getSetting("draft"));
  function draft() {
    const value = { text: text.value, updated: Date.now() };
    stamp = value.updated;
    pending = pending
      .catch(() => {})
      .then(() => api.setSetting("draft", value));
    pending.catch(
      (error) =>
        (status.textContent = "Черновик не сохранён: " + String(error)),
    );
    return pending;
  }
  text.oninput = () => {
    status.textContent = "";
    void draft();
  };
  async function saveNote() {
    if (saving || !text.value.trim()) return;
    saving = true;
    save.disabled = true;
    const content = text.value;
    status.textContent = "Сохранение…";
    try {
      await pending;
      const dir = await api.getSetting("notes_dir"),
        now = new Date(),
        pad = (n) => String(n).padStart(2, "0"),
        filename = `note-${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}-${pad(now.getHours())}-${pad(now.getMinutes())}-${pad(now.getSeconds())}.md`;
      await api.saveTextFile(dir, filename, content);
      if (text.value === content) {
        text.value = "";
        await draft();
      }
      status.textContent = "Сохранено ✓";
      text.focus();
    } catch (error) {
      status.textContent = String(error);
    } finally {
      saving = false;
      save.disabled = false;
    }
  }
  save.onclick = () => void saveNote();
  text.onkeydown = (e) => {
    if (e.ctrlKey && e.key === "Enter") {
      e.preventDefault();
      void saveNote();
    }
  };
  document.querySelector("#clear").onclick = () => {
    text.value = "";
    void draft();
    status.textContent = "";
    text.focus();
  };
  api.onMessage((event) => {
    if (
      event.type === "module" &&
      event.kind === "overlay" &&
      event.data?.key === "draft"
    )
      apply(event.data.value);
    if (
      event.type === "context" &&
      event.visible &&
      event.interactive !== false &&
      context.mode === "overlay"
    )
      text.focus();
  });
  if (context.visible && context.interactive !== false) text.focus();
})().catch((error) => (document.body.textContent = String(error)));
