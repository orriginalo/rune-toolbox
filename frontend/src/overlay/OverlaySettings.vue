<script setup lang="ts">
defineProps<{ embedded?: boolean }>()
import { onMounted, ref, watch } from "vue";
import { OverlayService } from "../../bindings/changeme";
import HubAutostart from '../components/HubAutostart.vue'
const emit=defineEmits<{ summary: [value:string] }>()
const hotkey = ref("Ctrl+Shift+R"),
  saved = ref(""),
  error = ref(""),
  busy = ref(false);
watch(saved,value=>{if(value)emit('summary',value)})
onMounted(async () => {
  try {
    const s = await OverlayService.Snapshot();
    hotkey.value = s.hotkey.replace("Super+", "Win+");
    saved.value = hotkey.value;
    error.value = s.hotkeyError;
  } catch (e) {
    error.value = String(e);
  }
});
async function save() {
  busy.value = true;
  error.value = "";
  try {
    await OverlayService.SetHotkey(hotkey.value);
    saved.value = hotkey.value;
  } catch (e) {
    error.value = String(e);
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <section class="overlay-settings">
    <h2 v-if="!embedded" class="section-label">Оверлей</h2>
    <div class="settings-list">
      <HubAutostart v-if="embedded" />
      <div class="setting-row">
        <div class="setting-copy">
          <label for="overlay-hotkey">Горячая клавиша</label>
          <p>Открыть или скрыть панель поверх приложений</p>
        </div>
        <form class="hotkey-field" @submit.prevent="save">
          <input
            id="overlay-hotkey"
            v-model="hotkey"
            class="field"
            spellcheck="false"
          /><button
            class="control"
            :disabled="busy || (hotkey === saved && !error)"
          >
            Сохранить
          </button>
        </form>
      </div>
      <div class="setting-row">
        <div class="setting-copy">
          <label>Панель виджетов</label>
          <p>Таймер, заметки и быстрые действия модулей</p>
        </div>
        <button id="hub-open-overlay" class="control" @click="OverlayService.Show()">
          Открыть оверлей
        </button>
      </div>
    </div>
    <p v-if="error" role="alert" class="field-error">{{ error }}</p>
  </section>
</template>
