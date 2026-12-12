<script setup lang="ts">
defineProps<{ embedded?: boolean }>()
import { computed,onMounted,onScopeDispose,ref } from 'vue'
import { Events } from '@wailsio/runtime'
import { Download,RefreshCw,RotateCcw } from 'lucide-vue-next'
import { UpdateService } from '../../bindings/changeme'
import ToggleSwitch from './ToggleSwitch.vue'
const emit=defineEmits<{ summary: [value: {current:string; latest:string; phase:string; autoCheck:boolean; error:string}] }>()
type Snapshot=Awaited<ReturnType<typeof UpdateService.Snapshot>>
const state=ref<Snapshot>(),error=ref(''),saving=ref(false),restarting=ref(false)
let disposed=false
function apply(value:Snapshot){if(!disposed&&value.revision>=(state.value?.revision??0)){state.value=value;emit('summary',{current:value.current,latest:value.latest,phase:value.phase,autoCheck:value.preferences.autoCheck,error:value.error})}}
const off=Events.On('app:update',({data})=>apply(data))
onMounted(async()=>{try{apply(await UpdateService.Snapshot())}catch(e){error.value=String(e)}})
onScopeDispose(()=>{disposed=true;off()})
const percent=computed(()=>state.value?.total?Math.min(100,Math.floor(state.value.written/state.value.total*100)):0)
const label=computed(()=>{
 const s=state.value;if(!s)return''
 return ({idle:'Проверка обновлений при запуске и каждые 6 часов',checking:'Проверка обновлений…','up-to-date':'Установлена последняя версия',available:`Доступна версия ${s.latest}`,downloading:`Загрузка ${s.latest} · ${percent.value}%`,verifying:'Проверка подписи обновления…',ready:`Версия ${s.latest} готова к установке`,error:'Не удалось обновить приложение'} as Record<string,string>)[s.phase]??s.phase
})
async function action(fn:()=>Promise<unknown>){error.value='';try{await fn();apply(await UpdateService.Snapshot())}catch(e){error.value=String(e)}}
async function preferences(key:'autoCheck'|'autoDownload',value:boolean){if(!state.value)return;saving.value=true;const next={...state.value.preferences,[key]:value};await action(()=>UpdateService.SavePreferences(next.autoCheck,next.autoDownload));saving.value=false}
async function restart(){restarting.value=true;await action(()=>UpdateService.Restart());restarting.value=false}
</script>
<template>
 <section class="update-settings" :aria-labelledby="embedded ? undefined : 'update-heading'">
  <h2 v-if="!embedded" id="update-heading" class="section-label">Обновления Toolbox</h2>
  <div v-if="!state" class="update-loading" role="status" aria-label="Загрузка настроек обновлений"></div>
  <template v-else>
   <div class="update-overview">
    <div><p class="update-version">Rune Toolbox <span>v{{ state.current }}</span></p><p class="update-status" role="status">{{ label }}</p></div>
    <div class="update-actions">
     <button v-if="state.phase==='ready'" class="control control-primary" :disabled="state.busy||restarting" @click="restart"><RotateCcw :size="14"/>{{ restarting?'Сохранение…':'Перезапустить и обновить' }}</button>
     <button v-else-if="state.phase==='available'&&!state.development" class="control control-primary" :disabled="state.busy" @click="action(()=>UpdateService.Download())"><Download :size="14"/>Скачать обновление</button>
     <button v-else class="control" :disabled="state.busy" @click="action(()=>UpdateService.Check())"><RefreshCw :size="14"/>Проверить</button>
    </div>
   </div>
   <div v-if="['downloading','verifying'].includes(state.phase)" class="update-progress" role="progressbar" aria-label="Загрузка обновления" :aria-valuenow="percent" aria-valuemin="0" aria-valuemax="100"><span :style="{width:percent+'%'}"></span></div>
   <div class="settings-list">
    <div class="setting-row"><div class="setting-copy"><label for="auto-update-check">Автоматическая проверка</label><p>Показывать доступные обновления в фоне</p></div><ToggleSwitch id="auto-update-check" :model-value="state.preferences.autoCheck" :disabled="saving" @update:model-value="preferences('autoCheck',$event)"/></div>
    <div class="setting-row"><div class="setting-copy"><label for="auto-update-download">Скачивать автоматически</label><p>Перезапуск — только по вашей команде</p></div><ToggleSwitch id="auto-update-download" :model-value="state.preferences.autoDownload" :disabled="saving" @update:model-value="preferences('autoDownload',$event)"/></div>
   </div>
   <p v-if="state.development" class="update-note">В wails dev доступны проверки; установка обновлений выполняется в обычной версии Toolbox.</p>
   <p v-if="state.error||error" class="field-error" role="alert">{{ error||state.error }}</p>
  </template>
  <p v-if="!state&&error" class="field-error" role="alert">{{ error }}</p>
 </section>
</template>
<style scoped>
.update-settings{margin:0 0 28px}.update-overview{display:flex;justify-content:space-between;align-items:center;gap:16px;padding:14px 0}.update-version{font-weight:500}.update-version span{font:12px var(--font-mono);color:var(--color-text-secondary);margin-left:6px}.update-status,.update-note{margin-top:5px;font-size:12px;color:var(--color-text-secondary)}.update-progress{height:2px;margin-bottom:12px;background:var(--color-border-subtle)}.update-progress span{display:block;height:100%;background:var(--color-accent);transition:width 120ms linear}.update-loading{height:130px;margin-top:12px;background:var(--color-bg-surface);animation:loading-pulse 1.4s ease-in-out infinite}@keyframes loading-pulse{50%{opacity:.45}}.update-actions{flex:none}@media(max-width:720px){.update-overview{align-items:flex-start;flex-direction:column}}@media(prefers-reduced-motion:reduce){.update-loading{animation:none}.update-progress span{transition:none}}
</style>
