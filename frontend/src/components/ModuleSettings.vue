<script setup lang="ts">
import { computed, ref } from 'vue'
import type { SettingsField as Field, SettingsValues, SettingValue } from '../modules/types'
import SettingsField from './SettingsField.vue'

const props = defineProps<{ fields: Field[]; saved: SettingsValues; save: () => Promise<boolean>; busy?: boolean }>()
const draft = defineModel<SettingsValues>({ required: true })

const dirty = computed(() => props.fields.some((field) => JSON.stringify(draft.value[field.key]) !== JSON.stringify(props.saved[field.key])))
const saved = ref(false)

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
  <form v-if="fields.length" class="settings-form" @submit.prevent="save">
    <h2 class="section-label">Настройки модуля</h2>
    <fieldset class="settings-list settings-fields" :disabled="busy">
      <SettingsField v-for="field in fields" :key="field.key" :field="field" :model-value="draft[field.key]" @update:model-value="update(field.key, $event)" />
    </fieldset>
    <div class="settings-footer">
      <span class="text-text-secondary" role="status">{{ saved && !dirty ? 'Настройки сохранены' : '' }}</span>
      <button v-if="dirty" type="button" class="control" @click="reset">Отменить изменения</button>
      <button type="submit" class="control control-primary" :disabled="!dirty || busy">Сохранить настройки</button>
    </div>
  </form>
  <p v-else class="text-text-secondary">У этого модуля нет настроек</p>
</template>
