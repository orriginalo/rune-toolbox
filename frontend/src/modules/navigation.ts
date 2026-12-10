import type { ModuleManifest } from './types'

export type ModuleTab = 'View' | 'Actions' | 'Settings' | 'Console'

export function moduleTabs(module?: ModuleManifest): ModuleTab[] {
  if (!module) return []
  const tabs: ModuleTab[] = []
  if (module.ui) tabs.push('View')
  if (module.actions.length) tabs.push('Actions')
  if (module.settings_schema.length || module.type !== 'utility') tabs.push('Settings')
  tabs.push('Console')
  return tabs
}
