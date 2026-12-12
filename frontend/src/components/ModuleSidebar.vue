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
        :aria-label="module.name"
        :aria-describedby="['service', 'hybrid'].includes(module.type) || states[module.id].progress?.running ? `module-status-${module.id}` : undefined"
        :title="[module.name, (['service', 'hybrid'].includes(module.type) || states[module.id].progress?.running) ? states[module.id].status.text : ''].filter(Boolean).join(' · ')"
        @click="$emit('select', module.id)"
      >
        <span class="module-drag-handle" title="Перетащить модуль" @click.stop><GripVertical :size="14" :stroke-width="1.75" aria-hidden="true" /></span>
        <component :is="moduleIcon(module.icon)" :size="16" :stroke-width="1.75" aria-hidden="true" />
        <span class="module-label">{{ module.short_name || module.name }}</span>
        <span class="module-status">
          <template v-if="['service', 'hybrid'].includes(module.type) || states[module.id].progress?.running">
            <span class="status-dot" :data-state="module.type === 'utility' ? 'warn' : states[module.id].status.state" aria-hidden="true"></span>
            <span :id="`module-status-${module.id}`" class="a11y-only">{{ states[module.id].status.text }}</span>
          </template>
        </span>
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
.module-sort-list { display: grid; gap: 2px; }
.module-sort-list .module-item { display: grid; grid-template-columns: 14px 16px minmax(0, 1fr) 6px; align-items: center; height: 38px; min-height: 38px; gap: 8px; touch-action: pan-y; }
.module-label { min-inline-size: 0; overflow: hidden; white-space: nowrap; text-overflow: ellipsis; line-height: 20px; }
.module-status { display: flex; align-items: center; justify-content: center; inline-size: 6px; }
.module-drag-handle { display: inline-flex; align-items: center; justify-content: center; width: 14px; height: 24px; color: var(--color-text-secondary); cursor: grab; touch-action: none; opacity: 0; transition: opacity 120ms ease; }
.module-item:hover .module-drag-handle, .module-item:focus-visible .module-drag-handle, .module-sort-chosen .module-drag-handle { opacity: 1; }
.sidebar-footer .sidebar-item { padding-inline-start: 30px; gap: 8px; }
.module-drag-handle:active, .module-sort-chosen .module-drag-handle { cursor: grabbing; }
.order-error { padding: 8px; color: var(--color-status-err); font-size: 12px; overflow-wrap: anywhere; }
.sidebar { position: relative; }
.sidebar-drop-hint { position: absolute; inset: 8px; z-index: 20; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 12px; min-inline-size: 0 !important; padding: 20px; text-align: center; background: var(--color-bg-sidebar); border: 1px dashed var(--color-accent); border-radius: 6px; opacity: 0; visibility: hidden; pointer-events: none; transition: opacity 150ms ease, visibility 150ms; }
.sidebar-drop-hint.is-visible { opacity: 1; visibility: visible; }
.sidebar-drop-hint svg { color: var(--color-accent-hover); }
.sidebar-drop-hint strong { font-size: 14px; font-weight: 500; line-height: 1.4; }
.sidebar-drop-hint span { color: var(--color-text-secondary); font-size: 12px; }
.sidebar.file-drop-target-active .sidebar-drop-hint { background: var(--color-bg-surface); }
@media (hover: none) { .module-drag-handle { opacity: 1; } }
@media (prefers-reduced-motion: reduce) { .sidebar-drop-hint, .module-drag-handle { transition: none; } }
</style>
