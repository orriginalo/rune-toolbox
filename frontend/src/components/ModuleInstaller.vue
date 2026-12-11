<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { Download, Github, LoaderCircle } from 'lucide-vue-next'
import { GetModuleInstall, PrepareModuleInstall, InstallPreparedModule, CancelModuleInstall } from '../../bindings/changeme/modulemanager'
import type { InstallSnapshot } from '../../bindings/changeme/models'
const emit = defineEmits<{ installed: [] }>()
const repository = ref('')
const snapshot = ref<InstallSnapshot>()
const error = ref('')
const loading = ref(true)
let timer: ReturnType<typeof setTimeout> | undefined
let alive = true
let lastPhase = ''
async function poll() {
 try { const result = await GetModuleInstall(); if(!alive)return; snapshot.value=result; if(result.phase==='Установлен' && lastPhase!==result.phase)emit('installed');lastPhase=result.phase;error.value='' }
 catch(cause){if(alive)error.value=String(cause)}
 finally{if(alive){loading.value=false;timer=setTimeout(poll,1000)}}
}
async function action(callback:()=>Promise<unknown>){try{await callback();await pollOnce()}catch(cause){error.value=String(cause)}}
async function pollOnce(){snapshot.value=await GetModuleInstall()}
onMounted(poll)
onUnmounted(()=>{alive=false;clearTimeout(timer)})
</script>

<template>
 <section class="module-installer" aria-labelledby="module-install-title">
  <h2 id="module-install-title" class="section-label">Установка модулей</h2>
  <p class="installer-hint">Ссылка на GitHub → проверка module.build.json → сборка. Go, uv и npm устанавливаются отдельно.</p>
  <div v-if="loading" class="installer-skeleton" aria-label="Загрузка установщика" aria-busy="true"></div>
  <form v-else class="installer-source" @submit.prevent="action(()=>PrepareModuleInstall(repository))">
   <label for="module-repository"><Github :size="16" aria-hidden="true" />Репозиторий GitHub</label>
   <div><input id="module-repository" v-model="repository" type="url" required placeholder="https://github.com/owner/rune-module" :disabled="snapshot?.busy"/><button class="control" :disabled="snapshot?.busy" type="submit">Проверить</button></div>
  </form>
  <p v-if="error || snapshot?.error" class="installer-error" role="alert">{{ error || snapshot?.error }}</p>
  <div v-if="snapshot?.plan" class="installer-plan">
   <strong>{{ snapshot.plan.name }} <span>v{{ snapshot.plan.version }}</span></strong>
   <code>{{ snapshot.plan.commit.slice(0,12) }}</code>
   <p class="installer-hint">Сборка запускает код этого репозитория. Устанавливайте модули из доверенных источников. Приватные репозитории используют авторизацию GitHub CLI.</p>
   <p v-if="snapshot.plan.missing_tools?.length" class="installer-error">Нужны инструменты: {{ snapshot.plan.missing_tools?.join(', ') }}. Установите их и повторите проверку.</p>
   <details><summary>Шаги сборки и файлы</summary><pre>{{ snapshot.plan.recipe }}</pre></details>
   <button class="control primary" :disabled="snapshot.busy || !!snapshot.plan.missing_tools?.length" @click="action(InstallPreparedModule)"><Download :size="16" aria-hidden="true"/>Собрать и установить</button>
  </div>
  <div v-if="snapshot?.phase" class="installer-phase" role="status"><LoaderCircle v-if="snapshot.busy" :size="14" aria-hidden="true"/>{{ snapshot.phase }}<button v-if="snapshot.busy" class="control" @click="action(CancelModuleInstall)">Отменить</button></div>
  <details v-if="snapshot?.log"><summary>Журнал установки</summary><pre class="installer-log">{{ snapshot.log }}</pre></details>
 </section>
</template>

<style scoped>
.module-installer{margin-bottom:28px}.installer-hint{color:var(--color-text-secondary);margin:8px 0 14px}.installer-source label{display:flex;gap:8px;align-items:center;margin-bottom:8px}.installer-source>div{display:flex;gap:8px}.installer-source input{flex:1;min-width:0;background:var(--color-bg-surface);border:1px solid var(--color-border-strong);border-radius:4px;padding:7px 10px;color:var(--color-text-primary)}.installer-error{color:var(--color-status-err);overflow-wrap:anywhere}.installer-plan{margin:16px 0;padding:14px;border:1px solid var(--color-border-subtle);border-radius:6px}.installer-plan strong{display:block;font-weight:500}.installer-plan strong span,.installer-plan code{color:var(--color-text-secondary)}.installer-plan details{margin:12px 0}.installer-phase{display:flex;align-items:center;gap:8px;margin:12px 0}.installer-phase button{margin-left:auto}pre{white-space:pre-wrap;overflow-wrap:anywhere;font:12px/1.5 var(--font-mono);max-height:240px;overflow:auto}.installer-log{padding:12px;background:var(--color-terminal)}summary{cursor:pointer;color:var(--color-text-secondary)}.installer-skeleton{height:68px;background:var(--color-bg-hover);border-radius:4px}
</style>
