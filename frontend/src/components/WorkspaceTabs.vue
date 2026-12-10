<script setup lang="ts">
import { nextTick } from 'vue'
import { PanelsTopLeft, Play, Settings2, Terminal } from 'lucide-vue-next'
import type { ModuleTab } from '../modules/navigation'

const props = defineProps<{ tabs: ModuleTab[] }>()
const selected = defineModel<ModuleTab>({ required: true })
const icons = { Overlay: PanelsTopLeft, View: PanelsTopLeft, Actions: Play, Settings: Settings2, Console: Terminal }
const labels = { Overlay: 'Виджет', View: 'Интерфейс', Actions: 'Действия', Settings: 'Настройки', Console: 'Консоль' }

function moveFocus(event: KeyboardEvent, tab: ModuleTab) {
  const index = props.tabs.indexOf(tab)
  const positions: Record<string, number> = {
    ArrowLeft: (index + props.tabs.length - 1) % props.tabs.length,
    ArrowRight: (index + 1) % props.tabs.length,
    Home: 0,
    End: props.tabs.length - 1,
  }
  const position = positions[event.key]
  if (position === undefined) return
  event.preventDefault()
  const next = props.tabs[position]
  selected.value = next
  void nextTick(() => document.getElementById('tab-' + next)?.focus())
}
</script>

<template>
  <div class="tabs-border">
    <div class="content-width module-navigation">
      <div class="workspace-tabs" role="tablist" aria-label="Разделы модуля">
        <button
          v-for="tab in tabs" :key="tab" :id="'tab-' + tab"
          type="button" role="tab" class="workspace-tab"
          :aria-selected="selected === tab"
          :aria-controls="selected === tab ? 'panel-' + tab : undefined"
          :tabindex="selected === tab ? 0 : -1"
          @click="selected = tab" @keydown="moveFocus($event, tab)"
        >
          <component :is="icons[tab]" :size="16" :stroke-width="1.75" aria-hidden="true" />
          {{ labels[tab] }}
        </button>
      </div>
      <slot />
    </div>
  </div>
</template>
