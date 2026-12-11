<script setup lang="ts">
import { computed } from 'vue'
import { Archive, Check, LoaderCircle, X } from 'lucide-vue-next'
import type { InstallSnapshot } from '../../bindings/changeme/models'
const props = defineProps<{ snapshot: InstallSnapshot }>()
defineEmits<{ cancel: [] }>()
const complete = computed(() => props.snapshot.phase === 'Установлен' && !props.snapshot.error)
const percent = computed(() => complete.value ? 100 : props.snapshot.total_bytes ? Math.min(100, Math.floor(props.snapshot.processed_bytes / props.snapshot.total_bytes * 100)) : undefined)
function bytes(value: number) { return value < 1024 * 1024 ? `${(value / 1024).toFixed(0)} КБ` : `${(value / 1024 / 1024).toFixed(1)} МБ` }
</script>

<template>
  <div class="install-progress" :class="{ 'is-complete': complete }" role="status" :aria-busy="snapshot.busy">
    <div class="install-progress-heading">
      <Check v-if="complete" :size="17" aria-hidden="true" />
      <LoaderCircle v-else-if="snapshot.busy" class="install-spinner" :size="17" aria-hidden="true" />
      <Archive v-else :size="17" aria-hidden="true" />
      <div><strong>{{ snapshot.phase }}</strong><span v-if="snapshot.source">{{ snapshot.source }}</span></div>
      <button v-if="snapshot.busy" type="button" class="control icon-button" title="Отменить установку" aria-label="Отменить установку" @click="$emit('cancel')"><X :size="15" aria-hidden="true" /></button>
    </div>
    <template v-if="snapshot.busy || complete">
      <div class="install-track" :class="{ indeterminate: percent === undefined }" role="progressbar" aria-label="Установка модуля" aria-valuemin="0" aria-valuemax="100" :aria-valuenow="percent"><div :style="percent === undefined ? undefined : { width: percent + '%' }"></div></div>
      <div class="install-progress-caption"><span>{{ complete ? 'Модуль добавлен в список' : snapshot.total_bytes ? `${bytes(snapshot.processed_bytes)} / ${bytes(snapshot.total_bytes)}` : 'Выполняется…' }}</span><span v-if="percent !== undefined">{{ percent }}%</span></div>
    </template>
  </div>
</template>

<style scoped>
.install-progress{margin-top:14px;padding:14px;border:1px solid var(--color-border-subtle);border-radius:6px;background:var(--color-bg-surface)}
.install-progress-heading{display:flex;align-items:center;gap:10px;min-width:0}.install-progress-heading>svg{flex:none;color:var(--color-accent-hover)}.install-progress-heading>div{display:grid;gap:3px;min-width:0;flex:1}.install-progress-heading strong{font-size:13px;font-weight:500}.install-progress-heading span{font-size:12px;color:var(--color-text-secondary);overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.install-progress-heading button{flex:none}
.install-track{height:3px;margin-top:14px;background:var(--color-border-subtle);overflow:hidden;border-radius:2px}.install-track>div{height:100%;background:var(--color-accent);transition:width 180ms ease}.install-track.indeterminate>div{width:35%;animation:install-travel 1.4s ease-in-out infinite}.install-progress-caption{display:flex;justify-content:space-between;margin-top:7px;gap:12px;color:var(--color-text-secondary);font-size:11px;font-variant-numeric:tabular-nums}.is-complete .install-progress-heading>svg{color:var(--color-status-ok)}.install-spinner{animation:install-spin 1.5s linear infinite}
@keyframes install-spin{to{transform:rotate(360deg)}}@keyframes install-travel{from{transform:translateX(-110%)}to{transform:translateX(390%)}}
@media(prefers-reduced-motion:reduce){.install-spinner,.install-track.indeterminate>div{animation:none}.install-track>div{transition:none}}
</style>
