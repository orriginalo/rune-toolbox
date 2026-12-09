<script setup lang="ts">
import { onBeforeUnmount, onMounted, useId, useTemplateRef } from 'vue'

defineProps<{ title: string; description?: string }>()
defineEmits<{ close: [] }>()

const titleId = useId()
const descriptionId = useId()
const dialog = useTemplateRef<HTMLDialogElement>('dialog')
onMounted(() => dialog.value?.showModal())
onBeforeUnmount(() => dialog.value?.close())
</script>

<template>
  <dialog ref="dialog" class="modal" :aria-labelledby="titleId" :aria-describedby="description ? descriptionId : undefined" @close="$emit('close')">
    <h2 :id="titleId">{{ title }}</h2>
    <p v-if="description" :id="descriptionId" class="modal-description">{{ description }}</p>
    <slot />
  </dialog>
</template>
