<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { Archive, RefreshCw, Settings } from 'lucide-vue-next'
import { moduleIcon } from '../modules/icons'
import type { ModuleManifest, ModuleState } from '../modules/types'

defineProps<{
  modules: ModuleManifest[]
  states: Record<string, ModuleState>
  selectedId: string
  hubOpen: boolean
  reloading: boolean
}>()
defineEmits<{ select: [id: string]; reload: []; settings: [] }>()
const draggingFiles = ref(false)
let dragTimer: ReturnType<typeof setTimeout> | undefined
function clearDrag() { draggingFiles.value = false; clearTimeout(dragTimer) }
function trackDrag(event: DragEvent) {
  if (!event.dataTransfer?.types.includes('Files')) return
  draggingFiles.value = true
  clearTimeout(dragTimer)
  dragTimer = setTimeout(clearDrag, 350)
}
function leaveDrag(event: DragEvent) { if (!event.relatedTarget) clearDrag() }
onMounted(() => {
  document.addEventListener('dragover', trackDrag, true)
  document.addEventListener('dragleave', leaveDrag, true)
  document.addEventListener('drop', clearDrag, true)
  window.addEventListener('blur', clearDrag)
})
onUnmounted(() => {
  clearDrag()
  document.removeEventListener('dragover', trackDrag, true)
  document.removeEventListener('dragleave', leaveDrag, true)
  document.removeEventListener('drop', clearDrag, true)
  window.removeEventListener('blur', clearDrag)
})
</script>

<template>
  <aside id="module-sidebar-drop" class="sidebar" data-file-drop-target>
    <div class="sidebar-drop-hint" :class="{ 'is-visible': draggingFiles }" :aria-hidden="!draggingFiles">
      <Archive :size="28" :stroke-width="1.5" aria-hidden="true" />
      <strong>Перетащите модуль сюда</strong>
      <span>ZIP-архив с модулем</span>
    </div>
    <nav class="sidebar-nav" aria-label="Модули">
      <p class="section-label sidebar-label">Модули</p>
      <button
        v-for="module in modules"
        :key="module.id"
        type="button"
        class="sidebar-item module-item"
        :aria-current="!hubOpen && selectedId === module.id ? 'page' : undefined"
        :title="!['service', 'hybrid'].includes(module.type) && !states[module.id].progress?.running ? module.name : states[module.id].status.text"
        @click="$emit('select', module.id)"
      >
        <component :is="moduleIcon(module.icon)" :size="16" :stroke-width="1.75" aria-hidden="true" />
        <span>{{ module.name }}</span>
        <span v-if="['service', 'hybrid'].includes(module.type) || states[module.id].progress?.running" class="status-dot" :data-state="module.type === 'utility' ? 'warn' : states[module.id].status.state" aria-hidden="true"></span>
        <span v-if="['service', 'hybrid'].includes(module.type) || states[module.id].progress?.running" class="a11y-only">{{ states[module.id].status.text }}</span>
      </button>
    </nav>

    <div class="sidebar-footer">
      <button type="button" class="sidebar-item" :disabled="reloading" @click="$emit('reload')">
        <RefreshCw :size="16" :stroke-width="1.75" aria-hidden="true" />
        {{ reloading ? 'Обновление…' : 'Обновить модули' }}
      </button>
      <button type="button" class="sidebar-item" :aria-current="hubOpen ? 'page' : undefined" @click="$emit('settings')">
        <Settings :size="16" :stroke-width="1.75" aria-hidden="true" />
        Настройки
      </button>
    </div>
  </aside>
</template>

<style scoped>
.sidebar { position: relative; }
.sidebar-drop-hint { position: absolute; inset: 8px; z-index: 20; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 12px; min-inline-size: 0 !important; padding: 20px; text-align: center; background: var(--color-bg-sidebar); border: 1px dashed var(--color-accent); border-radius: 6px; opacity: 0; visibility: hidden; pointer-events: none; transition: opacity 150ms ease, visibility 150ms; }
.sidebar-drop-hint.is-visible { opacity: 1; visibility: visible; }
.sidebar-drop-hint svg { color: var(--color-accent-hover); }
.sidebar-drop-hint strong { font-size: 14px; font-weight: 500; line-height: 1.4; }
.sidebar-drop-hint span { color: var(--color-text-secondary); font-size: 12px; }
.sidebar.file-drop-target-active .sidebar-drop-hint { background: var(--color-bg-surface); }
@media (prefers-reduced-motion: reduce) { .sidebar-drop-hint { transition: none; } }
</style>
