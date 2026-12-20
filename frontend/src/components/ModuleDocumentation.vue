<script setup lang="ts">
defineProps<{ embedded?: boolean }>()
import { onScopeDispose, ref } from 'vue'
import { Check, Copy } from 'lucide-vue-next'
import { ModuleManager } from '../../bindings/changeme'

const busy=ref(false), copied=ref(false), error=ref('')
let reset:ReturnType<typeof setTimeout>|undefined
async function copySpec(){
  if(busy.value)return
  busy.value=true;copied.value=false;error.value='';clearTimeout(reset)
  try{
    await ModuleManager.CopyModuleSpec()
    copied.value=true
    reset=setTimeout(()=>copied.value=false,4000)
  }catch(e){error.value=String(e)}finally{busy.value=false}
}
onScopeDispose(()=>clearTimeout(reset))
</script>
<template>
  <section class="module-documentation" :aria-labelledby="embedded ? undefined : 'module-docs-heading'">
    <h2 v-if="!embedded" id="module-docs-heading" class="section-label">Разработка модулей</h2>
    <div class="settings-list">
      <div class="setting-row">
        <div class="setting-copy">
          <h3>MODULE_SPEC.md</h3>
          <p>Контракт и API для разработки модулей с ИИ</p>
        </div>
        <button id="hub-copy-spec" type="button" class="control" :disabled="busy" @click="copySpec">
          <component :is="copied ? Check : Copy" :size="14" aria-hidden="true" />
          {{ busy ? 'Копирование…' : copied ? 'Файл скопирован' : 'Скопировать файл' }}
        </button>
      </div>
    </div>
    <p v-if="copied" class="copy-hint" role="status">Вставьте файл в чат с ИИ через Ctrl+V.</p>
    <p v-if="error" class="field-error" role="alert">{{ error }}</p>
  </section>
</template>
<style scoped>
.module-documentation { margin:28px 0 }
.setting-copy h3 { margin:0; font-size:13px; font-weight:500 }
.setting-row > .control { justify-self:end; min-inline-size:166px }
.copy-hint { margin-top:8px; color:var(--color-text-secondary); font-size:12px }
@media(max-width:720px) { .setting-row > .control { justify-self:start } }
</style>
