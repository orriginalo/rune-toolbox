<script setup lang="ts">
import { computed, onMounted, onScopeDispose, ref } from "vue";
import { Events } from "@wailsio/runtime";
import {
  ChevronDown,
  LayoutGrid,
  RotateCcw,
  EyeOff,
  Move,
  X,
  VolumeX,
  BellOff,
} from "lucide-vue-next";
import { OverlayService } from "../../bindings/changeme";
import { useModuleHub } from "../modules/useModuleHub";
import { moduleIcon } from "../modules/icons";
import ToggleSwitch from "../components/ToggleSwitch.vue";
import HudWidget from "./HudWidget.vue";
import type { Rect } from "./geometry";
import FxLayer from './FxLayer.vue';
import { hasOverlayWidget } from '../modules/navigation';
import ToastStack from '../notifications/ToastStack.vue';
import { useNotifications } from '../notifications/useNotifications';
const {state:noticeState,ready:noticeReady,saving:noticeSaving,error:noticeError,save:saveNotices,dismiss:dismissNotice}=useNotifications();

const { modules, states, error, reloadModules } = useModuleHub();
const snapshot = ref<Awaited<ReturnType<typeof OverlayService.Snapshot>>>({
  hotkey: "Ctrl+Shift+R",
  hotkeyError: "",
  interactive: false,
  visible: false,
  widgets: {},
  toastBottomInset:64,
  fx:[],
});
const widgets = computed(() => snapshot.value.widgets ?? {});
const catalog = computed(() => modules.value.filter(hasOverlayWidget));
const arranging = ref(false);
const frames = new Map<string, InstanceType<typeof HudWidget>>();
async function setWidgetVisible(id: string, value: boolean) {
  if (!value) await frames.get(id)?.prepareHide();
  await OverlayService.SetWidgetVisible(id, value);
}
async function hideAll() {
  await Promise.all([...frames.values()].map(frame => frame.prepareHide()));
  await OverlayService.HideAll();
}
const active = ref(""),
  layers = ref<Record<string, number>>({}),
  transforming = ref(false),
  picker = ref<HTMLDetailsElement>();
let layer = 1,
  disposed = false;
function select(id: string) {
  if (active.value !== id) {
    active.value = id;
    layers.value[id] = ++layer;
  }
}
async function perform(fn: () => Promise<unknown>) {
  try {
    await fn();
  } catch (e) {
    error.value = String(e);
  }
}
function saveLayout(id: string, rect: Rect) {
  return perform(() =>
    OverlayService.SaveWidgetLayout(
      id,
      Math.round(rect.x),
      Math.round(rect.y),
      Math.round(rect.width),
      Math.round(rect.height),
    ),
  );
}
async function refresh() {
  await reloadModules();
  if (!disposed) await perform(() => OverlayService.RefreshWidgets());
}
function escape(event: KeyboardEvent) {
  if (event.key === "Escape") {
    event.preventDefault();
    if (picker.value) picker.value.open = false;
    void OverlayService.Hide();
  }
}
function outside(event: PointerEvent) {
  if (picker.value && !picker.value.contains(event.target as Node))
    picker.value.open = false;
}
const off = Events.On("overlay:state", ({ data }) => {
  const opened = data.interactive && !snapshot.value.interactive;
  snapshot.value = data;
  if (!data.interactive || opened) arranging.value = false;
  if (!data.interactive && picker.value) picker.value.open = false;
  if (opened) void refresh();
  else if(data.fx?.some((s:{moduleId:string})=>!modules.value.some(m=>m.id===s.moduleId)))void refresh();
});
onMounted(async () => {
  await perform(async () => {
    snapshot.value = await OverlayService.Snapshot();
    await refresh();
  });
});
window.addEventListener("keydown", escape);
window.addEventListener("pointerdown", outside);
onScopeDispose(() => {
  disposed = true;
  off();
  window.removeEventListener("keydown", escape);
  window.removeEventListener("pointerdown", outside);
});
</script>
<template>
  <main
    class="hud-canvas"
    :class="{
      'is-interactive': snapshot.interactive,
      'is-transforming': transforming,
    }"
    aria-label="Rune Overlay"
  >
    <div class="hud-scrim" aria-hidden="true" />
    <header v-if="snapshot.interactive" class="hud-toolbar">
      <details ref="picker" class="hud-picker">
        <summary class="hud-toolbar-button">
          <LayoutGrid :size="15" aria-hidden="true" />Виджеты<ChevronDown
            :size="13"
            aria-hidden="true"
          />
        </summary>
        <div class="hud-picker-list" aria-label="Доступные виджеты">
          <div
            v-for="module in catalog"
            :key="module.id"
            class="hud-picker-row"
          >
            <component
              :is="moduleIcon(module.icon)"
              :size="16"
              :stroke-width="1.75"
              aria-hidden="true"
            /><span>{{ module.name }}</span
            ><ToggleSwitch
              :model-value="widgets[module.id]?.visible || false"
              :label="'Показать ' + module.name"
              @update:model-value="
                perform(() =>
                  setWidgetVisible(module.id, $event),
                )
              "
            />
          </div>
          <p v-if="!catalog.length" class="overlay-empty">
            Модули с виджетами пока не установлены
          </p>
        </div>
      </details>
      <span class="hud-toolbar-divider" />
      <button class="hud-toolbar-button" :aria-pressed="noticeState.settings.muted" :disabled="!noticeReady || noticeSaving" title="Без звука" aria-label="Без звука" @click="perform(()=>saveNotices({muted:!noticeState.settings.muted}))"><VolumeX :size="15" aria-hidden="true"/></button>
      <button class="hud-toolbar-button" :aria-pressed="noticeState.settings.dnd" :disabled="!noticeReady || noticeSaving" title="Не беспокоить" aria-label="Не беспокоить" @click="perform(()=>saveNotices({dnd:!noticeState.settings.dnd}))"><BellOff :size="15" aria-hidden="true"/></button>
      <button
        class="hud-toolbar-button"
        :aria-pressed="arranging"
        @click="arranging = !arranging"
      >
        <Move :size="15" aria-hidden="true" />Расстановка
      </button>
      <button
        class="hud-toolbar-button"
        @click="perform(hideAll)"
      >
        <EyeOff :size="15" aria-hidden="true" />Скрыть всё
      </button>
      <button
        class="hud-toolbar-button"
        @click="perform(() => OverlayService.ResetLayout())"
      >
        <RotateCcw :size="15" aria-hidden="true" />Сбросить макет
      </button>
      <kbd>{{ snapshot.hotkey.replace("Super+", "Win+") }}</kbd>
      <button
        class="widget-button"
        aria-label="Закрыть редактирование HUD"
        title="Вернуться в HUD · Esc"
        @click="OverlayService.Hide()"
      >
        <X :size="16" aria-hidden="true" />
      </button>
    </header>
    <p
      v-if="snapshot.interactive && (error || noticeError || snapshot.hotkeyError)"
      class="hud-error"
      role="alert"
    >
      {{ error || noticeError || snapshot.hotkeyError }}
    </p>
    <p
      v-if="
        snapshot.interactive && !catalog.some((m) => widgets[m.id]?.visible)
      "
      class="hud-empty"
    >
      Добавьте виджеты через меню «Виджеты»
    </p>
    <div class="hud-widget-layer" :class="{'is-arranging':arranging}">
    <template v-for="module in catalog" :key="module.id">
      <HudWidget
        v-if="widgets[module.id]?.visible && states[module.id]"
        :ref="(value) => { if (value) frames.set(module.id, value as InstanceType<typeof HudWidget>); else frames.delete(module.id) }"
        v-show="
          widgets[module.id]!.visible &&
          (snapshot.interactive || widgets[module.id]!.pinned)
        "
        :module="module"
        :state="states[module.id]!"
        :layout="widgets[module.id]!"
        :interactive="snapshot.interactive"
        :arranging="arranging"
        :active="active === module.id"
        :layer="layers[module.id] || 1"
        @select="select(module.id)"
        @transforming="transforming = $event"
        @geometry="saveLayout(module.id, $event)"
        @pin="perform(() => OverlayService.SetWidgetPinned(module.id, $event))"
        @opacity="
          perform(() => OverlayService.SetWidgetOpacity(module.id, $event))
        "
        @hide="perform(() => setWidgetVisible(module.id, false))"
      />
    </template>
    </div>
    <FxLayer :modules="modules" :widgets="widgets" :sessions="snapshot.fx ?? []" :interactive="snapshot.interactive" @error="error=$event"/>
    <ToastStack :items="noticeState.items" :interactive="snapshot.interactive" :bottom-inset="snapshot.toastBottomInset" @dismiss="dismissNotice"/>
  </main>
</template>
