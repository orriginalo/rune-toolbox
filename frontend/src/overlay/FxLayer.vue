<script setup lang="ts">
import { computed, watch } from "vue";
import { OverlayService } from "../../bindings/changeme";
import type { ModuleManifest } from "../modules/types";
import type {
  Widget,
  FXSession,
} from "../../bindings/changeme/internal/overlay";
import WidgetFrame from "./WidgetFrame.vue";
const props = defineProps<{
  modules: ModuleManifest[];
  widgets: Record<string, Widget | undefined>;
  sessions: FXSession[];
  interactive: boolean;
}>();
const emit = defineEmits<{ error: [message: string] }>();
const sessions = computed(
  () => new Map(props.sessions.map((s) => [s.moduleId, s])),
);
const active = computed(() =>
  props.modules.filter(
    (m) =>
      m.overlay?.fx &&
      (sessions.value.has(m.id) ||
        (props.widgets[m.id]?.visible &&
          (props.interactive || props.widgets[m.id]?.pinned))),
  ),
);
const frames = new Map<string, InstanceType<typeof WidgetFrame>>();
const sent = new Map<string, { token: number; last: number }>();
const refs = new Map<string, (value: unknown) => void>();
function frameRef(id: string) {
  if (!refs.has(id))
    refs.set(id, (value) => {
      if (value) frames.set(id, value as InstanceType<typeof WidgetFrame>);
      else {
        frames.delete(id);
        sent.delete(id);
      }
    });
  return refs.get(id)!;
}
function flush(id: string) {
  const session = sessions.value.get(id),
    frame = frames.get(id);
  if (!session || !frame) return;
  const before = sent.get(id);
  let last = before?.token === session.token ? before.last : 0;
  const previous = last;
  for (const event of session.events ?? []) {
    if (event.id <= last) continue;
    if (!frame.deliverFx(event)) break;
    last = event.id;
  }
  if (last > previous) {
    sent.set(id, { token: session.token, last });
    void OverlayService.AckFx(id, session.token, last).catch((e) =>
      emit("error", String(e)),
    );
  }
}
function done(id: string, eventId: number) {
  const session = sessions.value.get(id);
  if (session)
    void OverlayService.FinishFx(id, session.token, eventId).catch((e) =>
      emit("error", String(e)),
    );
}
function failed(id: string, message: string) {
  emit("error", message);
  const s = sessions.value.get(id);
  if (s) done(id, s.lastEvent);
}
watch(
  () => props.sessions,
  () => {
    for (const id of frames.keys()) flush(id);
  },
  { deep: true, flush: "post" },
);
</script>
<template>
  <div class="hud-fx-layer" aria-hidden="true" inert>
    <WidgetFrame
      v-for="module in active"
      :key="module.id"
      :ref="frameRef(module.id)"
      :module="module"
      mode="overlay"
      fx
      :visible="true"
      :interactive="false"
      :pinned="widgets[module.id]?.pinned ?? false"
      @fx-ready="flush(module.id)"
      @fx-done="done(module.id, $event)"
      @fx-error="failed(module.id, $event)"
    />
  </div>
</template>
<style>
.hud-fx-layer {
  position: fixed;
  inset: 0;
  z-index: 500000;
  pointer-events: none !important;
  background: transparent !important;
  isolation: isolate;
}
.hud-fx-layer > .widget-frame-wrap,
.hud-fx-layer .fx-frame {
  position: absolute !important;
  inset: 0 !important;
  width: 100% !important;
  height: 100% !important;
  max-width: none !important;
  max-height: none !important;
  margin: 0 !important;
  padding: 0 !important;
  border: 0 !important;
  background: transparent !important;
  pointer-events: none !important;
}
</style>
