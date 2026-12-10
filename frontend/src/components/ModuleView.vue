<script setup lang="ts">
import { computed, onScopeDispose, ref, useTemplateRef, watch } from 'vue'
import { PanelsTopLeft } from 'lucide-vue-next'
import { ModuleManager } from '../../bindings/changeme'
import type { ModuleManifest } from '../modules/types'

const props = defineProps<{ module: ModuleManifest; running: boolean }>()
const frame = useTemplateRef<HTMLIFrameElement>('frame')
const source = ref('')
const error = ref('')
const isStatic = computed(() => typeof props.module.ui === 'object' && props.module.ui?.type === 'static')
const active = computed(() => isStatic.value || props.module.type === 'utility' || props.running)
let timer: number | undefined
let generation = 0

async function check(turn: number) {
  try {
    const result = await ModuleManager.GetModuleView(props.module.id)
    if (turn !== generation) return
    if (result.ready) source.value = result.url
    else timer = window.setTimeout(() => { void check(turn) }, 1000)
  } catch (cause) {
    if (turn === generation) error.value = String(cause)
  }
}
function reload() {
  window.clearTimeout(timer)
  generation++
  source.value = ''
  error.value = ''
  if (active.value) void check(generation)
}
function applyTheme() {
  if (!frame.value?.contentWindow || !source.value) return
  const styles = getComputedStyle(document.documentElement)
  const variables: Record<string, string> = {}
  for (let index = 0; index < styles.length; index++) {
    const name = styles.item(index)
    if (name.startsWith('--color-') || name.startsWith('--font-')) variables[name] = styles.getPropertyValue(name)
  }
  frame.value.contentWindow.postMessage({ type: 'rune:theme', variables }, new URL(source.value).origin)
}
watch([() => props.module.id, () => JSON.stringify(props.module.ui), active], reload, { immediate: true })
onScopeDispose(() => { generation++; window.clearTimeout(timer) })
</script>

<template>
  <div class="module-view">
    <iframe v-if="source" ref="frame" :src="source" :title="module.name" :sandbox="isStatic ? 'allow-scripts allow-same-origin allow-forms allow-downloads' : undefined" class="module-frame" allow="clipboard-write" @load="applyTheme"></iframe>
    <div v-else class="empty-state">
      <PanelsTopLeft :size="24" :stroke-width="1.75" aria-hidden="true" />
      <p role="status">{{ error || (active ? 'Ожидание интерфейса модуля…' : 'Включите службу переключателем в шапке') }}</p>
      <button v-if="error" type="button" class="control" @click="reload">Повторить</button>
    </div>
  </div>
</template>
