<script setup lang="ts">
import { ArrowLeft, Minus, X } from 'lucide-vue-next'
import { Browser } from '@wailsio/runtime'
import { version } from '../../package.json'
import type { Status } from '../modules/types'

const authorURL = 'https://github.com/orriginalo'

defineProps<{ focused?: boolean; moduleName?: string; status?: Status }>()
defineEmits<{ minimize: []; tray: []; back: [] }>()
</script>

<template>
  <header class="titlebar">
    <div class="titlebar-drag">
      <div v-if="focused" class="titlebar-focus">
        <button id="exit-module-focus" type="button" class="focus-back" @click="$emit('back')"><ArrowLeft :size="14" :stroke-width="1.75" aria-hidden="true" />Назад</button>
        <span class="titlebar-focus-name">{{ moduleName }}</span>
        <span v-if="status" class="status-dot" :data-state="status.state" role="img" :aria-label="status.text" :title="status.text"></span>
      </div>
      <div v-else class="titlebar-brand">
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
