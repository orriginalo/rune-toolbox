<script setup lang="ts">
import { nextTick, onMounted, onUnmounted, ref } from 'vue'
import { Archive, ChevronDown, Download, Github, Plus, X } from 'lucide-vue-next'
import { GetModuleInstall, PrepareModuleInstall, InstallPreparedModule, CancelModuleInstall, ImportModuleArchive, PickPath } from '../../bindings/changeme/modulemanager'
import InstallProgress from './InstallProgress.vue'
import type { InstallSnapshot } from '../../bindings/changeme/models'
defineProps<{ buttonTarget?: string }>()
const emit = defineEmits<{ installed: [] }>()
const repository = ref('')
const snapshot = ref<InstallSnapshot>()
const error = ref('')
const pollError = ref('')
const choosingArchive = ref(false)
const loading = ref(true)
const menuOpen = ref(false)
const remoteOpen = ref(false)
const controls = ref<HTMLElement>()
const master = ref<HTMLButtonElement>()
const menu = ref<HTMLElement>()
const dialog = ref<HTMLDialogElement>()
const repositoryInput = ref<HTMLInputElement>()
async function toggleMenu(){menuOpen.value=!menuOpen.value;if(menuOpen.value){await nextTick();menu.value?.querySelector<HTMLButtonElement>('[role=menuitem]')?.focus()}}
function dismissMenu(focus=false){menuOpen.value=false;if(focus)master.value?.focus()}
function menuKeys(event:KeyboardEvent){
 if(event.key==='Escape'){event.preventDefault();dismissMenu(true);return}
 const items=Array.from(menu.value?.querySelectorAll<HTMLButtonElement>('[role=menuitem]')??[])
 const current=items.indexOf(document.activeElement as HTMLButtonElement)
 const index=event.key==='ArrowDown'?(current+1)%items.length:event.key==='ArrowUp'?(current-1+items.length)%items.length:event.key==='Home'?0:event.key==='End'?items.length-1:-1
 if(index>=0){event.preventDefault();items[index]?.focus()}
 if(event.key==='Tab')dismissMenu()
}
function outsideMenu(event:PointerEvent){if(!controls.value?.contains(event.target as Node))dismissMenu()}
async function openRemote(){dismissMenu();remoteOpen.value=true;await nextTick();dialog.value?.showModal();repositoryInput.value?.focus()}
function closeRemote(){dialog.value?.close()}
function remoteClosed(){remoteOpen.value=false;master.value?.focus()}

let timer: ReturnType<typeof setTimeout> | undefined
let alive = true
let lastInstalledID = ''
function accept(result: InstallSnapshot) {
 if(result.operation_id && result.operation_id!==snapshot.value?.operation_id || result.error && result.error!==snapshot.value?.error)error.value=''
 snapshot.value=result
 if(result.phase==='Распаковка архива' && remoteOpen.value)closeRemote()
 if(result.phase==='Установлен' && result.operation_id!==lastInstalledID){lastInstalledID=result.operation_id;if(remoteOpen.value)closeRemote();emit('installed')}
}
async function poll() {
 try { const result=await GetModuleInstall();if(!alive)return;accept(result);pollError.value='' }
 catch(cause){if(alive)pollError.value=String(cause)}
 finally{if(alive){loading.value=false;timer=setTimeout(poll,snapshot.value?.busy ? 250 : 1000)}}
}
async function action(callback:()=>Promise<unknown>){error.value='';try{await callback();const result=await GetModuleInstall();if(alive)accept(result)}catch(cause){error.value=String(cause)}}
async function chooseArchive(){
 dismissMenu();choosingArchive.value=true
 try{const filename=await PickPath('file');if(filename)await action(()=>ImportModuleArchive(filename))}
 catch(cause){error.value=String(cause)}
 finally{choosingArchive.value=false;master.value?.focus()}
}
onMounted(()=>{document.addEventListener('pointerdown',outsideMenu);void poll()})
onUnmounted(()=>{alive=false;clearTimeout(timer);document.removeEventListener('pointerdown',outsideMenu);dialog.value?.close()})
</script>

<template>
 <section :id="buttonTarget ? undefined : 'module-archive-drop'" class="module-installer" :class="{compact:buttonTarget}" :aria-labelledby="buttonTarget ? undefined : 'module-install-title'" :data-file-drop-target="buttonTarget || snapshot?.busy || choosingArchive || loading ? undefined : ''">
  <Teleport :to="buttonTarget || 'body'" :disabled="!buttonTarget">
  <div class="installer-heading" :id="buttonTarget ? 'module-archive-drop' : undefined" :data-file-drop-target="buttonTarget && !snapshot?.busy && !choosingArchive && !loading ? '' : undefined">
   <h2 v-if="!buttonTarget" id="module-install-title" class="section-label">Установка модулей</h2>
   <div ref="controls" class="installer-controls">
    <button ref="master" type="button" class="control" aria-haspopup="menu" :aria-expanded="menuOpen" aria-controls="module-install-menu" title="Установить модуль или перетащить ZIP на эту кнопку" :disabled="loading || snapshot?.busy || choosingArchive" @click="toggleMenu" @keydown.down.prevent="menuOpen ? undefined : toggleMenu()"><Plus :size="16" :stroke-width="1.75" aria-hidden="true"/>Установить модуль<ChevronDown :size="14" aria-hidden="true"/></button>
    <div v-if="menuOpen" id="module-install-menu" ref="menu" class="installer-menu" role="menu" aria-label="Источник модуля" @keydown="menuKeys">
     <button type="button" role="menuitem" @click="chooseArchive"><Archive :size="17" :stroke-width="1.75" aria-hidden="true"/><span>Локальный архив<small>ZIP с готовым модулем</small></span></button>
     <button type="button" role="menuitem" @click="openRemote"><Github :size="17" :stroke-width="1.75" aria-hidden="true"/><span>Удалённый репозиторий<small>GitHub</small></span></button>
    </div>
   </div>
  </div>
  </Teleport>
  <div v-if="loading && !buttonTarget" class="installer-skeleton" aria-label="Загрузка установщика" aria-busy="true"></div>
  <p v-if="!remoteOpen && (error || snapshot?.error || pollError)" class="installer-error" role="alert">{{ error || snapshot?.error || pollError }}</p>
  <InstallProgress v-if="!remoteOpen && snapshot?.phase" :snapshot="snapshot" @cancel="action(CancelModuleInstall)" />
  <details v-if="!remoteOpen && snapshot?.log"><summary>Журнал установки</summary><pre class="installer-log">{{ snapshot.log }}</pre></details>
  <dialog ref="dialog" class="modal installer-dialog" aria-labelledby="remote-install-title" @close="remoteClosed">
   <header class="installer-dialog-heading"><h2 id="remote-install-title">Удалённый репозиторий</h2><button class="control icon-button" type="button" aria-label="Закрыть установку" @click="closeRemote"><X :size="16" aria-hidden="true"/></button></header>
   <form class="installer-source" @submit.prevent="action(()=>PrepareModuleInstall(repository))">
    <label for="module-repository">Ссылка на GitHub</label>
    <div><input id="module-repository" ref="repositoryInput" v-model="repository" type="url" required placeholder="https://github.com/owner/rune-module" :disabled="snapshot?.busy || choosingArchive"/><button class="control" :disabled="snapshot?.busy || choosingArchive" type="submit">Проверить</button></div>
   </form>
   <p v-if="error || snapshot?.error || pollError" class="installer-error" role="alert">{{ error || snapshot?.error || pollError }}</p>
   <div v-if="snapshot?.plan" class="installer-plan">
    <strong>{{ snapshot.plan.name }} <span>v{{ snapshot.plan.version }}</span></strong><code>{{ snapshot.plan.commit.slice(0,12) }}</code>
    <p class="installer-hint">Сборка запускает код репозитория. Приватные репозитории используют авторизацию GitHub CLI.</p>
    <p v-if="snapshot.plan.missing_tools?.length" class="installer-error">Нужны инструменты: {{ snapshot.plan.missing_tools?.join(', ') }}. Установите их и повторите проверку.</p>
    <details><summary>Шаги сборки и файлы</summary><pre>{{ snapshot.plan.recipe }}</pre></details>
    <button class="control primary" :disabled="snapshot.busy || choosingArchive || !!snapshot.plan.missing_tools?.length" @click="action(InstallPreparedModule)"><Download :size="16" aria-hidden="true"/>Собрать и установить</button>
   </div>
   <InstallProgress v-if="snapshot?.phase" :snapshot="snapshot" @cancel="action(CancelModuleInstall)" />
   <details v-if="snapshot?.log"><summary>Журнал установки</summary><pre class="installer-log">{{ snapshot.log }}</pre></details>
  </dialog>
 </section>
</template>
<style scoped>
.module-installer{margin-bottom:28px}.module-installer.compact{margin:0}.installer-heading{display:flex;align-items:center;justify-content:space-between;gap:12px}.installer-heading h2{margin:0}.installer-controls{position:relative}.installer-menu{position:absolute;top:calc(100% + 6px);right:0;z-index:10;width:260px;padding:4px;border:1px solid var(--color-border-strong);border-radius:6px;background:var(--color-bg-surface)}.installer-menu button{display:flex;align-items:center;gap:10px;width:100%;padding:10px;text-align:left;background:transparent;border:0;border-radius:4px;color:var(--color-text-primary);cursor:pointer}.installer-menu button:hover,.installer-menu button:focus-visible{background:var(--color-bg-hover)}.installer-menu span{display:grid;gap:3px}.installer-menu small{color:var(--color-text-secondary);font-size:12px}.file-drop-target-active .installer-controls>button{border-color:var(--color-accent);background:var(--color-accent-subtle)}.installer-dialog{width:min(520px,calc(100vw - 32px));max-height:calc(100dvh - 40px);overflow:auto}.installer-dialog-heading{display:flex;justify-content:space-between;align-items:center;gap:12px;margin-bottom:16px}.installer-dialog-heading h2{margin:0}.installer-source label{display:block;margin-bottom:8px}.installer-source>div{display:flex;gap:8px}.installer-source input{flex:1;min-width:0;background:var(--color-bg-surface);border:1px solid var(--color-border-strong);border-radius:4px;padding:7px 10px;color:var(--color-text-primary)}.installer-error{color:var(--color-status-err);overflow-wrap:anywhere;margin-top:12px}.installer-plan{margin:16px 0;padding:14px;border:1px solid var(--color-border-subtle);border-radius:6px}.installer-plan strong{display:block;font-weight:500}.installer-plan strong span,.installer-plan code{color:var(--color-text-secondary)}.installer-hint{color:var(--color-text-secondary);margin:8px 0 14px}.installer-plan details{margin:12px 0}.installer-phase{display:flex;align-items:center;gap:8px;margin:12px 0}.installer-phase button{margin-left:auto}pre{white-space:pre-wrap;overflow-wrap:anywhere;font:12px/1.5 var(--font-mono);max-height:240px;overflow:auto}.installer-log{padding:12px;background:var(--color-terminal)}summary{cursor:pointer;color:var(--color-text-secondary)}.installer-skeleton{height:40px;margin-top:12px;background:var(--color-bg-hover);border-radius:4px}@media(max-width:600px){.installer-heading{align-items:flex-start;flex-direction:column}.installer-menu{left:0;right:auto}.installer-source>div{flex-wrap:wrap}.installer-source input{flex-basis:100%}}
</style>
