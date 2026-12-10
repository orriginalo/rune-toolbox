<script setup lang="ts">
import { RefreshCw, Settings } from 'lucide-vue-next'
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
</script>

<template>
  <aside class="sidebar">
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
