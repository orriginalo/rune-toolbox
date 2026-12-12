<script setup lang="ts">
import ToastCard from './ToastCard.vue'
import type { Notice } from './useNotifications'
defineProps<{items:Notice[];interactive:boolean}>()
defineEmits<{dismiss:[id:string]}>()
</script>
<template>
 <TransitionGroup tag="aside" name="rune-toast" class="rune-toast-stack" :class="{'can-interact':interactive}" aria-label="Уведомления Rune">
  <ToastCard v-for="item in items" :key="item.id" :item="item" :interactive="interactive" @dismiss="$emit('dismiss',$event)"/>
 </TransitionGroup>
</template>
<style scoped>
.rune-toast-stack{position:absolute;right:20px;bottom:20px;width:min(352px,calc(100vw - 32px));display:flex;flex-direction:column;gap:8px;z-index:2000000;pointer-events:none}.rune-toast-stack.can-interact{pointer-events:auto}.rune-toast-enter-active,.rune-toast-leave-active,.rune-toast-move{transition:transform 220ms ease,opacity 180ms ease}.rune-toast-enter-from{opacity:0;transform:translateY(16px)}.rune-toast-leave-to{opacity:0;transform:translateY(-8px)}.rune-toast-leave-active{position:absolute}@media(prefers-reduced-motion:reduce){.rune-toast-enter-active,.rune-toast-leave-active,.rune-toast-move{transition:none}}
</style>
