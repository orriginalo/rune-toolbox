<script setup lang="ts">
import { Minus, X } from 'lucide-vue-next'
import { Browser } from '@wailsio/runtime'
import { version } from '../../package.json'

const authorURL = 'https://github.com/orriginalo'

defineEmits<{ minimize: []; tray: [] }>()
</script>

<template>
  <header class="titlebar">
    <div class="titlebar-drag">
      <div class="titlebar-brand">
        <span class="titlebar-name">Rune Toolbox</span>
        <span class="font-mono text-text-secondary">v{{ version }}</span>
        <a class="titlebar-author" :href="authorURL" target="_blank" rel="noopener noreferrer" aria-label="by runedeluxe — профиль GitHub в браузере" @click.prevent="Browser.OpenURL(authorURL)">by runedeluxe</a>
      </div>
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
