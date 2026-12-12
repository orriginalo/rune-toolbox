<script setup lang="ts">
import { computed, onScopeDispose, ref, watch } from "vue";
import { GripVertical, Pin, X } from "lucide-vue-next";
import type { Widget } from "../../bindings/changeme/internal/overlay";
import type { ModuleManifest, ModuleState } from "../modules/types";
import ModuleOverlay from "./ModuleOverlay.vue";
import { clampRect, transformRect, type Rect, type Handle } from "./geometry";

const props = defineProps<{
  module: ModuleManifest;
  state: ModuleState;
  layout: Widget;
  interactive: boolean;
  arranging: boolean;
  active: boolean;
  layer: number;
}>();
const emit = defineEmits<{
  geometry: [rect: Rect];
  pin: [pinned: boolean];
  opacity: [value: number];
  hide: [];
  select: [];
  transforming: [value: boolean];
}>();
const rect = ref<Rect>({ ...props.layout }),
  transforming = ref(false),
  opacity = ref(props.layout.opacity);
watch(
  () => props.layout.opacity,
  (value) => (opacity.value = value),
);
const handles: Handle[] = ["n", "ne", "e", "se", "s", "sw", "w", "nw"];
const moduleOverlay = ref<InstanceType<typeof ModuleOverlay>>();
defineExpose({ prepareHide: () => moduleOverlay.value?.prepareHide() ?? Promise.resolve() });
const placement = computed(() => ({
  left: rect.value.x + "px",
  top: rect.value.y + "px",
  width: rect.value.width + "px",
  height: rect.value.height + "px",
  zIndex: props.layer,
}));
const viewport = () => ({
  width: window.innerWidth,
  height: window.innerHeight,
});
let gesture: {
  start: Rect;
  x: number;
  y: number;
  handle: Handle;
  pointer: number;
  target: HTMLElement;
} | null = null;
watch(
  () => props.layout,
  (value) => {
    if (!gesture) rect.value = { ...value };
  },
  { deep: true },
);
watch(
  () => props.interactive && props.arranging,
  (value) => {
    if (!value) finish(false);
  },
);
function begin(event: PointerEvent, handle: Handle) {
  if (!props.interactive || !props.arranging || event.button !== 0 || gesture)
    return;
  event.preventDefault();
  emit("select");
  const target = event.currentTarget as HTMLElement;
  gesture = {
    start: { ...rect.value },
    x: event.clientX,
    y: event.clientY,
    handle,
    pointer: event.pointerId,
    target,
  };
  target.setPointerCapture(event.pointerId);
  transforming.value = true;
  emit("transforming", true);
}
function move(event: PointerEvent) {
  if (!gesture || event.pointerId !== gesture.pointer) return;
  rect.value = transformRect(
    gesture.start,
    event.clientX - gesture.x,
    event.clientY - gesture.y,
    gesture.handle,
    viewport(),
  );
}
function finish(commit: boolean) {
  if (!gesture) return;
  const old = gesture;
  gesture = null;
  if (old.target.hasPointerCapture(old.pointer))
    old.target.releasePointerCapture(old.pointer);
  transforming.value = false;
  emit("transforming", false);
  if (commit) emit("geometry", { ...rect.value });
  else rect.value = old.start;
}
function end(event: PointerEvent) {
  if (gesture?.pointer === event.pointerId) finish(true);
}
function cancel(event: PointerEvent) {
  if (gesture?.pointer === event.pointerId) finish(false);
}
function keyboard(event: KeyboardEvent, handle: Handle) {
  if (
    !props.interactive ||
    !props.arranging ||
    !["ArrowLeft", "ArrowRight", "ArrowUp", "ArrowDown"].includes(event.key)
  )
    return;
  event.preventDefault();
  emit("select");
  const step = event.shiftKey ? 10 : 1;
  rect.value = transformRect(
    rect.value,
    event.key === "ArrowLeft" ? -step : event.key === "ArrowRight" ? step : 0,
    event.key === "ArrowUp" ? -step : event.key === "ArrowDown" ? step : 0,
    handle,
    viewport(),
  );
  emit("geometry", { ...rect.value });
}
function resizeViewport() {
  if (gesture) finish(false);
  rect.value = clampRect(rect.value, viewport());
}
window.addEventListener("pointermove", move);
window.addEventListener("pointerup", end);
window.addEventListener("pointercancel", cancel);
window.addEventListener("resize", resizeViewport);
onScopeDispose(() => {
  finish(false);
  window.removeEventListener("pointermove", move);
  window.removeEventListener("pointerup", end);
  window.removeEventListener("pointercancel", cancel);
  window.removeEventListener("resize", resizeViewport);
});
</script>
<template>
  <section
    class="hud-widget"
    :class="{
      'is-editing': interactive && arranging,
      'is-active': active,
      'is-transforming': transforming,
    }"
    :style="placement"
    :aria-label="module.name"
    @pointerdown.capture="interactive && emit('select')"
  >
    <header v-if="interactive" class="hud-widget-controls" :class="{ 'is-inside': rect.y < 40 }">
      <button
        v-if="arranging"
        class="hud-widget-drag"
        :aria-label="'Переместить ' + module.name"
        :title="module.name + ' · стрелки — перемещение, Shift — шаг 10 px'"
        @pointerdown="begin($event, 'move')"
        @lostpointercapture="finish(false)"
        @keydown="keyboard($event, 'move')"
      >
        <GripVertical :size="14" aria-hidden="true" /><span>{{
          module.name
        }}</span>
      </button>
      <span v-else class="hud-widget-label">{{ module.name }}</span>
      <button
        v-if="module.overlay?.pinnable"
        class="widget-button"
        :aria-label="'Закрепить в HUD: ' + module.name"
        :aria-pressed="layout.pinned"
        :title="layout.pinned ? 'Открепить от HUD' : 'Закрепить в HUD'"
        @click="emit('pin', !layout.pinned)"
      >
        <Pin :size="14" aria-hidden="true" />
      </button>
      <label
        v-if="arranging"
        class="hud-opacity"
        :title="'Прозрачность: ' + Math.round(layout.opacity * 100) + '%'"
        ><span class="a11y-only">Прозрачность {{ module.name }}</span
        ><input
          type="range"
          min="0.3"
          max="1"
          step="0.05"
          :value="layout.opacity"
          :aria-valuetext="Math.round(layout.opacity * 100) + '%'"
          @input="opacity = Number(($event.target as HTMLInputElement).value)"
          @change="
            emit('opacity', Number(($event.target as HTMLInputElement).value))
          "
      /></label>
      <button
        class="widget-button"
        :aria-label="'Скрыть ' + module.name"
        title="Скрыть виджет"
        @click="emit('hide')"
      >
        <X :size="14" aria-hidden="true" />
      </button>
    </header>
    <div
      class="hud-widget-content"
      :style="{
        opacity,
        background: module.overlay?.transparent
          ? 'transparent'
          : 'var(--color-bg-base)',
      }"
      :inert="!interactive"
    >
      <ModuleOverlay
        ref="moduleOverlay"
        :module="module"
        :state="state"
        mode="overlay"
        :visible="layout.visible && (interactive || layout.pinned)"
        :pinned="layout.pinned"
        :interactive="interactive"
      />
    </div>
    <template v-if="interactive && arranging"
      ><button
        v-for="handle in handles"
        :key="handle"
        type="button"
        class="hud-resize"
        :class="'hud-resize-' + handle"
        :tabindex="handle === 'se' ? 0 : -1"
        :aria-label="'Изменить размер ' + module.name + ' (' + handle + ')'"
        @pointerdown="begin($event, handle)"
        @lostpointercapture="finish(false)"
        @keydown="keyboard($event, handle)"
    /></template>
  </section>
</template>
