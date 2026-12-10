import type { ModuleManifest } from './types'

export type ModuleTab = 'Overlay' | 'View' | 'Actions' | 'Settings' | 'Console'

export function moduleTabs(module?: ModuleManifest): ModuleTab[] {
  if (!module) return []
  const tabs: ModuleTab[] = []
  if (module.overlay) tabs.push('Overlay')
  if (module.ui) tabs.push('View')
  if (module.actions.length) tabs.push('Actions')
  if (module.settings_schema.length || ['service', 'hybrid'].includes(module.type)) tabs.push('Settings')
  tabs.push('Console')
  return tabs
}
