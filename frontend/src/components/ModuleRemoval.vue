<script setup lang="ts">
import { ref } from 'vue'
import { Trash2 } from 'lucide-vue-next'
import type { ModuleManifest } from '../modules/types'
import ModalDialog from './ModalDialog.vue'
const props=defineProps<{module:ModuleManifest;remove:(id:string)=>Promise<boolean>;error?:string}>()
const emit=defineEmits<{close:[]}>()
const busy=ref(false),failure=ref('')
async function confirm(){
 if(busy.value)return
 busy.value=true;failure.value=''
 try{if(await props.remove(props.module.id))emit('close');else failure.value='Не удалось удалить модуль.'}
 catch(error){failure.value=String(error)}
 finally{busy.value=false}
}
function cancel(event:Event){if(busy.value)event.preventDefault()}
</script>
<template>
 <ModalDialog :title="`Удалить «${module.name}»?`" description="Модуль будет остановлен и убран из Toolbox. Настройки и данные сохранятся." @close="$emit('close')" @cancel="cancel">
  <p v-if="failure" class="field-error" role="alert">{{error||failure}}</p>
  <div class="modal-actions">
   <button type="button" class="control" autofocus :disabled="busy" @click="$emit('close')">Отмена</button>
   <button type="button" class="control control-danger" :disabled="busy" @click="confirm"><Trash2 :size="15" aria-hidden="true"/>{{busy?'Удаление…':'Удалить модуль'}}</button>
  </div>
 </ModalDialog>
</template>
