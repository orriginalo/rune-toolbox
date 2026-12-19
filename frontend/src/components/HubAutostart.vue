<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ModuleManager } from '../../bindings/changeme'
import ToggleSwitch from './ToggleSwitch.vue'

const enabled = ref(false)
const loaded = ref(false)
const saving = ref(false)
const error = ref('')

onMounted(async () => {
  try {
    enabled.value = await ModuleManager.GetHubAutostart()
    loaded.value = true
  } catch (cause) {
    error.value = String(cause)
  }
})

async function save(value: boolean) {
  if (saving.value) return
  saving.value = true
  error.value = ''
  try {
    await ModuleManager.SetHubAutostart(value)
    enabled.value = value
  } catch (cause) {
    error.value = String(cause)
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div class="setting-row">
    <div class="setting-copy">
      <label for="hub-autostart">Запускать Toolbox при входе в Windows</label>
      <p>Открывать в системном трее</p>
      <p v-if="error" class="field-error" role="alert">{{ error }}</p>
    </div>
    <ToggleSwitch id="hub-autostart" :model-value="enabled" :disabled="!loaded || saving" @update:model-value="save" />
  </div>
</template>
