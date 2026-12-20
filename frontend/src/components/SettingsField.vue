<script setup lang="ts">
import { computed, ref, useId } from 'vue'
import { ChevronDown, Eye, EyeOff, FolderOpen } from 'lucide-vue-next'
import { openPathPicker } from '../desktop'
import type { SettingValue, SettingsField } from '../modules/types'
import ToggleSwitch from './ToggleSwitch.vue'

const props = defineProps<{ field: SettingsField }>()
const value = defineModel<SettingValue>({ required: true })
const id = useId()
const labelId = id + '-label'
const hint = computed(() => props.field.description ? id + '-hint' : undefined)
const reveal = ref(false)
const picking = ref(false)
const pathError = ref('')

async function browse() {
  pathError.value = ''

  picking.value = true
  try {
    const path = await openPathPicker(props.field.type === 'path' && props.field.mode === 'dir')
    if (path) value.value = path
  } catch {
    pathError.value = 'Не удалось открыть окно выбора. Можно ввести путь вручную.'
  } finally {
    picking.value = false
  }
}

function updateText(event: Event) {
  value.value = (event.target as HTMLInputElement | HTMLSelectElement).value
}

function updateNumber(event: Event) {
  const input = event.target as HTMLInputElement
  value.value = Number.isNaN(input.valueAsNumber) ? null : input.valueAsNumber
}


</script>

<template>
  <div :id="`module-field-${field.key}`" class="setting-row" tabindex="-1">
    <div class="setting-copy">
      <label :id="labelId" :for="field.type === 'select' && field.display === 'pills' ? undefined : id">{{ field.label }}</label>
      <p v-if="field.description" :id="hint">{{ field.description }}</p>
    </div>

    <ToggleSwitch v-if="field.type === 'toggle'" :id="id" :model-value="Boolean(value)" :labelledby="labelId" :describedby="hint" @update:model-value="value = $event" />

    <div v-else-if="field.type === 'select' && field.display === 'pills'" class="choice-pills" role="radiogroup" :aria-labelledby="labelId" :aria-describedby="hint">
      <label v-for="(option, index) in field.options" :key="option" class="choice-pill">
        <input :id="id + '-' + index" class="a11y-only" type="radio" :name="id" :value="option" :checked="value === option" @change="value = option" />
        <span>{{ option }}</span>
      </label>
    </div>

    <div v-else-if="field.type === 'select'" class="select-field">
      <select :id="id" :value="value" class="field" :aria-describedby="hint" @change="updateText">
        <option v-for="option in field.options" :key="option" :value="option">{{ option }}</option>
      </select>
      <ChevronDown :size="16" :stroke-width="1.75" aria-hidden="true" />
    </div>

    <div v-else-if="field.type === 'path'" class="path-setting">
      <div class="path-field">
        <input :id="id" :value="value ?? ''" class="field font-mono" type="text" spellcheck="false" :aria-describedby="pathError ? [hint, id + '-error'].filter(Boolean).join(' ') : hint" @input="updateText" />
        <button type="button" class="control icon-button" :title="field.mode === 'dir' ? 'Выбрать папку' : 'Выбрать файл'" :aria-label="'Выбрать путь — ' + field.label" :disabled="picking" @click="browse">
          <FolderOpen :size="16" :stroke-width="1.75" aria-hidden="true" />
        </button>
      </div>
      <p v-if="pathError" :id="id + '-error'" role="status" class="field-error">{{ pathError }}</p>
    </div>

    <div v-else-if="field.type === 'password'" class="password-field">
      <input :id="id" :value="value ?? ''" class="field" :type="reveal ? 'text' : 'password'" autocomplete="off" spellcheck="false" :aria-describedby="hint" @input="updateText" />
      <button type="button" class="password-button" :title="reveal ? 'Скрыть значение' : 'Показать значение'" :aria-label="reveal ? 'Скрыть значение' : 'Показать значение'" @click="reveal = !reveal">
        <EyeOff v-if="reveal" :size="16" :stroke-width="1.75" aria-hidden="true" />
        <Eye v-else :size="16" :stroke-width="1.75" aria-hidden="true" />
      </button>
    </div>

    <textarea v-else-if="field.type === 'list'" :id="id" :value="Array.isArray(value) ? value.join('\n') : ''" class="field list-field" rows="3" :aria-describedby="hint" @input="value = ($event.target as HTMLTextAreaElement).value.split('\n')"></textarea>
    <div v-else-if="field.type === 'number' && field.display === 'slider'" class="slider-field">
      <input :id="id" :value="value" type="range" class="range-input" :min="field.min" :max="field.max" :step="field.step ?? 1" :aria-describedby="hint" :aria-valuetext="field.unit ? value + ' ' + field.unit : undefined" @input="updateNumber" />
      <input :value="value" type="number" class="field slider-number" :min="field.min" :max="field.max" :step="field.step ?? 1" required :aria-label="field.label + ' — точное значение'" :aria-describedby="hint" @input="updateNumber" />
      <span v-if="field.unit" class="slider-unit" aria-hidden="true">{{ field.unit }}</span>
    </div>
    <input v-else-if="field.type === 'number'" :id="id" :value="value ?? ''" class="field number-field" type="number" :min="field.min" :max="field.max" :step="field.step ?? 'any'" required :aria-describedby="hint" @input="updateNumber" />
    <input v-else :id="id" :value="value ?? ''" class="field" type="text" :aria-describedby="hint" @input="updateText" />
  </div>
</template>
