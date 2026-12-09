<script setup lang="ts">
import { nextTick } from 'vue'
import { Play, Settings2, Terminal } from 'lucide-vue-next'

type Tab = 'Actions' | 'Settings' | 'Console'
const props = defineProps<{ hasActions: boolean }>()
const selected = defineModel<Tab>({ required: true })
const icons = { Actions: Play, Settings: Settings2, Console: Terminal }
const labels = { Actions: 'Действия', Settings: 'Настройки', Console: 'Консоль' }

function moveFocus(event: KeyboardEvent, tab: Tab) {
  const tabs: Tab[] = props.hasActions ? ['Actions', 'Settings', 'Console'] : ['Settings', 'Console']
  const index = tabs.indexOf(tab)
  const positions: Record<string, number> = {
    ArrowLeft: (index + tabs.length - 1) % tabs.length,
    ArrowRight: (index + 1) % tabs.length,
    Home: 0,
    End: tabs.length - 1,
  }
  const position = positions[event.key]
  if (position === undefined) return
  event.preventDefault()
  const next = tabs[position]
  selected.value = next
  void nextTick(() => document.getElementById('tab-' + next)?.focus())
}
</script>

<template>
  <div class="tabs-border">
    <div class="content-width module-navigation">
    <div class="workspace-tabs" role="tablist" aria-label="Разделы модуля">
      <template v-for="tab in (['Actions', 'Settings', 'Console'] as const)" :key="tab">
        <button
          v-if="tab !== 'Actions' || hasActions"
          :id="'tab-' + tab"
          type="button"
          role="tab"
          class="workspace-tab"
          :aria-selected="selected === tab"
          :aria-controls="selected === tab ? 'panel-' + tab : undefined"
          :tabindex="selected === tab ? 0 : -1"
          @click="selected = tab"
          @keydown="moveFocus($event, tab)"
        >
          <component :is="icons[tab]" :size="16" :stroke-width="1.75" aria-hidden="true" />
          {{ labels[tab] }}
        </button>
      </template>
    </div>
    <slot />
    </div>
  </div>
</template>
