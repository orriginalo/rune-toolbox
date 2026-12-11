<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import Sortable from 'sortablejs'
import { Events } from '@wailsio/runtime'
import { GetModuleOrder, SaveModuleOrder } from '../../bindings/changeme/modulemanager'
import { Archive, GripVertical, RefreshCw, Settings } from 'lucide-vue-next'
import { moduleIcon } from '../modules/icons'
import type { ModuleManifest, ModuleState } from '../modules/types'

const props = defineProps<{
  modules: ModuleManifest[]
  states: Record<string, ModuleState>
  selectedId: string
  hubOpen: boolean
  reloading: boolean
}>()
defineEmits<{ select: [id: string]; reload: []; settings: [] }>()
const order = ref<string[]>([])
const orderError = ref('')
const list = ref<HTMLElement>()
const sorting = ref(false)
const orderedModules = computed(() => {
  const positions = new Map(order.value.map((id, i) => [id, i]))
  return [...props.modules].sort((a,b) => (positions.get(a.id) ?? Infinity) - (positions.get(b.id) ?? Infinity))
})
let sortable: Sortable | undefined
let unsubscribeDrag: (() => void) | undefined
let orderTouched = false
let saves = Promise.resolve()
function saveOrder(ids: string[]) {
  orderTouched = true
  order.value = ids
  saves = saves.then(async () => { try { await SaveModuleOrder(ids); orderError.value = '' } catch (error) { orderError.value = String(error) } })
}
function moveModule(id: string, direction: number) {
  const ids = orderedModules.value.map(module => module.id)
  const from = ids.indexOf(id), to = from + direction
  if (from < 0 || to < 0 || to >= ids.length) return
  ids.splice(to, 0, ids.splice(from, 1)[0]!)
  saveOrder(ids)
}
const nativeDragging = ref(false)
const draggingFiles = ref(false)
let dragTimer: ReturnType<typeof setTimeout> | undefined
function clearDrag() { draggingFiles.value = false; clearTimeout(dragTimer) }
function trackDrag(event: DragEvent) {
  if (sorting.value) return
  if (!event.dataTransfer?.types.includes('Files')) return
  draggingFiles.value = true
  clearTimeout(dragTimer)
  dragTimer = setTimeout(clearDrag, 350)
}
function leaveDrag(event: DragEvent) { if (!event.relatedTarget) clearDrag() }
onMounted(async () => {
  unsubscribeDrag = Events.On('module:file-drag', ({data}) => { nativeDragging.value = !!data; if (!data) clearDrag() })
  if (list.value) sortable = Sortable.create(list.value, {
    animation: matchMedia('(prefers-reduced-motion: reduce)').matches ? 0 : 180,
    draggable: '.module-item', handle: '.module-drag-handle', forceFallback: true, fallbackTolerance: 6,
    ghostClass: 'module-sort-ghost', chosenClass: 'module-sort-chosen',
    onStart: () => { sorting.value = true; clearDrag() },
    onEnd: (event) => {
      sorting.value = false
      const ids = orderedModules.value.map(module => module.id)
      const from = event.oldDraggableIndex, to = event.newDraggableIndex
      if (from === undefined || to === undefined || from === to) return
      // Restore Sortable's DOM mutation before letting Vue apply the new keyed order.
      event.item.remove()
      list.value?.insertBefore(event.item, list.value.children[from] ?? null)
      ids.splice(to, 0, ids.splice(from, 1)[0]!)
      saveOrder(ids)
    },
  })
  try { const stored = await GetModuleOrder(); if (!orderTouched) order.value = stored ?? [] } catch (error) { orderError.value = String(error) }

  document.addEventListener('dragover', trackDrag, true)
  document.addEventListener('dragleave', leaveDrag, true)
  document.addEventListener('drop', clearDrag, true)
  window.addEventListener('blur', clearDrag)
})
onUnmounted(() => {
  clearDrag()
  sortable?.destroy()
  unsubscribeDrag?.()
  document.removeEventListener('dragover', trackDrag, true)
  document.removeEventListener('dragleave', leaveDrag, true)
  document.removeEventListener('drop', clearDrag, true)
  window.removeEventListener('blur', clearDrag)
})
</script>

<template>
  <aside id="module-sidebar-drop" class="sidebar" data-file-drop-target>
    <div class="sidebar-drop-hint" :class="{ 'is-visible': draggingFiles || nativeDragging }" :aria-hidden="!draggingFiles && !nativeDragging">
      <Archive :size="28" :stroke-width="1.5" aria-hidden="true" />
      <strong>Перетащите модуль сюда</strong>
      <span>ZIP-архив с модулем</span>
    </div>
    <nav class="sidebar-nav" aria-label="Модули">
      <p class="section-label sidebar-label">Модули</p>
      <div ref="list" class="module-sort-list">
      <button
        v-for="module in orderedModules"
        :key="module.id"
        :data-id="module.id"
        @keydown.alt.up.prevent="moveModule(module.id, -1)"
        @keydown.alt.down.prevent="moveModule(module.id, 1)"
        type="button"
        class="sidebar-item module-item"
        :aria-current="!hubOpen && selectedId === module.id ? 'page' : undefined"
        :title="!['service', 'hybrid'].includes(module.type) && !states[module.id].progress?.running ? module.name : states[module.id].status.text"
        @click="$emit('select', module.id)"
      >
        <span class="module-drag-handle" title="Перетащить модуль" @click.stop><GripVertical :size="14" :stroke-width="1.75" aria-hidden="true" /></span>
        <component :is="moduleIcon(module.icon)" :size="16" :stroke-width="1.75" aria-hidden="true" />
        <span>{{ module.name }}</span>
        <span v-if="['service', 'hybrid'].includes(module.type) || states[module.id].progress?.running" class="status-dot" :data-state="module.type === 'utility' ? 'warn' : states[module.id].status.state" aria-hidden="true"></span>
        <span v-if="['service', 'hybrid'].includes(module.type) || states[module.id].progress?.running" class="a11y-only">{{ states[module.id].status.text }}</span>
      </button>
      </div>
      <p v-if="orderError" class="order-error" role="alert">{{ orderError }}</p>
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
.module-sort-list .module-sort-ghost { opacity: 0.25; }
.module-sort-list .module-sort-chosen { background: var(--color-accent-subtle); cursor: grabbing; }
.module-sort-list .module-item { touch-action: pan-y; gap: 8px; }
.module-drag-handle { display: inline-flex; flex: none; align-items: center; justify-content: center; width: 18px; height: 24px; margin-inline-start: -4px; color: var(--color-text-muted); cursor: grab; touch-action: none; }
.module-item:hover .module-drag-handle, .module-item:focus-visible .module-drag-handle { color: var(--color-text-secondary); }
.module-drag-handle:active, .module-sort-chosen .module-drag-handle { cursor: grabbing; }
.order-error { padding: 8px; color: var(--color-status-err); font-size: 12px; overflow-wrap: anywhere; }
.sidebar { position: relative; }
.sidebar-drop-hint { position: absolute; inset: 8px; z-index: 20; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 12px; min-inline-size: 0 !important; padding: 20px; text-align: center; background: var(--color-bg-sidebar); border: 1px dashed var(--color-accent); border-radius: 6px; opacity: 0; visibility: hidden; pointer-events: none; transition: opacity 150ms ease, visibility 150ms; }
.sidebar-drop-hint.is-visible { opacity: 1; visibility: visible; }
.sidebar-drop-hint svg { color: var(--color-accent-hover); }
.sidebar-drop-hint strong { font-size: 14px; font-weight: 500; line-height: 1.4; }
.sidebar-drop-hint span { color: var(--color-text-secondary); font-size: 12px; }
.sidebar.file-drop-target-active .sidebar-drop-hint { background: var(--color-bg-surface); }
@media (prefers-reduced-motion: reduce) { .sidebar-drop-hint { transition: none; } }
</style>
