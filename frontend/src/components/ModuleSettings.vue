<script setup lang="ts">
import { computed, ref } from 'vue'
import type { SettingsField as Field, SettingsValues, SettingValue } from '../modules/types'
import SettingsField from './SettingsField.vue'
import ToggleSwitch from './ToggleSwitch.vue'

const props = defineProps<{ fields: Field[]; saved: SettingsValues; save: () => Promise<boolean>; busy?: boolean; canAutostart?: boolean; autostart?: boolean; setAutostart?: (enabled: boolean) => Promise<boolean> }>()
const draft = defineModel<SettingsValues>({ required: true })

const dirty = computed(() => props.fields.some((field) => JSON.stringify(draft.value[field.key]) !== JSON.stringify(props.saved[field.key])))
const saved = ref(false)
const groups = computed(() => {
  const result = new Map<string, Field[]>()
  for (const field of props.fields) {
    const category = field.category?.trim() || ''
    const fields = result.get(category) ?? []
    fields.push(field)
    result.set(category, fields)
  }
  const categorized = [...result.keys()].some(Boolean)
  return [...result].map(([category, fields]) => ({
    category,
    title: category || (categorized ? 'Основное' : 'Настройки модуля'),
    fields,
  }))
})

function update(key: string, value: SettingValue) {
  saved.value = false
  draft.value = { ...draft.value, [key]: value }
}

async function save() {
  saved.value = await props.save()
}

function reset() {
  draft.value = JSON.parse(JSON.stringify(props.saved)) as SettingsValues
  saved.value = false
}
</script>

<template>
  <div class="module-settings">
    <section v-if="canAutostart" class="settings-group">
      <h2 class="section-label">Запуск</h2>
      <fieldset class="settings-list settings-fields" aria-label="Запуск" :disabled="busy">
        <div class="setting-row">
          <div class="setting-copy">
            <label id="module-autostart-label" for="module-autostart">Автозапуск модуля</label>
            <p id="module-autostart-hint">При запуске Toolbox. Сохраняется сразу</p>
          </div>
          <ToggleSwitch id="module-autostart" :model-value="Boolean(autostart)" labelledby="module-autostart-label" describedby="module-autostart-hint" @update:model-value="setAutostart?.($event)" />
        </div>
      </fieldset>
    </section>
    <form v-if="fields.length" class="settings-form" @submit.prevent="save">
      <section v-for="group in groups" :key="group.category" class="settings-group">
        <h2 class="section-label">{{ group.title }}</h2>
        <fieldset class="settings-list settings-fields" :aria-label="group.title" :disabled="busy">
          <SettingsField v-for="field in group.fields" :key="field.key" :field="field" :model-value="draft[field.key]" @update:model-value="update(field.key, $event)" />
        </fieldset>
      </section>
      <div v-if="dirty" class="settings-footer">
        <span class="text-text-secondary" role="status">Есть несохранённые изменения</span>
        <button type="button" class="control" :disabled="busy" @click="reset">Отменить изменения</button>
        <button type="submit" class="control control-primary" :disabled="!dirty || busy">Сохранить настройки</button>
      </div>
      <p v-if="saved && !dirty" class="settings-saved" role="status">Настройки сохранены</p>
    </form>
    <p v-else-if="!canAutostart" class="text-text-secondary">У этого модуля нет настроек</p>
  </div>
</template>
