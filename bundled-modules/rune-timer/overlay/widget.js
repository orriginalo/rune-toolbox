(async () => {
  const api = window.RuneOverlay,
    context = await api.ready;
  document.body.innerHTML =
    '<main class="timer"><output class="time" aria-label="Оставшееся время">25:00</output><div class="presets"><button data-min="5">5м</button><button data-min="15">15м</button><button data-min="25">25м</button><input id="duration" aria-label="Своя длительность" title="Минуты или ЧЧ:ММ:СС" value="25:00" inputmode="numeric"></div><div class="progress" role="progressbar" aria-label="Ход таймера" aria-valuemin="0" aria-valuemax="100"><span></span></div><div class="controls"><button id="start">Старт</button><button id="reset">Сброс</button><span id="status" role="status"></span></div></main>';
  const $ = (s) => document.querySelector(s),
    status = $("#status");
  let state = {
      duration: 1500000,
      remaining: 1500000,
      endAt: 0,
      running: false,
      key: "",
    },
    busy = false,
    finishing = false,
    audio,
    sounded = "";
  const stored = await api.getSetting("timer_state");
  if (stored && typeof stored === "object") state = { ...state, ...stored };
  function remaining() {
    return state.running
      ? Math.max(0, state.endAt - Date.now())
      : state.remaining;
  }
  function format(ms) {
    const n = Math.ceil(ms / 1000),
      s = String(n % 60).padStart(2, "0"),
      m = String(Math.floor(n / 60) % 60).padStart(2, "0");
    return n >= 3600
      ? `${String(Math.floor(n / 3600)).padStart(2, "0")}:${m}:${s}`
      : `${String(Math.floor(n / 60)).padStart(2, "0")}:${s}`;
  }
  function render() {
    const left = remaining();
    $(".time").textContent = format(left);
    $(".timer").dataset.running = String(state.running);
    $("#start").textContent = state.running
      ? "Пауза"
      : left === 0
        ? "Заново"
        : "Старт";
    const progress = state.duration
      ? Math.max(0, Math.min(1, 1 - left / state.duration))
      : 0;
    $(".progress span").style.transform = `scaleX(${progress})`;
    $(".progress").setAttribute(
      "aria-valuenow",
      String(Math.round(progress * 100)),
    );
    if (document.activeElement !== $("#duration"))
      $("#duration").value = format(state.duration);
  }
  async function persist() {
    await api.setSetting("timer_state", state);
  }
  function sound() {
    if (!audio || audio.state !== "running") return;
    const oscillator = audio.createOscillator(),
      gain = audio.createGain();
    oscillator.type = "sine";
    oscillator.frequency.value = 660;
    gain.gain.setValueAtTime(0, audio.currentTime);
    gain.gain.linearRampToValueAtTime(0.08, audio.currentTime + 0.03);
    gain.gain.exponentialRampToValueAtTime(0.001, audio.currentTime + 0.6);
    oscillator.connect(gain);
    gain.connect(audio.destination);
    oscillator.start();
    oscillator.stop(audio.currentTime + 0.65);
  }
  function unlockSound() {
    try {
      audio ??= new AudioContext();
      void audio.resume();
    } catch {}
  }
  async function work(fn) {
    if (busy) return;
    busy = true;
    status.textContent = "";
    try {
      await fn();
    } catch (error) {
      status.textContent = String(error);
    } finally {
      busy = false;
      render();
    }
  }
  async function finish() {
    if (finishing || !state.running || remaining() > 0) return;
    finishing = true;
    const key = state.key;
    state = { ...state, running: false, remaining: 0, endAt: 0 };
    render();
    try {
      await persist();
      await api.notify("Таймер", "Время вышло", key);
      status.textContent = "Время вышло";
    } catch (error) {
      status.textContent = String(error);
    } finally {
      finishing = false;
    }
  }
  $("#start").onclick = () => {
    unlockSound();
    void work(async () => {
      if (state.running) {
        const left = remaining();
        await api.cancelNotification(state.key);
        state = { ...state, running: false, remaining: left, endAt: 0 };
        await persist();
      } else {
        const left = state.remaining || state.duration,
          key = crypto.randomUUID();
        state = {
          ...state,
          running: true,
          remaining: left,
          endAt: Date.now() + left,
          key,
        };
        await persist();
        try {
          await api.scheduleNotification(
            key,
            state.endAt,
            "Таймер",
            "Время вышло",
          );
        } catch (error) {
          state = { ...state, running: false, endAt: 0 };
          await persist();
          throw error;
        }
      }
    });
  };
  async function reset(duration = state.duration) {
    if (state.key) await api.cancelNotification(state.key);
    state = {
      duration,
      remaining: duration,
      endAt: 0,
      running: false,
      key: "",
    };
    await persist();
  }
  $("#reset").onclick = () => void work(() => reset());
  document
    .querySelectorAll("[data-min]")
    .forEach(
      (button) =>
        (button.onclick = () =>
          void work(() => reset(Number(button.dataset.min) * 60000))),
    );
  $("#duration").onchange = () =>
    void work(async () => {
      const parts = $("#duration").value.trim().split(":").map(Number);
      let seconds = 0;
      if (parts.some((n) => !Number.isFinite(n) || n < 0) || parts.length > 3)
        throw Error("Введите минуты или ММ:СС");
      if (parts.length === 1) seconds = parts[0] * 60;
      else if (parts.length === 2) seconds = parts[0] * 60 + parts[1];
      else seconds = parts[0] * 3600 + parts[1] * 60 + parts[2];
      if (seconds < 1 || seconds > 86400)
        throw Error("От 1 секунды до 24 часов");
      await reset(Math.round(seconds) * 1000);
    });
  api.onMessage((event) => {
    if (
      event.type === "module" &&
      event.kind === "overlay" &&
      event.data?.key === "timer_state"
    ) {
      state = event.data.value;
      render();
    }
    if (event.type === "notification" && event.key === state.key) {
      if (
        event.soundMode === (context.surface || context.mode) &&
        sounded !== event.key
      ) {
        sounded = event.key;
        sound();
      }
      void finish();
      status.textContent = "Время вышло";
    }
  });
  render();
  setInterval(() => {
    render();
    void finish();
  }, 150);
})().catch((error) => {
  document.body.textContent = String(error);
});
