(() => {
  const pending = new Map(),
    listeners = new Set();
  let serial = 0,
    hostOrigin = "*";
  let release;
  const ready = new Promise((r) => (release = r));
  function call(method, args = {}) {
    return ready.then(
      () =>
        new Promise((resolve, reject) => {
          const id = String(++serial),
            timer = setTimeout(() => {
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
      document.body.dataset.pinned = String(d.pinned ?? d.mode === "pinned");
      for (const [k, v] of Object.entries(d.variables || {}))
        document.documentElement.style.setProperty(k, v);
      release(d);
      dispatch({
        type: "context",
        mode: d.mode,
        visible: d.visible,
        interactive: d.interactive,
        pinned: d.pinned,
      });
      return;
    }
    if (e.origin !== hostOrigin) return;
    if (d?.type === "rune:overlay:result") {
      const p = pending.get(d.id);
      if (!p) return;
      clearTimeout(p.timer);
      pending.delete(d.id);
      d.error ? p.reject(Error(d.error)) : p.resolve(d.value);
    }
    if (d?.type === "rune:overlay:event") dispatch(d.event);
  });
  window.RuneOverlay = Object.freeze({
    ready,
    runAction: (actionId, payload) => call("runAction", { actionId, payload }),
    getSetting: (key) => call("getSetting", { key }),
    setSetting: (key, value) => call("setSetting", { key, value }),
    saveTextFile: (dirPath, filename, content) =>
      call("saveTextFile", { dirPath, filename, content }),
    notify: (title, message, key = "") =>
      call("notify", { title, message, key }),
    scheduleNotification: (key, deadline, title, message) =>
      call("scheduleNotification", { key, deadline, title, message }),
    cancelNotification: (key) => call("cancelNotification", { key }),
    onMessage: (callback) => {
      listeners.add(callback);
      return () => listeners.delete(callback);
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
