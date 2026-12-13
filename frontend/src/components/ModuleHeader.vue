<script setup lang="ts">
import { Trash2 } from 'lucide-vue-next'
import type { ModuleManifest } from '../modules/types'

defineEmits<{ remove: [] }>()
defineProps<{ module: ModuleManifest }>()
</script>

<template>
  <header class="module-header">
    <div class="module-header-inner content-width">
      <div class="module-intro">
        <h1>{{ module.name }}</h1>
        <p :title="module.description">{{ module.description }}</p>
      </div>
      <button type="button" class="control icon-button module-remove" title="Удалить модуль" aria-label="Удалить модуль" @click="$emit('remove')"><Trash2 :size="16" :stroke-width="1.75" aria-hidden="true"/></button>
    </div>
  </header>
</template>
<style scoped>
.module-remove{margin-left:auto;color:var(--color-text-secondary)}.module-remove:hover{color:var(--color-status-err)}
</style>
