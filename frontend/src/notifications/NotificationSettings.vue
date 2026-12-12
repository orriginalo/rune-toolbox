<script setup lang="ts">
defineProps<{ embedded?: boolean }>()
import { computed,ref,watch } from 'vue'
import { NotificationCenter } from '../../bindings/changeme'
import ToggleSwitch from '../components/ToggleSwitch.vue'
import { useNotifications } from './useNotifications'
const emit=defineEmits<{ summary: [value: {volume:number; muted:boolean; dnd:boolean}] }>()
const {state,ready,saving,error,save}=useNotifications()
const volume=ref(35),preview=ref('success')
watch(()=>state.value.settings.volume,value=>volume.value=Math.round(value*100),{immediate:true})
watch([state,ready],()=>{if(ready.value)emit('summary',{...state.value.settings})},{deep:true,immediate:true})
const busy=computed(()=>!ready.value||saving.value)
async function test(){try{await NotificationCenter.Preview(preview.value)}catch(e){error.value=String(e)}}
</script>
<template>
 <section class="notification-settings">
  <h2 v-if="!embedded" class="section-label">Уведомления</h2>
  <div class="settings-list">
   <div class="setting-row"><div class="setting-copy"><label for="notice-volume">Громкость звуков</label><p>Мягкие сигналы Rune вместо системного звука</p></div><div class="notice-volume"><input id="notice-volume" v-model.number="volume" class="range-input" type="range" min="0" max="100" step="1" :disabled="busy" :aria-valuetext="volume+'%'" @change="save({volume:volume/100})"/><output for="notice-volume">{{ volume }}%</output></div></div>
   <div class="setting-row"><div class="setting-copy"><label for="notice-muted">Без звука</label><p>Показывать карточки без звуковых сигналов</p></div><ToggleSwitch id="notice-muted" :model-value="state.settings.muted" :disabled="busy" @update:model-value="save({muted:$event})"/></div>
   <div class="setting-row"><div class="setting-copy"><label for="notice-dnd">Не беспокоить</label><p>Скрыть уведомления и отключить звуки, включая таймер</p></div><ToggleSwitch id="notice-dnd" :model-value="state.settings.dnd" :disabled="busy" @update:model-value="save({dnd:$event})"/></div>
   <div class="setting-row"><div class="setting-copy"><label for="notice-preview">Проверка уведомления</label></div><div class="notice-preview"><select id="notice-preview" v-model="preview" class="field"><option value="info">Обычное</option><option value="success">Успех</option><option value="warn">Предупреждение</option><option value="error">Ошибка</option><option value="timer">Таймер</option></select><button class="control" :disabled="busy||state.settings.dnd" @click="test">Показать</button></div></div>
  </div><p v-if="error" class="field-error" role="alert">{{ error }}</p>
 </section>
</template>
<style scoped>
.notification-settings{margin:28px 0}.notice-volume{display:flex;gap:12px;align-items:center}.notice-volume input{width:150px;accent-color:var(--color-accent)}.notice-volume output{width:34px;text-align:right;font-size:12px;font-variant-numeric:tabular-nums;color:var(--color-text-secondary)}.notice-preview{display:flex;gap:8px;align-items:center}.notice-preview select{max-width:170px}
</style>
