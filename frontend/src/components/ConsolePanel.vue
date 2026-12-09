<script setup lang="ts">
import { ref, watch, useTemplateRef } from 'vue'
import { Copy, Trash2 } from 'lucide-vue-next'
import { copyText } from '../desktop'
import type { LogEntry } from '../modules/types'

const props = defineProps<{ logs: LogEntry[] }>()
const emit = defineEmits<{ clear: [] }>()
const autoScroll = defineModel<boolean>({ required: true })
const output = useTemplateRef<HTMLDivElement>('output')
const feedback = ref('')

watch(
  [() => props.logs.at(-1), autoScroll, output],
  () => {
    if (autoScroll.value && output.value) output.value.scrollTop = output.value.scrollHeight
  },
  { flush: 'post' },
)

async function copy() {
  try {
    await copyText(props.logs.map(({ time, level, message }) => [time, level, message].join('  ')).join('\n'))
    feedback.value = 'Журнал скопирован'
  } catch {
    feedback.value = 'Не удалось скопировать журнал'
  }
}

function clear() {
  emit('clear')
  feedback.value = 'Журнал очищен'
}
</script>

<template>
  <section class="console" aria-label="Журнал модуля">
    <header class="console-toolbar">
      <span class="section-label">Вывод модуля</span>
      <div class="console-controls">
        <button type="button" class="control control-compact" :disabled="!logs.length" @click="clear">
          <Trash2 :size="14" :stroke-width="1.75" aria-hidden="true" /> Clear
        </button>
        <button type="button" class="control control-compact" :disabled="!logs.length" @click="copy">
          <Copy :size="14" :stroke-width="1.75" aria-hidden="true" /> Copy
        </button>
        <label class="auto-scroll"><input v-model="autoScroll" type="checkbox" /> Auto-scroll</label>
      </div>
    </header>
    <div ref="output" class="console-output" role="log" tabindex="0" aria-label="Строки журнала">
      <p v-if="!logs.length" class="text-text-secondary">Журнал пуст</p>
      <p v-for="({ time, level, message }, index) in logs" :key="index" class="log-line">
        <time>{{ time }}</time>
        <span class="log-level" :data-level="level">{{ level }}</span>
        <span>{{ message }}</span>
      </p>
    </div>
    <footer class="console-footer">
      <span>{{ logs.length }} <span aria-hidden="true">стр.</span><span class="a11y-only"> — количество строк</span></span>
      <span role="status">{{ feedback }}</span>
    </footer>
  </section>
</template>
