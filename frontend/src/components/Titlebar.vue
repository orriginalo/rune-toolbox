<script setup lang="ts">
import { Minus, X } from 'lucide-vue-next'
import { version } from '../../package.json'

defineEmits<{ minimize: []; tray: [] }>()
</script>

<template>
  <header class="titlebar">
    <div class="titlebar-drag">
      <span class="titlebar-name">Rune Toolbox</span>
      <span class="font-mono text-text-secondary">v{{ version }}</span>
    </div>
    <div class="titlebar-controls">
      <button type="button" class="window-button" title="Свернуть" aria-label="Свернуть" @click="$emit('minimize')">
        <Minus :size="16" :stroke-width="1.75" aria-hidden="true" />
      </button>
      <button type="button" class="window-button window-close" title="Закрыть в трей" aria-label="Закрыть в трей" @click="$emit('tray')">
        <X :size="16" :stroke-width="1.75" aria-hidden="true" />
      </button>
    </div>
  </header>
</template>
