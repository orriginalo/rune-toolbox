<script setup lang="ts">
import { ref } from 'vue'
import { ArchiveRestore, Download, ScanLine, TriangleAlert } from 'lucide-vue-next'
import type { ModuleAction, ModuleManifest, Progress } from '../modules/types'
import ModalDialog from './ModalDialog.vue'

defineProps<{ module: ModuleManifest; progress: Progress | null; busy?: boolean }>()
const emit = defineEmits<{ run: [action: ModuleAction] }>()
const pending = ref<ModuleAction | null>(null)
const actionIcons = { primary: Download, secondary: ScanLine, danger: ArchiveRestore }

function requestAction(action: ModuleAction) {
  if (action.confirm) pending.value = action
  else emit('run', action)
}

function confirm() {
  const action = pending.value
  pending.value = null
  if (action) emit('run', action)
}
</script>

<template>
  <div class="actions-page">
    <section aria-labelledby="available-actions">
      <h2 id="available-actions" class="section-label">Действия модуля</h2>
      <div class="action-list">
        <div v-for="action in module.actions" :key="action.id" class="action-row">
          <component :is="actionIcons[action.style]" :size="18" :stroke-width="1.75" aria-hidden="true" class="action-icon" :data-danger="action.style === 'danger'" />
          <div class="action-info">
            <h3>{{ action.label }}</h3>
            <p>{{ action.description }}</p>
          </div>
          <button type="button" class="control action-button" :class="'control-' + action.style" :disabled="busy" :aria-label="action.label" @click="requestAction(action)">
            {{ action.style === 'primary' ? 'Запустить' : action.style === 'secondary' ? 'Проверить' : 'Восстановить' }}
          </button>
        </div>
      </div>
    </section>

    <section v-if="progress" class="activity" aria-label="Ход выполнения">
      <div class="progress-title">
        <span id="progress-message" role="status">{{ progress.message }}</span>
        <span class="font-mono text-text-secondary">{{ progress.percent }}%</span>
      </div>
      <div class="progress-track" :data-running="progress.running" role="progressbar" aria-labelledby="progress-message" :aria-valuenow="progress.percent">
        <span :style="{ transform: 'scaleX(' + progress.percent / 100 + ')' }"></span>
      </div>
    </section>
    <ModalDialog v-if="pending" :title="pending.label" :description="pending.confirm" @close="pending = null">
      <div class="modal-actions">
        <button type="button" class="control" autofocus @click="pending = null">Отмена</button>
        <button type="button" class="control control-danger" @click="confirm">
          <TriangleAlert :size="16" :stroke-width="1.75" aria-hidden="true" />
          Восстановить
        </button>
      </div>
    </ModalDialog>
  </div>
</template>
