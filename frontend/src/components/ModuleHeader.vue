<script setup lang="ts">
import type { ModuleManifest } from '../modules/types'

defineProps<{ module: ModuleManifest }>()
</script>

<template>
  <header class="module-header">
    <div class="module-header-inner content-width">
      <div class="module-intro">
        <h1>{{ module.name }}</h1>
        <p :title="module.description">{{ module.description }}</p>
      </div>

    </div>
  </header>
</template>
