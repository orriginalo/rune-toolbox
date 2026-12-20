<script setup lang="ts">
import { computed, nextTick, onMounted, onScopeDispose, ref } from 'vue'
import { ArrowLeft, ArrowRight, Bell, Code2, Layers, RefreshCw, Search, Settings, X } from 'lucide-vue-next'
import HubInstaller from './ModuleInstaller.vue'
import UpdateSettings from './UpdateSettings.vue'
import OverlaySettings from '../overlay/OverlaySettings.vue'
import NotificationSettings from '../notifications/NotificationSettings.vue'
import ModuleDocumentation from './ModuleDocumentation.vue'
import ToggleSwitch from './ToggleSwitch.vue'
import type { ModuleManifest } from '../modules/types'
import { revealSetting, searchSettings, settingsIndex, type HubSection, type SettingsResult } from '../modules/settingsSearch'
import metadata from '../../package.json'
const autoScroll=defineModel<boolean>({required:true})
const query = defineModel<string>('query', { required: true })
const props = defineProps<{ modules: ModuleManifest[] }>()
const emit = defineEmits<{ installed: []; moduleSetting: [moduleId: string, target: string] }>()
const sections=[
 {id:'updates',title:'Обновления',icon:RefreshCw},
 {id:'overlay',title:'Управление и оверлей',icon:Layers},
 {id:'notifications',title:'Уведомления',icon:Bell},
 {id:'development',title:'Разработка',icon:Code2},
] as const
type Section = HubSection
const active=ref<Section|null>(null)
const current=computed(()=>sections.find(item=>item.id===active.value))
const update=ref<{current:string;latest:string;phase:string;autoCheck:boolean;error:string}>()
const hotkey=ref('')
const notice=ref<{volume:number;muted:boolean;dnd:boolean}>()
const descriptions=computed(()=>{
 const u=update.value,n=notice.value
 let updates=`v${u?.current??metadata.version} · Загрузка статуса…`
 if(u){
  const status=u.error?'Ошибка проверки':u.phase==='ready'?`Готова версия ${u.latest}`:u.phase==='available'?`Доступна версия ${u.latest}`:u.phase==='checking'?'Проверка…':u.phase==='downloading'?'Скачивание…':u.phase==='verifying'?'Проверка подписи…':`Автопроверка ${u.autoCheck?'вкл.':'выкл.'}`
  updates=`v${u.current} · ${status}`
 }
 return {updates,overlay:hotkey.value?`Оверлей: ${hotkey.value}`:'Загрузка горячей клавиши…',notifications:n?(n.dnd?'Не беспокоить':n.muted?'Без звука':`Громкость ${Math.round(n.volume*100)}%`):'Загрузка настроек звука…',development:'MODULE_SPEC.md и инструменты разработчика'}
})
const searchInput = ref<HTMLInputElement>()
const searching = computed(() => query.value.trim().length > 0)
const index = computed(() => settingsIndex(props.modules, hotkey.value))
const results = computed(() => searchSettings(index.value, query.value))

async function openResult(result?: SettingsResult) {
 if (!result) return
 if ('moduleId' in result) {
  emit('moduleSetting', result.moduleId, result.target)
  return
 }
 await open(result.section)
 revealSetting(result.target)
}

function clearSearch() {
 query.value = ''
 searchInput.value?.focus()
}

async function open(id:Section|null){
 const previous=active.value
 active.value=id
 await nextTick()
 const target = !id && searching.value ? searchInput.value : document.getElementById(id ? 'hub-settings-heading' : `settings-tile-${previous}`)
 target?.focus({ preventScroll: true })
 document.getElementById('hub-settings-scroll')?.scrollTo({top:0})
}
function escape(event:KeyboardEvent){
 if(event.key!=='Escape'||event.defaultPrevented||(!active.value&&!searching.value)||document.querySelector('dialog[open], [role="menu"]'))return
 event.preventDefault()
 if (active.value) void open(null)
 else clearSearch()
}
onMounted(()=>document.addEventListener('keydown',escape))
onScopeDispose(()=>document.removeEventListener('keydown',escape))
</script>
<template>
 <header class="hub-settings-header">
  <div class="hub-settings-heading">
   <button v-if="active" type="button" class="settings-back" @click="open(null)"><ArrowLeft :size="14" aria-hidden="true"/>Настройки</button>
   <div class="hub-settings-title"><component :is="current?.icon??Settings" :size="21" :stroke-width="1.75" aria-hidden="true"/><div><h1 id="hub-settings-heading" tabindex="-1">{{current?.title??'Настройки'}}</h1><p v-if="!active">Параметры Rune Toolbox</p></div></div>
  </div>
  <div id="hub-install-action" class="hub-install-action"></div>
 </header>
 <div id="hub-settings-scroll" class="workspace-scroll">
  <div class="hub-settings-content">
   <HubInstaller button-target="#hub-install-action" @installed="$emit('installed')"/>
   <form v-if="!active" class="settings-search" role="search" aria-label="Поиск по настройкам" @submit.prevent="openResult(results[0])">
    <Search :size="17" aria-hidden="true" />
    <input ref="searchInput" v-model="query" type="search" aria-label="Поиск по настройкам" placeholder="Поиск по настройкам" autocomplete="off" />
    <button v-if="query" type="button" class="control icon-button" aria-label="Очистить поиск" @click="clearSearch"><X :size="15" aria-hidden="true" /></button>
   </form>
   <div v-if="!active && searching" aria-label="Результаты поиска">
    <ul v-if="results.length" class="settings-results">
     <li v-for="result in results" :key="('moduleId' in result ? result.moduleId : result.section) + ':' + result.target">
      <button type="button" class="settings-result" @click="openResult(result)">
       <span><strong>{{ result.title }}</strong><small>{{ result.category }}</small></span>
       <ArrowRight :size="16" aria-hidden="true" />
      </button>
     </li>
    </ul>
    <p v-else class="settings-search-empty" role="status">Ничего не найдено</p>
   </div>
   <Transition name="settings-page"><div v-show="!active && !searching" class="settings-grid" aria-label="Разделы настроек">
    <button v-for="item in sections" :id="'settings-tile-'+item.id" :key="item.id" type="button" class="settings-tile" @click="open(item.id)">
     <component :is="item.icon" class="settings-tile-icon" :size="20" :stroke-width="1.75" aria-hidden="true"/>
     <span class="settings-tile-copy"><strong>{{item.title}}</strong><span :class="{'settings-status-error':item.id==='updates'&&update?.error}">{{descriptions[item.id]}}</span></span>
     <ArrowRight class="settings-tile-arrow" :size="16" :stroke-width="1.75" aria-hidden="true"/>
    </button>
   </div></Transition>
   <Transition name="settings-page"><div v-show="active==='updates'" class="settings-panel"><UpdateSettings embedded @summary="update=$event"/></div></Transition>
   <Transition name="settings-page"><div v-show="active==='overlay'" class="settings-panel"><OverlaySettings embedded @summary="hotkey=$event"/></div></Transition>
   <Transition name="settings-page"><div v-show="active==='notifications'" class="settings-panel"><NotificationSettings embedded @summary="notice=$event"/></div></Transition>
   <Transition name="settings-page"><div v-show="active==='development'" class="settings-panel"><ModuleDocumentation embedded/><div class="setting-row settings-console"><div class="setting-copy"><label for="hub-autoscroll">Автопрокрутка консоли</label><p id="hub-autoscroll-hint">Показывать последние строки журнала</p></div><ToggleSwitch id="hub-autoscroll" v-model="autoScroll" describedby="hub-autoscroll-hint"/></div></div></Transition>
  </div>
 </div>
</template>
<style scoped>
.hub-settings-header{flex:none;display:flex;align-items:center;justify-content:space-between;gap:16px;padding:22px 24px 18px;border-bottom:1px solid var(--color-border-subtle)}
.hub-settings-heading{min-width:0}.hub-settings-title{display:flex;align-items:center;gap:12px}.hub-settings-title>svg{flex:none;color:var(--color-text-secondary)}.hub-settings-title h1{margin:0;font-size:18px;font-weight:600;line-height:1.35;outline:none}.hub-settings-title p{margin:5px 0 0;color:var(--color-text-secondary);font-size:12px}.hub-settings-title h1:focus-visible{outline:1px solid var(--color-accent);outline-offset:4px}
.settings-back{display:flex;align-items:center;gap:6px;margin:0 0 12px;padding:0;border:0;background:transparent;color:var(--color-text-secondary);font:inherit;font-size:12px;cursor:pointer}.settings-back:hover{color:var(--color-text-primary)}.settings-back:focus-visible{outline:1px solid var(--color-accent);outline-offset:4px}.hub-install-action{flex:none}
.hub-settings-content{max-width:1008px;margin:0 auto;padding:22px 24px 24px}.settings-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:14px;max-width:960px}.settings-tile{display:flex;align-items:center;gap:14px;min-width:0;min-height:110px;padding:20px;text-align:left;border:1px solid var(--color-border-subtle);border-radius:6px;background:var(--color-bg-surface);color:var(--color-text-primary);font:inherit;cursor:pointer;transition:background 140ms,border-color 140ms}.settings-tile:hover{background:var(--color-bg-hover);border-color:var(--color-border-strong)}.settings-tile:focus-visible{outline:2px solid var(--color-accent);outline-offset:3px}.settings-tile-icon{flex:none;color:var(--color-text-secondary)}.settings-tile-copy{display:grid;gap:6px;min-width:0;flex:1}.settings-tile-copy strong{font-size:14px;font-weight:500}.settings-tile-copy>span{font-size:12px;line-height:1.45;color:var(--color-text-secondary);overflow-wrap:anywhere}.settings-tile-copy>.settings-status-error{color:var(--color-status-err)}.settings-tile-arrow{flex:none;color:var(--color-text-muted)}
.settings-panel{border:1px solid var(--color-border-subtle);border-radius:6px;background:var(--color-bg-surface);padding:4px 16px}.settings-panel :deep(.update-settings),.settings-panel :deep(.notification-settings),.settings-panel :deep(.module-documentation){margin:0}.settings-panel :deep(.settings-list){border:0;background:transparent;border-radius:0;margin:0}.settings-panel :deep(.setting-row){padding-inline:0}.settings-panel :deep(.update-overview){padding:14px 0}.settings-panel :deep(.field-error),.settings-panel :deep(.copy-hint){margin-bottom:12px}.settings-console{padding-inline:0;border-top:1px solid var(--color-border-subtle)}
.settings-page-enter-active{transition:opacity 160ms ease,transform 160ms ease}.settings-page-enter-from{opacity:0;transform:translateY(5px)}.settings-page-leave-active{display:none}
@media(max-width:900px){.settings-grid{grid-template-columns:minmax(0,1fr)}.settings-tile{min-height:94px;padding:16px}}
@media(max-width:800px){.hub-settings-header{padding:18px 16px;flex-wrap:wrap}.hub-settings-content{padding:18px 16px 24px}}
@media(prefers-reduced-motion:reduce){.settings-page-enter-active,.settings-tile{transition:none}.settings-page-enter-from{transform:none}}
.settings-search {
  display: flex;
  align-items: center;
  gap: 10px;
  min-height: 40px;
  margin-bottom: 14px;
  padding: 0 7px 0 12px;
  border: 1px solid var(--color-border-subtle);
  border-radius: 6px;
  background: var(--color-bg-surface);
  color: var(--color-text-secondary);
}
.settings-search:focus-within { border-color: var(--color-accent); }
.settings-search input {
  flex: 1;
  min-width: 0;
  min-height: 38px;
  appearance: none;
  margin: 0;
  padding: 0;
  border: 0;
  background: transparent;
  outline: none;
  color: var(--color-text-primary);
}
.settings-search input::-webkit-search-cancel-button { display: none; }
.settings-search input::placeholder { color: var(--color-text-secondary); }
.settings-results {
  margin: 0;
  padding: 0;
  list-style: none;
  border: 1px solid var(--color-border-subtle);
  border-radius: 6px;
  background: var(--color-bg-surface);
}
.settings-results li + li { border-top: 1px solid var(--color-border-subtle); }
.settings-result {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  width: 100%;
  padding: 10px 12px;
  appearance: none;
  border: 0;
  border-radius: 0;
  background: transparent;
  text-align: left;
  cursor: pointer;
}
.settings-result:hover, .settings-result:focus-visible { background: var(--color-bg-hover); }
.settings-result:focus-visible { outline: 1px solid var(--color-accent); outline-offset: -1px; }
.settings-result strong, .settings-result small { display: block; overflow-wrap: anywhere; }
.settings-result strong { font-weight: 500; }
.settings-result small, .settings-result > svg, .settings-search-empty { color: var(--color-text-secondary); }
.settings-result > svg { flex: none; }
.settings-search-empty { padding: 12px 0; }
</style>
