<script setup lang="ts">
import { computed, nextTick, onScopeDispose, ref, watch } from 'vue'
import { Events } from '@wailsio/runtime'
import { FolderOpen, Maximize, Settings, X } from 'lucide-vue-next'
import { hideWindow, minimizeWindow, toggleMaximizeWindow } from './desktop'
import { useModuleHub } from './modules/useModuleHub'
import { moduleTabs, type ModuleTab } from './modules/navigation'
import ModuleView from './components/ModuleView.vue'
import ModuleInstaller from './components/ModuleInstaller.vue'
import OverlaySettings from './overlay/OverlaySettings.vue'
import ModuleOverlay from './overlay/ModuleOverlay.vue'
import ConsolePanel from './components/ConsolePanel.vue'
import ModuleActions from './components/ModuleActions.vue'
import ModuleHeader from './components/ModuleHeader.vue'
import ModuleSettings from './components/ModuleSettings.vue'
import ModuleSidebar from './components/ModuleSidebar.vue'
import Titlebar from './components/Titlebar.vue'
import ToggleSwitch from './components/ToggleSwitch.vue'
import WorkspaceTabs from './components/WorkspaceTabs.vue'

const {
  modules, states, drafts, pending, directory, reloading, initialized, error, issues, notifications,
  reloadModules, runAction, toggleService, saveSettings, setAutostart, clearLogs,
} = useModuleHub()
const selectedId = ref('')
const selected = computed(() => modules.value.find(({ id }) => id === selectedId.value))
const state = computed(() => selected.value ? states[selected.value.id] : undefined)
const tabs = computed(() => moduleTabs(selected.value))
const tab = ref<ModuleTab>('Console')
const hubOpen = ref(false)
onScopeDispose(Events.On('module:archive-drop', () => { hubOpen.value = true }))
const autoScroll = ref(true)
const focused = ref(false)
const canFocus = computed(() => !hubOpen.value && !!selected.value && (tab.value === 'View' || tab.value === 'Overlay'))
watch([selectedId, tab, hubOpen], () => { focused.value = false })
watch(canFocus, (allowed) => { if (!allowed) focused.value = false })
async function setFocus(value: boolean) {
  focused.value = value
  await nextTick()
  document.getElementById(value ? 'exit-module-focus' : 'enter-module-focus')?.focus({ preventScroll: true })
}

watch(modules, () => {
  if (!modules.value.some(({ id }) => id === selectedId.value)) {
    selectedId.value = modules.value[0]?.id ?? ''
    tab.value = tabs.value[0] ?? 'Console'
  }
  if (!tabs.value.includes(tab.value)) tab.value = tabs.value[0] ?? 'Console'
})

function selectModule(id: string) {
  if (selectedId.value !== id) {
    selectedId.value = id
    tab.value = tabs.value[0] ?? 'Console'
  }
  hubOpen.value = false
}
async function windowAction(action: () => Promise<void>) {
  try { await action() } catch (cause) { error.value = String(cause) }
}
</script>

<template>
  <div class="app-shell" :class="{ 'module-focused': focused }">
    <Titlebar :focused="focused" :module-name="selected?.name" :status="state?.status" @back="setFocus(false)" @maximize="windowAction(toggleMaximizeWindow)" @minimize="windowAction(minimizeWindow)" @tray="windowAction(hideWindow)" />
    <div class="app-body">
      <ModuleSidebar
        :inert="focused"
        :modules="modules" :states="states" :selected-id="selectedId"
        :hub-open="hubOpen" :reloading="reloading"
        @select="selectModule" @reload="reloadModules" @settings="hubOpen = true"
      />
      <main class="workspace">
        <div v-if="error" class="hub-message" role="alert">
          <span>{{ error }}</span>
          <button type="button" class="control icon-button" aria-label="Скрыть ошибку" @click="error = ''"><X :size="16" :stroke-width="1.75" aria-hidden="true" /></button>
        </div>
        <div v-if="issues.length" class="hub-message" role="status">
          <div><p v-for="issue in issues" :key="issue">{{ issue }}</p></div>
          <button type="button" class="control icon-button" aria-label="Скрыть предупреждения" @click="issues = []"><X :size="16" :stroke-width="1.75" aria-hidden="true" /></button>
        </div>

        <template v-if="hubOpen">
          <header class="module-header">
            <div class="module-header-inner content-width">
              <div class="module-emblem"><Settings :size="22" :stroke-width="1.75" aria-hidden="true" /></div>
              <div class="module-intro"><h1>Настройки</h1><p>Параметры Rune Toolbox</p></div>
            </div>
          </header>
          <div class="workspace-scroll">
            <section class="workspace-content content-width" aria-labelledby="hub-console">
              <ModuleInstaller @installed="reloadModules" />
              <OverlaySettings />
              <h2 id="hub-console" class="section-label">Консоль</h2>
              <div class="settings-list">
                <div class="setting-row">
                  <div class="setting-copy">
                    <label for="hub-autoscroll">Автопрокрутка</label>
                    <p id="hub-autoscroll-hint">Показывать последние строки журнала</p>
                  </div>
                  <ToggleSwitch id="hub-autoscroll" v-model="autoScroll" describedby="hub-autoscroll-hint" />
                </div>
              </div>
            </section>
          </div>
        </template>

        <template v-else-if="selected && state">
          <div class="masthead-collapse" :inert="focused">
            <div class="masthead-clip">
              <div class="module-masthead" :class="{ 'has-banner': selected.banner }">
                <img v-if="selected.banner" :src="selected.banner" class="module-banner" alt="" aria-hidden="true" />
                <ModuleHeader :module="selected" />
                <WorkspaceTabs v-model="tab" :tabs="tabs">
                  <div v-if="['service', 'hybrid'].includes(selected.type)" class="module-control">
                    <span id="service-status" class="service-status" role="status">
                      <span class="status-dot" :data-state="state.status.state" aria-hidden="true"></span>
                      {{ state.status.text }}
                    </span>
                    <ToggleSwitch :model-value="state.running" :label="'Запуск ' + selected.name" :disabled="pending[selected.id]" describedby="service-status" @update:model-value="toggleService(selected.id, $event)" />
                  </div>
                  <button v-if="canFocus" id="enter-module-focus" type="button" class="control icon-button focus-expand" title="Режим фокуса" aria-label="Режим фокуса" @click="setFocus(true)">
                    <Maximize :size="16" :stroke-width="1.75" aria-hidden="true" />
                  </button>
                </WorkspaceTabs>
              </div>
            </div>
          </div>
          <div class="workspace-scroll" :class="{ 'workspace-console': tab === 'Console', 'workspace-view': tab === 'View' || tab === 'Overlay' }">
            <div :id="'panel-' + tab" :key="selected.id + tab" role="tabpanel" :aria-labelledby="'tab-' + tab" class="workspace-content content-width">
              <ModuleOverlay v-if="tab === 'Overlay'" :module="selected" :state="state" mode="workspace" />
              <ModuleView v-else-if="tab === 'View'" :module="selected" :running="state.running" />
              <ModuleActions v-else-if="tab === 'Actions'" :module="selected" :progress="state.progress" :busy="pending[selected.id] || state.actionRunning" @run="runAction(selected, $event)" />
              <ModuleSettings v-else-if="tab === 'Settings'" v-model="drafts[selected.id]" :fields="selected.settings_schema" :can-autostart="['service', 'hybrid'].includes(selected.type)" :autostart="selected.autostart" :set-autostart="(enabled) => setAutostart(selected!.id, enabled)" :saved="state.settings" :busy="pending[selected.id] || state.actionRunning" :save="() => saveSettings(selected!.id, drafts[selected!.id])" />
              <ConsolePanel v-else v-model="autoScroll" :logs="state.logs" @clear="clearLogs(selected.id)" />
            </div>
          </div>
        </template>

        <section v-else class="empty-state" aria-labelledby="empty-title">
          <FolderOpen :size="28" :stroke-width="1.75" aria-hidden="true" />
          <h1 id="empty-title">{{ initialized ? 'Модули не найдены' : 'Загрузка модулей…' }}</h1>
          <p v-if="initialized">Добавьте папку модуля с manifest.json и обновите список</p>
          <p v-if="directory" class="font-mono modules-directory">{{ directory }}</p>
          <button v-if="initialized" type="button" class="control" :disabled="reloading" @click="reloadModules">Обновить модули</button>
        </section>
      </main>
    </div>

    <aside v-if="notifications.length" class="notifications" aria-label="Уведомления модулей">
      <div v-for="notification in notifications" :key="notification.id" class="notification" :data-level="notification.level" role="status">
        <div><strong>{{ notification.title }}</strong><p>{{ notification.body }}</p></div>
        <button type="button" class="control icon-button" aria-label="Закрыть уведомление" @click="notifications = notifications.filter(({ id }) => id !== notification.id)"><X :size="16" :stroke-width="1.75" aria-hidden="true" /></button>
      </div>
    </aside>
  </div>
</template>
