<script setup lang="ts">
import { computed, onScopeDispose, ref, useTemplateRef, watch } from "vue";
import { Events } from "@wailsio/runtime";
import { OverlayService, UpdateService } from "../../bindings/changeme";
import type { ModuleManifest } from "../modules/types";
import ModalDialog from "../components/ModalDialog.vue";
const props = defineProps<{
  module: ModuleManifest;
  mode: "overlay" | "pinned" | "workspace";
  visible?: boolean;
  pinned?: boolean;
  interactive?: boolean;
  fx?: boolean;
}>();
const emit = defineEmits<{
  fxReady: [];
  fxDone: [eventId: number];
  fxError: [message: string];
}>();
const updateFrameId = crypto.randomUUID();
watch(() => props.fx, value => {
  void UpdateService.RegisterFrame(updateFrameId, !value).catch(() => {});
}, {immediate:true});
const offUpdate = Events.On("update:prepare", async ({data}) => {
  if (props.fx) return;
  let message = '';
  try { await prepareHide(); } catch(error) { message = String(error); }
  await UpdateService.AckFrame(data.operation, updateFrameId, message).catch(() => {});
});
const frame = useTemplateRef<HTMLIFrameElement>("frame");
const source = ref(""),
  error = ref("");
const confirmation = ref<{
  title: string;
  text: string;
  resolve: (value: boolean) => void;
} | null>(null);
let generation = 0,
  requests = 0;
const paused = computed(
  () => props.mode !== "workspace" && props.visible === false,
);
const deferredEvents = new Map<string, unknown>();
const hideRequests = new Map<
  string,
  {
    resolve: () => void;
    reject: (error: Error) => void;
    timer: ReturnType<typeof setTimeout>;
  }
>();
let frameReady = false,
  hideSerial = 0;
let fxReady = false;
function deliverFx(event: { id: number; payload: unknown }) {
  if (!props.fx || !fxReady || !frame.value?.contentWindow || !source.value)
    return false;
  // Snapshots are Vue proxies; postMessage accepts only plain structured data.
  post({
    type: "rune:fx:event",
    eventId: event.id,
    payload: JSON.parse(JSON.stringify(event.payload)),
  });
  return true;
}
function prepareHide(): Promise<void> {
  if (!frameReady) return Promise.resolve();
  return new Promise((resolve, reject) => {
    const id = String(++hideSerial);
    const timer = setTimeout(() => {
      hideRequests.delete(id);
      reject(new Error("Виджет не подтвердил сохранение. Повторите скрытие."));
    }, 20000);
    hideRequests.set(id, { resolve, reject, timer });
    post({ type: "rune:overlay:prepare-hide", id });
  });
}
defineExpose({ prepareHide, deliverFx });
function variables() {
  const css = getComputedStyle(document.documentElement);
  return Object.fromEntries(
    Array.from(css)
      .filter((k) => k.startsWith("--color-") || k.startsWith("--font-"))
      .map((k) => [k, css.getPropertyValue(k)]),
  );
}
function post(value: unknown) {
  if (frame.value?.contentWindow && source.value)
    frame.value.contentWindow.postMessage(value, new URL(source.value).origin);
}
function init() {
  post({
    type: "rune:overlay:init",
    mode:
      props.mode === "workspace"
        ? "hub"
        : props.interactive === false
          ? "hud"
          : "overlay",
    surface: props.mode === "workspace" ? "hub" : "overlay",
    role: props.fx ? "fx" : "widget",
    visible: props.visible ?? true,
    pinned: props.pinned ?? props.mode === "pinned",
    interactive: props.interactive ?? true,
    paused: paused.value,
    variables: variables(),
  });
  if (!paused.value) {
    for (const event of deferredEvents.values())
      post({ type: "rune:overlay:event", event });
    deferredEvents.clear();
  }
}
function finishConfirm(value: boolean) {
  confirmation.value?.resolve(value);
  confirmation.value = null;
}
async function message(event: MessageEvent) {
  if (
    !source.value ||
    event.source !== frame.value?.contentWindow ||
    event.origin !== new URL(source.value).origin
  )
    return;
  const data = event.data;
  if (props.fx && data?.type === "rune:fx:ready") {
    fxReady = true;
    emit("fxReady");
    return;
  }
  if (props.fx && data?.type === "rune:fx:not-ready") {
    fxReady = false;
    return;
  }
  if (props.fx && data?.type === "rune:fx:done") {
    if (Number.isSafeInteger(data.eventId) && data.eventId >= 0)
      emit("fxDone", data.eventId);
    return;
  }
  if (data?.type === "rune:overlay:ready") {
    frameReady = true;
    init();
    return;
  }
  if (data?.type === "rune:overlay:hide-ready") {
    const pending = hideRequests.get(data.id);
    if (pending) {
      clearTimeout(pending.timer);
      hideRequests.delete(data.id);
      data.error ? pending.reject(new Error(data.error)) : pending.resolve();
    }
    return;
  }
  if (data?.type === "rune:overlay:escape") {
    if (!props.fx && props.mode === "overlay") OverlayService.Hide();
    return;
  }
  if (
    data?.type !== "rune:overlay:call" ||
    typeof data.id !== "string" ||
    typeof data.method !== "string"
  )
    return;
  if (requests >= 32) {
    post({
      type: "rune:overlay:result",
      id: data.id,
      error: "Слишком много запросов",
    });
    return;
  }
  requests++;
  try {
    if (
      props.fx &&
      ["runAction", "emitFx", "scheduleNotification"].includes(data.method)
    )
      throw Error("FX frames cannot start actions or schedule effects");
    if (data.method === "runAction") {
      const action = props.module.actions.find(
        (a) => a.id === data.args?.actionId,
      );
      if (!action) throw Error("Неизвестное действие модуля");
      if (action.confirm || action.style === "danger") {
        if (confirmation.value) throw Error("Подтвердите предыдущее действие");
        const allowed = await new Promise<boolean>((resolve) => {
          confirmation.value = {
            title: action.label,
            text: action.confirm || "Выполнить опасное действие?",
            resolve,
          };
        });
        if (!allowed) throw Error("Действие отменено");
      }
    }
    const value = await OverlayService.Call(props.module.id, data.method, {
      ...(data.args ?? {}),
      _surface: props.mode === "workspace" ? "hub" : "overlay",
    });
    post({ type: "rune:overlay:result", id: data.id, value });
  } catch (e) {
    post({ type: "rune:overlay:result", id: data.id, error: String(e) });
  } finally {
    requests--;
  }
}
window.addEventListener("message", message);
const off = Events.On("module:event", ({ data }) => {
  if (data.moduleID !== props.module.id || data.kind === "fx") return;
  const event = { type: "module", ...data };
  if (paused.value) {
    if (data.kind !== "log") {
      const key = `${data.kind}:${data.data?.key ?? ""}`;
      if (deferredEvents.size >= 64 && !deferredEvents.has(key))
        deferredEvents.delete(deferredEvents.keys().next().value!);
      deferredEvents.set(key, event);
    }
  } else post({ type: "rune:overlay:event", event });
});
const offNotification = Events.On("overlay:message", ({ data }) => {
  if (data.moduleId === props.module.id && !paused.value)
    post({ type: "rune:overlay:event", event: data });
});
watch(
  // Compare primitive source fields individually. Catalog scans replace the
  // manifest object on every overlay open without changing its HTML entry.
  [
    () => props.module.id,
    () => props.fx,
    () => props.fx ? props.module.overlay?.fx : props.module.overlay?.entry,
  ],
  async () => {
    const turn = ++generation;
    source.value = "";
    frameReady = false;
    fxReady = false;
    deferredEvents.clear();
    error.value = "";
    try {
      const result = await (props.fx
        ? OverlayService.GetFXView(props.module.id)
        : OverlayService.GetView(props.module.id));
      if (turn === generation) source.value = result.url;
    } catch (e) {
      if (turn === generation) {
        error.value = String(e);
        if (props.fx) emit("fxError", String(e));
      }
    }
  },
  { immediate: true },
);
watch(() => [props.visible, props.pinned, props.interactive], init);
onScopeDispose(() => {
  offUpdate();
  void UpdateService.RegisterFrame(updateFrameId, false).catch(() => {});
  generation++;
  window.removeEventListener("message", message);
  off();
  offNotification();
  finishConfirm(false);
  for (const pending of hideRequests.values()) {
    clearTimeout(pending.timer);
    pending.reject(new Error("Виджет выгружен"));
  }
  hideRequests.clear();
});
</script>
<template>
  <div class="widget-frame-wrap">
    <iframe
      v-if="source"
      ref="frame"
      :src="source"
      :title="module.name"
      class="module-frame overlay-frame"
      :class="{ 'fx-frame': fx }"
      :sandbox="
        fx
          ? 'allow-scripts allow-same-origin'
          : 'allow-scripts allow-same-origin allow-forms allow-downloads'
      "
      :tabindex="fx ? -1 : undefined"
      :aria-hidden="fx ? true : undefined"
      :inert="fx"
      @load="init"
    ></iframe>
    <p v-else-if="!fx" class="overlay-empty" role="status">
      {{ error || "Загрузка виджета…" }}
    </p>
    <ModalDialog
      v-if="confirmation"
      :title="confirmation.title"
      :description="confirmation.text"
      @close="finishConfirm(false)"
      ><div class="modal-actions">
        <button class="control" autofocus @click="finishConfirm(false)">
          Отмена</button
        ><button class="control control-danger" @click="finishConfirm(true)">
          Выполнить
        </button>
      </div></ModalDialog
    >
  </div>
</template>
