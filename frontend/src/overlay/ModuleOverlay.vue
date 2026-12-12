<script setup lang="ts">
import { computed, ref } from "vue";
import { ModuleManager, OverlayService } from "../../bindings/changeme";
import type {
  ModuleManifest,
  ModuleState,
  ModuleAction,
} from "../modules/types";
import ToggleSwitch from "../components/ToggleSwitch.vue";
import ModuleActions from "../components/ModuleActions.vue";
import WidgetFrame from "./WidgetFrame.vue";
const props = defineProps<{
  module: ModuleManifest;
  state: ModuleState;
  mode: "overlay" | "pinned" | "workspace";
  visible?: boolean;
  pinned?: boolean;
  interactive?: boolean;
}>();
const busy = ref(false),
  error = ref("");
const widgetFrame = ref<InstanceType<typeof WidgetFrame>>();
defineExpose({ prepareHide: () => widgetFrame.value?.prepareHide() ?? Promise.resolve() });
const quickModule = computed(() => ({
  ...props.module,
  actions: props.module.actions
    .filter((a) => props.module.overlay?.quick_actions.includes(a.id))
    .map((a) =>
      a.style === "danger" && !a.confirm
        ? { ...a, confirm: "Выполнить опасное действие?" }
        : a,
    ),
}));
async function perform(fn: () => Promise<unknown>) {
  if (busy.value) return;
  busy.value = true;
  error.value = "";
  try {
    await fn();
  } catch (e) {
    error.value = String(e);
  } finally {
    busy.value = false;
  }
}
function run(action: ModuleAction) {
  return perform(() =>
    OverlayService.Call(props.module.id, "runAction", { actionId: action.id }),
  );
}
</script>
<template>
  <WidgetFrame
    ref="widgetFrame"
    v-if="module.overlay?.entry"
    :module="module"
    :mode="mode"
    :visible="visible"
    :pinned="pinned"
    :interactive="interactive"
  />
  <section v-else class="auto-widget">
    <div class="auto-widget-header">
      <div>
        <h2>{{ module.name }}</h2>
        <p>{{ state.status.text }}</p>
      </div>
      <ToggleSwitch
        v-if="module.overlay?.quick_toggle"
        :model-value="state.running"
        :disabled="busy"
        :label="'Запуск ' + module.name"
        @update:model-value="
          perform(() =>
            $event
              ? ModuleManager.StartService(module.id)
              : ModuleManager.StopService(module.id),
          )
        "
      />
    </div>
    <p v-if="error" role="alert" class="field-error">{{ error }}</p>
    <ModuleActions
      v-if="quickModule.actions.length"
      :module="quickModule"
      :progress="state.progress"
      :busy="busy || state.actionRunning"
      @run="run"
    />
  </section>
</template>
