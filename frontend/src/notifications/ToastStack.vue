<script setup lang="ts">
import { computed, onScopeDispose, ref, watch } from 'vue'
import ToastCard from './ToastCard.vue'
import type { Notice } from './useNotifications'
const props=withDefaults(defineProps<{items:Notice[];interactive:boolean;bottomInset?:number}>(),{bottomInset:64})
defineEmits<{dismiss:[id:string]}>()
const now=ref(Date.now())
const latestExpiry=computed(()=>Math.max(0,...props.items.map(item=>item.expiresAt)))
let frame=0
function tick(){now.value=Date.now();frame=latestExpiry.value>now.value?requestAnimationFrame(tick):0}
watch(latestExpiry,()=>{cancelAnimationFrame(frame);frame=0;now.value=Date.now();if(latestExpiry.value>now.value)frame=requestAnimationFrame(tick)},{immediate:true})
onScopeDispose(()=>cancelAnimationFrame(frame))
</script>
<template>
 <TransitionGroup tag="aside" name="rune-toast" class="rune-toast-stack" :class="{'can-interact':interactive}" :style="{bottom:Math.max(64,bottomInset)+'px'}" aria-label="Уведомления Rune">
  <ToastCard v-for="item in items" :key="item.id" :item="item" :interactive="interactive" :now="now" @dismiss="$emit('dismiss',$event)"/>
 </TransitionGroup>
</template>
<style scoped>
.rune-toast-stack{position:absolute;right:20px;bottom:64px;width:min(352px,calc(100vw - 32px));display:flex;flex-direction:column;gap:8px;z-index:2000000;pointer-events:none}.rune-toast-stack.can-interact{pointer-events:auto}.rune-toast-enter-active,.rune-toast-leave-active,.rune-toast-move{transition:transform 220ms ease,opacity 180ms ease}.rune-toast-enter-from{opacity:0;transform:translateY(16px)}.rune-toast-leave-to{opacity:0;transform:translateY(-8px)}.rune-toast-leave-active{position:absolute}@media(prefers-reduced-motion:reduce){.rune-toast-enter-active,.rune-toast-leave-active,.rune-toast-move{transition:none}}
</style>
