<script setup lang="ts">
import { onScopeDispose, ref, useTemplateRef, watch } from "vue";
import { Events } from "@wailsio/runtime";
import { OverlayService } from "../../bindings/changeme";
import type { ModuleManifest } from "../modules/types";
import ModalDialog from "../components/ModalDialog.vue";
const props = defineProps<{
  module: ModuleManifest;
  mode: "overlay" | "pinned" | "workspace";
  visible?: boolean;
  pinned?: boolean;
  interactive?: boolean;
}>();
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
    visible: props.visible ?? true,
    pinned: props.pinned ?? props.mode === "pinned",
    interactive: props.interactive ?? true,
    variables: variables(),
  });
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
  if (data?.type === "rune:overlay:ready") {
    init();
    return;
  }
  if (data?.type === "rune:overlay:escape") {
    if (props.mode === "overlay") OverlayService.Hide();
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
  if (data.moduleID === props.module.id)
    post({ type: "rune:overlay:event", event: { type: "module", ...data } });
});
const offNotification = Events.On("overlay:message", ({ data }) => {
  if (data.moduleId === props.module.id)
    post({ type: "rune:overlay:event", event: data });
});
watch(
  () => props.module.id,
  async () => {
    const turn = ++generation;
    source.value = "";
    error.value = "";
    try {
      const result = await OverlayService.GetView(props.module.id);
      if (turn === generation) source.value = result.url;
    } catch (e) {
      if (turn === generation) error.value = String(e);
    }
  },
  { immediate: true },
);
watch(() => [props.visible, props.pinned, props.interactive], init);
onScopeDispose(() => {
  generation++;
  window.removeEventListener("message", message);
  off();
  offNotification();
  finishConfirm(false);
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
      sandbox="allow-scripts allow-same-origin allow-forms allow-downloads"
      @load="init"
    ></iframe>
    <p v-else class="overlay-empty" role="status">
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
