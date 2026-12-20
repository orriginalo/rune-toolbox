import type { ModuleManifest } from './types'

export type HubSection = 'updates' | 'overlay' | 'notifications' | 'development'

export type SettingsResult = {
  title: string
  category: string
  keywords: string
  target: string
} & ({ section: HubSection } | { moduleId: string })

const hubResults: SettingsResult[] = [
  { title: 'Проверить обновления', category: 'Обновления', keywords: 'версия скачать установить релиз update', section: 'updates', target: 'hub-update-status' },
  { title: 'Автоматическая проверка', category: 'Обновления', keywords: 'автопроверка обновления update', section: 'updates', target: 'auto-update-check' },
  { title: 'Скачивать автоматически', category: 'Обновления', keywords: 'автоскачивание автообновление загрузка update', section: 'updates', target: 'auto-update-download' },
  { title: 'Запускать Toolbox при входе в Windows', category: 'Управление и оверлей', keywords: 'автозапуск автозагрузка старт система трей startup autostart', section: 'overlay', target: 'hub-autostart' },
  { title: 'Горячая клавиша', category: 'Управление и оверлей', keywords: 'хоткей сочетание клавиш hotkey shortcut', section: 'overlay', target: 'overlay-hotkey' },
  { title: 'Открыть оверлей', category: 'Управление и оверлей', keywords: 'панель виджетов таймер заметки overlay hud', section: 'overlay', target: 'hub-open-overlay' },
  { title: 'Громкость звуков', category: 'Уведомления', keywords: 'звук volume', section: 'notifications', target: 'notice-volume' },
  { title: 'Без звука', category: 'Уведомления', keywords: 'заглушить выключить звук mute', section: 'notifications', target: 'notice-muted' },
  { title: 'Не беспокоить', category: 'Уведомления', keywords: 'тихий режим dnd', section: 'notifications', target: 'notice-dnd' },
  { title: 'Проверка уведомления', category: 'Уведомления', keywords: 'тест превью preview', section: 'notifications', target: 'notice-preview' },
  { title: 'Скопировать MODULE_SPEC.md', category: 'Разработка', keywords: 'спецификация спеки документация контракт API файл', section: 'development', target: 'hub-copy-spec' },
  { title: 'Автопрокрутка консоли', category: 'Разработка', keywords: 'журнал логи scroll', section: 'development', target: 'hub-autoscroll' },
]

export function settingsIndex(modules: ModuleManifest[], hotkey: string): SettingsResult[] {
  const results = hubResults.map(result => result.target === 'overlay-hotkey'
    ? { ...result, keywords: result.keywords + ' ' + hotkey }
    : result)
  for (const module of modules) {
    for (const field of module.settings_schema) {
      results.push({
        title: field.label,
        category: [module.name, field.category].filter(Boolean).join(' · '),
        keywords: [module.id, module.short_name, field.key, field.description].filter(Boolean).join(' '),
        moduleId: module.id,
        target: 'module-field-' + field.key,
      })
    }
    if (module.type === 'service' || module.type === 'hybrid') {
      results.push({
        title: 'Автозапуск модуля',
        category: module.name,
        keywords: [module.id, module.short_name, 'автозагрузка autostart startup'].filter(Boolean).join(' '),
        moduleId: module.id,
        target: 'module-autostart',
      })
    }
  }
  return results
}

function normalize(text: string) {
  return text.toLowerCase().replaceAll('ё', 'е').replace(/[^\p{L}\p{N}]+/gu, ' ').trim()
}

export function searchSettings(index: SettingsResult[], query: string) {
  const phrase = normalize(query)
  if (!phrase) return []
  const terms = phrase.split(' ')
  return index
    .map(result => {
      const title = normalize(result.title)
      const haystack = normalize([result.title, result.category, result.keywords].join(' '))
      const rank = terms.every(term => haystack.includes(term))
        ? Number(title === phrase) * 2 + Number(terms.every(term => title.includes(term)))
        : -1
      return { result, rank }
    })
    .filter(({ rank }) => rank >= 0)
    .sort((a, b) => b.rank - a.rank)
    .map(({ result }) => result)
}

export function revealSetting(id: string) {
  const element = document.getElementById(id)
  if (!element) return
  const row = element.closest<HTMLElement>('.setting-row') ?? element
  const target = element.matches(':disabled') ? row : element
  if (target.tabIndex < 0 && !target.hasAttribute('tabindex')) target.tabIndex = -1
  target.focus({ preventScroll: true })
  row.scrollIntoView({ block: 'center', inline: 'nearest' })
}
