<script setup>
import { computed } from "vue";
import { Promotion } from "@element-plus/icons-vue";

const draft = defineModel({ type: String, required: true });
const emit = defineEmits(["send"]);
const maxLength = 500;
const canSend = computed(() => draft.value.trim().length > 0);

function submit() {
  if (canSend.value) emit("send");
}

function handleKeydown(event) {
  if (
    event.key !== "Enter" ||
    (!event.ctrlKey && !event.metaKey) ||
    event.isComposing ||
    event.keyCode === 229
  ) return;

  event.preventDefault();
  submit();
}
</script>

<template>
  <form class="composer" aria-label="发送消息" @submit.prevent="submit">
    <el-input
      v-model="draft"
      class="composer-input"
      type="textarea"
      :maxlength="maxLength"
      :autosize="{ minRows: 1, maxRows: 5 }"
      aria-label="输入消息"
      aria-describedby="composer-shortcut-hint"
      placeholder="写一条消息…"
      @keydown="handleKeydown"
    />
    <div class="composer-actions">
      <div v-if="$slots.tools" class="composer-tools"><slot name="tools" /></div>
      <span id="composer-shortcut-hint" class="composer-hint">⌘ / Ctrl + Enter 发送</span>
      <span class="composer-count">{{ draft.length }}/{{ maxLength }}</span>
      <el-button
        type="primary"
        native-type="submit"
        class="composer-send"
        aria-keyshortcuts="Control+Enter Meta+Enter"
        :disabled="!canSend"
      >
        发送 <el-icon aria-hidden="true"><Promotion /></el-icon>
      </el-button>
    </div>
  </form>
</template>

<style scoped>
.composer {
  min-width: 0;
  width: 100%;
  border: 1px solid var(--talk-line);
  background: var(--talk-paper);
  border-radius: 16px;
  box-shadow: 0 4px 14px #22283a0b;
}
.composer:focus-within {
  border-color: var(--el-color-primary-light-5);
  box-shadow: 0 0 0 2px var(--el-color-primary-light-9);
}
.composer-input :deep(.el-textarea__inner) {
  padding: 12px 14px 8px;
  border-radius: 16px 16px 0 0;
  resize: none;
  background: transparent;
  box-shadow: none;
  color: var(--talk-ink);
  line-height: 1.55;
}
.composer-actions {
  min-height: 48px;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 4px 7px 6px 8px;
}
.composer-tools { margin-inline-end: auto; }
.composer-hint { margin-inline-start: auto; }
.composer-tools + .composer-hint { margin-inline-start: 0; }
.composer-hint, .composer-count { color: var(--talk-muted); font-size: 11px; white-space: nowrap; }
.composer-count { font-variant-numeric: tabular-nums; }
.composer-send { height: 36px; font-weight: 700; }
.composer-send .el-icon { margin-inline-start: 5px; }

@media (max-width: 760px) {
  .composer-input :deep(.el-textarea__inner) { font-size: 16px; padding: 10px 11px 4px; }
  .composer-actions { gap: 8px; padding-block: 0 4px; }
  .composer-hint { display: none; }
  .composer-send { height: 44px; border-radius: 10px; }
}
</style>
