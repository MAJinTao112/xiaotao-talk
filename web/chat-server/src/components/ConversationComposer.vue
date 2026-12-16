<script setup>
import { computed, ref } from "vue";
import { Document, Paperclip, Picture, Promotion } from "@element-plus/icons-vue";

const draft = defineModel({ type: String, required: true });
defineProps({
  attachmentBusy: { type: Boolean, default: false },
});
const emit = defineEmits(["send", "attach"]);
const attachmentsOpen = ref(false);
const attachButton = ref(null);
const firstAttachmentOption = ref(null);
const maxLength = 500;
const canSend = computed(() => draft.value.trim().length > 0);

function closeAttachments() {
  attachmentsOpen.value = false;
  attachButton.value?.focus();
}

function chooseAttachment(kind) {
  closeAttachments();
  emit("attach", kind);
}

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
    <div class="composer-box">
      <el-popover
        v-model:visible="attachmentsOpen"
        trigger="click"
        role="dialog"
        title="添加附件"
        placement="top-start"
        :width="168"
        :show-arrow="false"
        popper-class="composer-attachment-popover"
        @after-enter="firstAttachmentOption?.focus()"
      >
        <template #reference>
          <button
            ref="attachButton"
            type="button"
            class="composer-attach"
            :aria-expanded="attachmentsOpen"
            :aria-label="attachmentBusy ? '附件上传中' : '添加附件'"
            :disabled="attachmentBusy"
          >
            <el-icon aria-hidden="true"><Paperclip /></el-icon>
          </button>
        </template>
        <div @keydown.esc.stop.prevent="closeAttachments">
          <button ref="firstAttachmentOption" class="attachment-option" type="button" @click="chooseAttachment('image')">
            <el-icon aria-hidden="true"><Picture /></el-icon>发送图片
          </button>
          <button class="attachment-option" type="button" @click="chooseAttachment('file')">
            <el-icon aria-hidden="true"><Document /></el-icon>发送文件
          </button>
        </div>
      </el-popover>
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
    <div class="composer-help">
      <span v-if="attachmentBusy" role="status">正在上传附件…</span>
      <span id="composer-shortcut-hint" class="composer-hint">⌘ / Ctrl + Enter 发送</span>
      <span class="composer-count">{{ draft.length }}/{{ maxLength }}</span>
    </div>
  </form>
</template>

<style scoped>
.composer-box {
  display: flex;
  align-items: flex-end;
  gap: 8px;
  padding: 5px;
  border: 1px solid var(--talk-line);
  background: var(--talk-surface, var(--talk-paper));
  border-radius: 15px;
}
.composer-box:focus-within {
  border-color: var(--el-color-primary-light-5);
  box-shadow: 0 0 0 2px var(--el-color-primary-light-9);
}
.composer-input { flex: 1; min-width: 0; }
.composer-input :deep(.el-textarea__inner) {
  min-height: 44px !important; /* Element Plus writes min-height inline when autosizing. */
  padding: 10px 0;
  resize: none;
  background: transparent;
  box-shadow: none;
  color: var(--talk-ink);
  line-height: 1.55;
}
.composer-help {
  min-height: 18px;
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 10px;
  padding: 4px 2px 0;
  color: var(--talk-muted);
  font-size: 11px;
}
.composer-help [role="status"] { margin-inline-end: auto; }
.composer-hint, .composer-count { white-space: nowrap; }
.composer-count { font-variant-numeric: tabular-nums; }
.composer-attach, .composer-send { flex: none; height: 44px; border-radius: 10px; }
.composer-attach {
  display: grid;
  place-items: center;
  width: 44px;
  border: 0;
  background: transparent;
  color: var(--talk-accent-ink);
  font-size: 20px;
  cursor: pointer;
}
.composer-attach:hover:not(:disabled), .composer-attach[aria-expanded="true"] { background: var(--talk-peach); }
.composer-attach:disabled { opacity: .55; cursor: wait; }
.composer-send { padding-inline: 13px; font-weight: 700; }
.composer-send .el-icon { margin-inline-start: 5px; }
.attachment-option {
  display: flex;
  align-items: center;
  width: 100%;
  min-height: 44px;
  gap: 10px;
  padding: 0 9px;
  border: 0;
  border-radius: 8px;
  background: transparent;
  color: var(--talk-ink);
  cursor: pointer;
}
.attachment-option:hover, .attachment-option:focus-visible { background: var(--talk-wash); }
.attachment-option .el-icon { color: var(--talk-accent-ink); font-size: 17px; }

@media (max-width: 760px) {
  .composer-box { gap: 5px; }
  .composer-input :deep(.el-textarea__inner) { font-size: 16px; }
  .composer-help:not(:has([role="status"])) { min-height: 0; padding: 0; }
  .composer-hint, .composer-count, .composer-send .el-icon { display: none; }
  .composer-send { padding-inline: 12px; }
}
</style>
