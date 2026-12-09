<script setup lang="ts">
defineProps<{ id?: string; label?: string; labelledby?: string; describedby?: string }>()
const enabled = defineModel<boolean>({ required: true })
</script>

<template>
  <button
    :id="id"
    type="button"
    role="switch"
    class="toggle"
    :aria-checked="enabled"
    :aria-label="label"
    :aria-labelledby="labelledby"
    :aria-describedby="describedby"
    @click="enabled = !enabled"
  >
    <span class="toggle-thumb" aria-hidden="true"></span>
  </button>
</template>
