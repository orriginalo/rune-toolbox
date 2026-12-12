type FieldBase = {
  key: string
  label: string
  description?: string
  category?: string
}

export type SettingsField = FieldBase & (
  | { type: 'text' | 'password'; default: string }
  | { type: 'number'; display?: 'slider'; min?: number; max?: number; step?: number; unit?: string; default: number }
  | { type: 'toggle'; default: boolean }
  | { type: 'list'; default: string[] }
  | { type: 'select'; display?: 'dropdown' | 'pills'; options: string[]; default: string }
  | { type: 'path'; mode: 'dir' | 'file'; default: string }
)

export type SettingValue = string | number | boolean | string[] | null
export type SettingsValues = Record<string, SettingValue>

export interface ModuleAction {
  id: string
  label: string
  description: string
  args: string[]
  style: 'primary' | 'secondary' | 'danger'
  confirm?: string
}

export interface ModuleManifest {
  id: string
  name: string
  short_name?: string
  description: string
  version: string
  icon: string
  banner?: string
  type: 'utility' | 'service' | 'hybrid' | 'widget'
  command: string
  default_args: string[]
  autostart: boolean
  overlay?: { entry?: string; fx?: string; width: number; height: number; pinnable: boolean; transparent: boolean; quick_toggle: boolean; quick_actions: string[] }
  ui: string | { type: 'static'; entry: string } | { type: 'url'; url: string; port_setting?: string } | null
  actions: ModuleAction[]
  settings_schema: SettingsField[]
}

export type Status = { state: 'idle' | 'ok' | 'warn' | 'err'; text: string }
export type Progress = { percent: number; message: string; running: boolean }
export type LogLevel = 'INFO' | 'WARN' | 'ERROR'
export type LogEntry = { time: string; level: LogLevel; message: string }

export interface ModuleState {
  actionRunning: boolean
  settings: SettingsValues
  status: Status
  running: boolean
  progress: Progress | null
  logs: LogEntry[]
}

export type ModuleEvent = {
  moduleID: string
  revision: number
  kind: string
  state?: ModuleState
  log?: LogEntry
  data?: unknown
  notification?: { level: string; title: string; body: string }
}
export type HubNotification = { id: number; moduleID: string; level: string; title: string; body: string }
