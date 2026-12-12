import { onMounted, onScopeDispose, ref } from 'vue'
import { Events } from '@wailsio/runtime'
import { NotificationCenter } from '../../bindings/changeme'
export interface Notice { id:string; moduleId:string; moduleName:string; icon:string; title:string; body:string; level:string; progress:number|null; createdAt:number; updatedAt:number; expiresAt:number }
export interface NoticeSettings { volume:number; muted:boolean; dnd:boolean }
export function useNotifications(){
  const state=ref<{settings:NoticeSettings;items:Notice[]}>({settings:{volume:.35,muted:false,dnd:false},items:[]})
  const ready=ref(false),saving=ref(false),error=ref('');let revision=0,alive=true
  const off=Events.On('notifications:state',({data})=>{revision++;state.value=data;ready.value=true})
  onMounted(async()=>{const start=revision;try{const result=await NotificationCenter.Snapshot();if(alive&&revision===start){state.value={settings:result.settings,items:result.items??[]};ready.value=true}}catch(e){if(alive)error.value=String(e)}})
  onScopeDispose(()=>{alive=false;off()})
  async function save(patch:Partial<NoticeSettings>){if(saving.value||!ready.value)return;saving.value=true;error.value='';try{await NotificationCenter.SaveSettings({...state.value.settings,...patch});const start=revision;const result=await NotificationCenter.Snapshot();if(alive&&revision===start)state.value={settings:result.settings,items:result.items??[]}}catch(e){if(alive)error.value=String(e)}finally{saving.value=false}}
  async function dismiss(id:string){try{await NotificationCenter.Dismiss(id)}catch(e){error.value=String(e)}}
  return{state,ready,saving,error,save,dismiss}
}
