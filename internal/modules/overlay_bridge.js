(() => {
  const pending = new Map(),
    listeners = new Set(),
    beforeHide = new Set(),
    inFlight = new Set();
  const fxListeners = new Set(),
    fxPending = [];
  let lastFxEvent = 0;
  function dispatchFx(event) {
    lastFxEvent = event.eventId;
    if (!fxListeners.size) {
      if (fxPending.length < 32) fxPending.push(event);
      return;
    }
    for (const callback of fxListeners) {
      try {
        Promise.resolve(callback(event.payload, event.eventId)).catch(
          console.error,
        );
      } catch (error) {
        console.error(error);
      }
    }
  }
  let serial = 0,
    hostOrigin = "*";
  let release;
  const context = {};
  const ready = new Promise((r) => (release = r));
  function call(method, args = {}) {
    const operation = ready.then(
      () =>
        new Promise((resolve, reject) => {
          const id = String(++serial),
            timer = runeLifecycle.nativeTimeout(() => {
              pending.delete(id);
              reject(Error("Toolbox не ответил"));
            }, 15000);
          pending.set(id, { resolve, reject, timer });
          parent.postMessage(
            { type: "rune:overlay:call", id, method, args },
            hostOrigin,
          );
        }),
    );
    inFlight.add(operation);
    operation.then(
      () => inFlight.delete(operation),
      () => inFlight.delete(operation),
    );
    return operation;
  }
  function dispatch(event) {
    for (const callback of listeners) {
      try {
        callback(event);
      } catch (error) {
        console.error(error);
      }
    }
  }
  addEventListener("message", (e) => {
    if (e.source !== parent) return;
    const d = e.data;
    if (d?.type === "rune:overlay:init") {
      hostOrigin = e.origin;
      Object.assign(context, d);
      context.paused = d.surface === "overlay" && d.visible === false;
      context.mode =
        d.mode === "workspace" ? "hub" : d.mode === "pinned" ? "hud" : d.mode;
      document.body.dataset.mode = context.mode;
      document.body.dataset.role = d.role || "widget";
      if (d.role === "fx") {
        document.documentElement.style.setProperty(
          "background",
          "transparent",
          "important",
        );
        document.body.style.setProperty(
          "background",
          "transparent",
          "important",
        );
      }
      document.body.dataset.pinned = String(d.pinned ?? d.mode === "pinned");
      for (const [k, v] of Object.entries(d.variables || {}))
        document.documentElement.style.setProperty(k, v);
      release(context);
      dispatch({
        type: "context",
        mode: context.mode,
        surface: d.surface,
        visible: d.visible,
        interactive: d.interactive,
        pinned: d.pinned,
        paused: context.paused,
      });
      runeLifecycle.setPaused(context.paused);
      return;
    }
    if (e.origin !== hostOrigin) return;
    if (d?.type === "rune:fx:event" && context.role === "fx") {
      dispatchFx(d);
      return;
    }
    if (d?.type === "rune:overlay:prepare-hide") {
      (async () => {
        try {
          await Promise.all([...beforeHide].map((callback) => callback()));
          await Promise.all([...inFlight]);
          parent.postMessage(
            { type: "rune:overlay:hide-ready", id: d.id },
            hostOrigin,
          );
        } catch (error) {
          parent.postMessage(
            { type: "rune:overlay:hide-ready", id: d.id, error: String(error) },
            hostOrigin,
          );
        }
      })();
      return;
    }
    if (d?.type === "rune:overlay:result") {
      const p = pending.get(d.id);
      if (!p) return;
      runeLifecycle.nativeClear(p.timer);
      pending.delete(d.id);
      d.error ? p.reject(Error(d.error)) : p.resolve(d.value);
    }
    if (d?.type === "rune:overlay:event") dispatch(d.event);
  });
  window.RuneOverlay = Object.freeze({
    ready,
    get context() {
      return context;
    },
    emitFx: (payload) => call("emitFx", { payload }),
    onFx: (callback) => {
      fxListeners.add(callback);
      ready.then(() => {
        if (fxListeners.has(callback)) {
          parent.postMessage({ type: "rune:fx:ready" }, hostOrigin);
          while (fxPending.length && fxListeners.size)
            dispatchFx(fxPending.shift());
        }
      });
      return () => {
        fxListeners.delete(callback);
        if (!fxListeners.size)
          ready.then(() =>
            parent.postMessage({ type: "rune:fx:not-ready" }, hostOrigin),
          );
      };
    },
    fxDone: (eventId = lastFxEvent) =>
      ready.then(() =>
        parent.postMessage({ type: "rune:fx:done", eventId }, hostOrigin),
      ),
    runAction: (actionId, payload) => call("runAction", { actionId, payload }),
    getSetting: (key) => call("getSetting", { key }),
    setSetting: (key, value) => call("setSetting", { key, value }),
    saveTextFile: (dirPath, filename, content, options = {}) =>
      call("saveTextFile", { dirPath, filename, content, options }),
    listTextFiles: () => call("listTextFiles"),
    readTextFile: (filename) => call("readTextFile", { filename }),
    deleteTextFile: (filename, options = {}) =>
      call("deleteTextFile", { filename, options }),
    notify: (title, message, key = "", options = {}) =>
      call("notify", { title, message, key, options }),
    scheduleNotification: (key, deadline, title, message) =>
      call("scheduleNotification", { key, deadline, title, message }),
    cancelNotification: (key) => call("cancelNotification", { key }),
    onMessage: (callback) => {
      listeners.add(callback);
      return () => listeners.delete(callback);
    },
    onBeforeHide: (callback) => {
      beforeHide.add(callback);
      return () => beforeHide.delete(callback);
    },
  });
  addEventListener("keydown", (e) => {
    if (e.key === "Escape") {
      e.preventDefault();
      parent.postMessage({ type: "rune:overlay:escape" }, hostOrigin);
    }
  });
  parent.postMessage({ type: "rune:overlay:ready" }, "*");
})();
