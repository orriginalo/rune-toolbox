// Injected before module scripts. RPC deadlines deliberately use native timers.
const runeLifecycle = (() => {
  const nativeTimeout = window.setTimeout.bind(window);
  const nativeClear = window.clearTimeout.bind(window);
  const nativeFrame = window.requestAnimationFrame.bind(window);
  const nativeCancelFrame = window.cancelAnimationFrame.bind(window);
  const tasks = new Map(), animations = new Set();
  const style = document.createElement('style');
  style.textContent = 'body[data-paused="true"],body[data-paused="true"] *{animation-play-state:paused!important}';
  document.head.append(style);
  let paused = false, serial = 0x40000000;
  function schedule(id, task) {
    if (paused) return;
    if (task.frame) {
      task.native = nativeFrame((time) => {
        tasks.delete(id);
        task.callback(time);
      });
    } else {
      task.due = performance.now() + task.remaining;
      task.native = nativeTimeout(() => {
        if (!tasks.has(id)) return;
        if (task.interval) {
          task.remaining = task.delay;
          schedule(id, task);
        } else tasks.delete(id);
        if (typeof task.callback === 'function') task.callback.apply(window, task.args);
        else (0, eval)(String(task.callback));
      }, task.remaining);
    }
  }
  function timer(callback, delay, args, interval) {
    const id = serial++, duration = Math.max(0, Math.min(Number(delay) || 0, 2147483647));
    const task = { callback, args, interval, delay: duration, remaining: duration };
    tasks.set(id, task); schedule(id, task); return id;
  }
  function cancel(id) {
    const task = tasks.get(id);
    if (task) {
      task.frame ? nativeCancelFrame(task.native) : nativeClear(task.native);
      tasks.delete(id);
    } else nativeClear(id);
  }
  window.setTimeout = (fn, delay, ...args) => timer(fn, delay, args, false);
  window.setInterval = (fn, delay, ...args) => timer(fn, delay, args, true);
  window.clearTimeout = window.clearInterval = cancel;
  window.requestAnimationFrame = (callback) => {
    const id = serial++, task = { frame: true, callback };
    tasks.set(id, task); schedule(id, task); return id;
  };
  window.cancelAnimationFrame = (id) => {
    if (tasks.has(id)) cancel(id); else nativeCancelFrame(id);
  };
  function setPaused(value) {
    if (paused === value) return;
    paused = value;
    document.body.dataset.paused = String(paused);
    if (paused) {
      for (const task of tasks.values()) {
        if (task.frame) nativeCancelFrame(task.native);
        else { nativeClear(task.native); task.remaining = Math.max(0, task.due - performance.now()); }
      }
      for (const animation of document.getAnimations()) {
        if (animation.playState === 'running') { animations.add(animation); animation.pause(); }
      }
    } else {
      for (const [id, task] of tasks) schedule(id, task);
      for (const animation of animations) if (animation.playState === 'paused') animation.play();
      animations.clear();
    }
  }
  return { setPaused, nativeTimeout, nativeClear };
})();
