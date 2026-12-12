<script setup lang="ts">
import { computed } from 'vue'
import { Bell, X } from 'lucide-vue-next'
import { moduleIcon } from '../modules/icons'
import type { Notice } from './useNotifications'
const props=defineProps<{item:Notice;interactive:boolean}>()
defineEmits<{dismiss:[id:string]}>()
const time=computed(()=>Date.now()-props.item.createdAt<45000?'только что':new Date(props.item.createdAt).toLocaleTimeString('ru-RU',{hour:'2-digit',minute:'2-digit'}))
const lifetime=computed(()=>`${Math.max(1,props.item.expiresAt-Date.now())}ms`)
</script>
<template>
 <article class="rune-toast" :data-level="item.level" :role="item.progress != null ? 'group' : item.level === 'error' ? 'alert' : 'status'" aria-atomic="true">
  <header class="toast-source"><span class="toast-icon"><component :is="item.moduleId ? moduleIcon(item.icon || 'box') : Bell" :size="14" :stroke-width="1.75" aria-hidden="true"/></span><span class="toast-module">{{ item.moduleName || 'Система' }}</span><time :datetime="new Date(item.createdAt).toISOString()">{{ time }}</time><button v-if="interactive" type="button" class="toast-close" aria-label="Закрыть уведомление" @click="$emit('dismiss',item.id)"><X :size="13" aria-hidden="true"/></button></header>
  <strong class="toast-title">{{ item.title }}</strong>
  <p v-if="item.body" class="toast-body">{{ item.body }}</p>
  <div v-if="item.progress != null" class="toast-progress-label"><span>Прогресс</span><span>{{ Math.round(item.progress) }}%</span></div>
  <div v-if="item.progress != null" class="toast-track" role="progressbar" aria-label="Ход операции" aria-valuemin="0" aria-valuemax="100" :aria-valuenow="item.progress"><span :style="{width:item.progress+'%'}"/></div>
  <div v-else class="toast-track" aria-hidden="true"><span :key="item.expiresAt" class="toast-lifetime" :style="{animationDuration:lifetime}"/></div>
 </article>
</template>
<style scoped>
.rune-toast{--notice-color:var(--color-accent);position:relative;width:100%;overflow:hidden;background:rgba(22,22,27,.94);backdrop-filter:blur(8px);border:1px solid var(--color-border-strong);border-radius:6px;padding:12px 14px 14px;color:var(--color-text-primary)}
.rune-toast[data-level=success]{--notice-color:var(--color-status-ok)}.rune-toast[data-level=warn]{--notice-color:var(--color-status-warn)}.rune-toast[data-level=error]{--notice-color:var(--color-status-err)}
.toast-source{display:flex;align-items:center;gap:7px;min-width:0;margin-bottom:8px;color:var(--color-text-secondary);font-size:11px;line-height:16px}.toast-icon{display:inline-flex;color:var(--notice-color);flex:none}.toast-module{overflow:hidden;text-overflow:ellipsis;white-space:nowrap;flex:1}.toast-source time{flex:none;color:var(--color-text-muted);font-size:10px;font-variant-numeric:tabular-nums}.toast-title{display:block;font-size:13px;font-weight:600;line-height:18px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.toast-body{display:-webkit-box;-webkit-box-orient:vertical;-webkit-line-clamp:2;overflow:hidden;margin:5px 0 0;font-size:12px;line-height:17px;color:var(--color-text-secondary);overflow-wrap:anywhere}.toast-close{display:grid;place-items:center;flex:none;width:24px;height:24px;margin:-4px -6px -4px 1px;border:0;border-radius:4px;background:transparent;color:var(--color-text-secondary);cursor:pointer}.toast-close:hover{background:var(--color-bg-hover);color:var(--color-text-primary)}.toast-track{position:absolute;bottom:0;left:0;right:0;height:2px;background:var(--color-border-subtle)}.toast-track>span{display:block;height:100%;background:var(--notice-color);transition:width 180ms linear}.toast-lifetime{width:100%;transform-origin:left;animation:toast-expire linear forwards}.toast-progress-label{display:flex;justify-content:space-between;margin-top:8px;font-size:10px;color:var(--color-text-muted);font-variant-numeric:tabular-nums}@keyframes toast-expire{to{transform:scaleX(0)}}@media(prefers-reduced-motion:reduce){.toast-lifetime{animation:none}.toast-track>span{transition:none}}
</style>
