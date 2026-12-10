<script setup lang="ts">
import { computed, onMounted, onScopeDispose, ref, watch } from "vue";
import { Events } from "@wailsio/runtime";
import { Pin, PinOff, X, Lock, Unlock, GripVertical } from "lucide-vue-next";
import { OverlayService } from "../../bindings/changeme";
import { useModuleHub } from "../modules/useModuleHub";
import { moduleIcon } from "../modules/icons";
import ModuleOverlay from "./ModuleOverlay.vue";
const { modules, states, error, reloadModules } = useModuleHub();
const isPinned =
  new URLSearchParams(location.search).get("surface") === "pinned";
const pinnedID = new URLSearchParams(location.search).get("module") || "";
const snapshot = ref<Awaited<ReturnType<typeof OverlayService.Snapshot>>>({
  hotkey: "Ctrl+Shift+R",
  hotkeyError: "",
  visible: false,
  pins: {},
});
const available = computed(() => modules.value.filter((m) => m.overlay));
const selectedID = ref(isPinned ? pinnedID : "");
const selected = computed(() =>
  available.value.find((m) => m.id === selectedID.value),
);
const pin = computed(() => snapshot.value.pins?.[pinnedID]);
watch(available, (list) => {
  if (!selectedID.value || !list.some((m) => m.id === selectedID.value))
    selectedID.value =
      list.find((m) => m.id === "rune-timer")?.id || list[0]?.id || "";
});
async function perform(fn: () => Promise<unknown>) {
  try {
    await fn();
  } catch (e) {
    error.value = String(e);
  }
}
async function togglePin(id: string) {
  await perform(() =>
    snapshot.value.pins?.[id]?.pinned
      ? OverlayService.Unpin(id)
      : OverlayService.Pin(id),
  );
}
async function options(opacity: number, clickThrough: boolean) {
  await perform(() =>
    OverlayService.SetPinnedOptions(pinnedID, opacity, clickThrough),
  );
}
function escape(e: KeyboardEvent) {
  if (e.key === "Escape" && !isPinned) {
    e.preventDefault();
    OverlayService.Hide();
  }
}
window.addEventListener("keydown", escape);
const off = Events.On("overlay:state", ({ data }) => {
  snapshot.value = data;
  if (data.visible) void reloadModules();
});
onMounted(async () => {
  snapshot.value = await OverlayService.Snapshot();
});
onScopeDispose(() => {
  off();
  window.removeEventListener("keydown", escape);
});
</script>
<template>
  <div
    class="overlay-shell"
    :class="{ 'pinned-shell': isPinned, 'overlay-open': snapshot.visible }"
  >
    <header v-if="isPinned" class="pinned-toolbar">
      <span class="widget-drag" :title="selected?.name"
        ><GripVertical :size="14" aria-hidden="true" /><span>{{
          selected?.name
        }}</span></span
      ><label class="opacity-control"
        ><span class="a11y-only">Прозрачность виджета</span
        ><input
          type="range"
          min="0.3"
          max="1"
          step="0.05"
          :value="pin?.opacity || 1"
          :aria-valuetext="Math.round((pin?.opacity || 1) * 100) + '%'"
          @change="
            options(
              Number(($event.target as HTMLInputElement).value),
              pin?.clickThrough || false,
            )
          " /></label
      ><button
        class="widget-button"
        :aria-label="
          pin?.clickThrough ? 'Разблокировать клики' : 'Пропускать клики'
        "
        :aria-pressed="pin?.clickThrough"
        @click="options(pin?.opacity || 1, !pin?.clickThrough)"
      >
        <Lock v-if="pin?.clickThrough" :size="14" /><Unlock
          v-else
          :size="14"
        /></button
      ><button
        class="widget-button"
        aria-label="Открепить виджет"
        @click="perform(() => OverlayService.Unpin(pinnedID))"
      >
        <X :size="15" />
      </button>
    </header>
    <template v-else>
      <header class="overlay-header">
        <span class="widget-drag">Rune Overlay</span
        ><kbd>{{ snapshot.hotkey.replace("Super+", "Win+") }}</kbd
        ><button
          class="widget-button"
          aria-label="Скрыть оверлей"
          @click="OverlayService.Hide()"
        >
          <X :size="16" />
        </button>
      </header>
    </template>
    <p v-if="error || snapshot.hotkeyError" class="overlay-error" role="alert">
      {{ error || snapshot.hotkeyError }}
    </p>
    <div class="overlay-body">
      <nav v-if="!isPinned" class="overlay-nav" aria-label="Виджеты">
        <div
          v-for="module in available"
          :key="module.id"
          class="overlay-nav-row"
        >
          <button
            class="overlay-nav-item"
            :aria-current="selectedID === module.id ? 'page' : undefined"
            @click="selectedID = module.id"
          >
            <component
              :is="moduleIcon(module.icon)"
              :size="16"
              :stroke-width="1.75"
            /><span>{{ module.name }}</span
            ><span
              v-if="['service', 'hybrid'].includes(module.type)"
              class="status-dot"
              :data-state="states[module.id]?.running ? 'ok' : 'idle'"
            ></span></button
          ><button
            v-if="module.overlay?.pinnable"
            class="widget-button pin-button"
            :aria-label="
              (snapshot.pins?.[module.id]?.pinned
                ? 'Открепить '
                : 'Закрепить ') + module.name
            "
            :aria-pressed="snapshot.pins?.[module.id]?.pinned || false"
            @click="togglePin(module.id)"
          >
            <PinOff v-if="snapshot.pins?.[module.id]?.pinned" :size="14" /><Pin
              v-else
              :size="14"
            />
          </button>
        </div>
        <p v-if="!available.length" class="overlay-empty">Нет виджетов</p>
      </nav>
      <main class="overlay-preview">
        <div
          v-for="module in available.filter(
            (m) => !isPinned || m.id === pinnedID,
          )"
          v-show="module.id === selectedID"
          :key="module.id"
          class="overlay-widget-host"
        >
          <ModuleOverlay
            v-if="states[module.id]"
            :module="module"
            :state="states[module.id]!"
            :mode="isPinned ? 'pinned' : 'overlay'"
            :visible="
              (isPinned || snapshot.visible) && module.id === selectedID
            "
          />
        </div>
      </main>
    </div>
  </div>
</template>
