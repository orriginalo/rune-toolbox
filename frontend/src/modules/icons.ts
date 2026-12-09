import { defineAsyncComponent, type Component } from 'vue'
import { Bot, HardDrive, LayoutGrid } from 'lucide-vue-next'

const cache: Record<string, Component> = { bot: Bot, 'hard-drive': HardDrive, 'layout-grid': LayoutGrid }
export function moduleIcon(name: string): Component {
  if (!cache[name]) {
    const componentName = name.split('-').map((part) => part.charAt(0).toUpperCase() + part.slice(1)).join('')
    cache[name] = defineAsyncComponent(async () => {
      const { icons } = await import('./iconRegistry')
      return icons[componentName as keyof typeof icons] ?? LayoutGrid
    })
  }
  return cache[name]
}
