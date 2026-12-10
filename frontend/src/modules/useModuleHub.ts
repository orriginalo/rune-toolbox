import { onMounted, onScopeDispose, reactive, ref } from 'vue'
import { Events } from '@wailsio/runtime'
import { ModuleManager } from '../../bindings/changeme'
import type { ModuleManifest, ModuleState, SettingsValues, ModuleAction, ModuleEvent, HubNotification } from './types'

export function useModuleHub() {
  const modules = ref<ModuleManifest[]>([])
  const states = reactive<Record<string, ModuleState>>({})
  const drafts = reactive<Record<string, SettingsValues>>({})
  const pending = reactive<Record<string, boolean>>({})
  const revisions = new Map<string, number>()
  const directory = ref('')
  const reloading = ref(false)
  const initialized = ref(false)
  const error = ref('')
  const issues = ref<string[]>([])
  const notifications = ref<HubNotification[]>([])
  let scanning = false
  let buffered: ModuleEvent[] = []

  function apply(event: ModuleEvent) {
    if (!states[event.moduleID]) return
    // A snapshot already includes state/log updates, but notifications remain discrete events.
    if (event.kind === 'notify' && event.notification && !notifications.value.some(({ id }) => id === event.revision)) {
      notifications.value.push({ ...event.notification, id: event.revision, moduleID: event.moduleID })
      if (notifications.value.length > 5) notifications.value.shift()
    }
    if (event.revision <= (revisions.get(event.moduleID) ?? 0)) return
    revisions.set(event.moduleID, event.revision)
    if (event.kind === 'state' && event.state) states[event.moduleID] = event.state
    if (event.kind === 'log' && event.log) {
      const logs = states[event.moduleID].logs
      logs.push(event.log)
      if (logs.length > 500) logs.shift()
    }
  }

  const unsubscribe = Events.On('module:event', ({ data }) => {
    const event = data as ModuleEvent
    if (scanning) buffered.push(event)
    else apply(event)
  })
  onScopeDispose(unsubscribe)

  async function reloadModules() {
    if (reloading.value) return
    reloading.value = true
    scanning = true
    error.value = ''
    try {
      const result = await ModuleManager.ScanModules()
      directory.value = result.directory
      issues.value = result.issues ?? []
      const ids = new Set((result.modules ?? []).map(({ manifest }) => manifest.id))
      for (const id of Object.keys(states)) {
        if (!ids.has(id)) { delete states[id]; delete drafts[id]; revisions.delete(id) }
      }
      notifications.value = notifications.value.filter(({ moduleID }) => ids.has(moduleID))
      modules.value = (result.modules ?? []).map(({ manifest }) => manifest as ModuleManifest)
      for (const snapshot of result.modules ?? []) {
        const id = snapshot.manifest.id
        const previous = states[id]?.settings
        const wasClean = !drafts[id] || JSON.stringify(drafts[id]) === JSON.stringify(previous)
        if (snapshot.revision >= (revisions.get(id) ?? 0)) {
          states[id] = snapshot.state as ModuleState
          revisions.set(id, snapshot.revision)
        }
        if (wasClean) drafts[id] = structuredClone(snapshot.state.settings) as SettingsValues
      }
    } catch (cause) {
      error.value = String(cause)
    } finally {
      scanning = false
      for (const event of buffered) apply(event)
      buffered = []
      reloading.value = false
      initialized.value = true
    }
  }

  async function perform(id: string, operation: () => Promise<unknown>) {
    if (pending[id]) return false
    pending[id] = true
    error.value = ''
    try {
      await operation()
      return true
    } catch (cause) {
      error.value = String(cause)
      return false
    } finally {
      pending[id] = false
    }
  }

  function runAction(module: ModuleManifest, action: ModuleAction) {
    return perform(module.id, () => ModuleManager.RunAction(module.id, action.id))
  }
  function toggleService(id: string, enabled: boolean) {
    return perform(id, () => enabled ? ModuleManager.StartService(id) : ModuleManager.StopService(id))
  }
  async function saveSettings(id: string, values: SettingsValues) {
    const config = JSON.parse(JSON.stringify(values)) as SettingsValues
    const saved = await perform(id, () => ModuleManager.SaveConfig(id, config))
    // Events also report restarts and state changes; update saved values on successful completion.
    if (saved) {
      states[id].settings = config
      drafts[id] = JSON.parse(JSON.stringify(config)) as SettingsValues
    }
    return saved
  }
  async function setAutostart(id: string, enabled: boolean) {
    const saved = await perform(id, () => ModuleManager.SetAutostart(id, enabled))
    const module = modules.value.find((module) => module.id === id)
    if (saved && module) module.autostart = enabled
    return saved
  }
  function clearLogs(id: string) {
    return perform(id, () => ModuleManager.ClearLogs(id))
  }

  onMounted(reloadModules)
  return {
    modules, states, drafts, pending, directory, reloading, initialized, error, issues, notifications,
    reloadModules, runAction, toggleService, saveSettings, setAutostart, clearLogs,
  }
}
