<script setup>
import { computed, nextTick, ref, shallowRef, useTemplateRef, watch } from "vue";
import { Document, Paperclip, Picture, Promotion } from "@element-plus/icons-vue";
import { maxGroupMentions, mentionAtCursor, mentionLabel, selectedMentionsIn } from "@/utils/groupMentions";

const draft = defineModel({ type: String, required: true });
const { group, members, memberState } = defineProps({
  attachmentBusy: { type: Boolean, default: false },
  group: { type: Boolean, default: false },
  members: { type: Array, default: () => [] },
  memberState: { type: String, default: "idle" },
});
const emit = defineEmits(["send", "attach", "load-members"]);
const attachmentsOpen = ref(false);
const attachButton = ref(null);
const firstAttachmentOption = ref(null);
const maxLength = 500;
const canSend = computed(() => draft.value.trim().length > 0);
const editor = useTemplateRef("editor");
const mention = shallowRef(null);
const selected = shallowRef([]);
const activeIndex = shallowRef(0);
const memberOptions = computed(() => {
  if (!mention.value) return [];
  const term = mention.value.query.toLowerCase();
  return members.filter((item) => item.nickname.toLowerCase().includes(term)).slice(0, 8);
});
const mentionLimit = computed(() => selected.value.length >= maxGroupMentions);
watch(draft, (value) => {
  if (!value) {
    selected.value = [];
    mention.value = null;
  }
});

function closeAttachments() {
  attachmentsOpen.value = false;
  attachButton.value?.focus();
}

function chooseAttachment(kind) {
  closeAttachments();
  emit("attach", kind);
}

function submit() {
  if (!canSend.value) return;
  emit("send", selectedMentionsIn(draft.value, selected.value).map(({ id }) => id));
}

function refreshMention() {
  if (!group) return;
  const input = editor.value?.textarea;
  if (!input) return;
  selected.value = selectedMentionsIn(input.value, selected.value);
  const current = input.selectionStart === input.selectionEnd
    ? mentionAtCursor(input.value, input.selectionStart)
    : null;
  if (mention.value?.start !== current?.start || mention.value?.query !== current?.query) activeIndex.value = 0;
  mention.value = current;
  if (current && memberState === "idle") emit("load-members");
}

function writeDraft(value, caret, openPicker = false) {
  draft.value = value;
  void nextTick(() => {
    const input = editor.value?.textarea;
    input?.focus();
    input?.setSelectionRange(caret, caret);
    if (openPicker) refreshMention();
  });
}

function startMention() {
  const input = editor.value?.textarea;
  const start = input?.selectionStart ?? draft.value.length;
  const end = input?.selectionEnd ?? start;
  const prefix = draft.value.slice(0, start);
  const tag = start > 0 && !/\s$/.test(prefix) ? " @" : "@";
  const text = prefix + tag + draft.value.slice(end);
  if (text.length <= maxLength) writeDraft(text, start + tag.length, true);
}

function chooseMember(member) {
  const current = mention.value;
  if (!current || !member) return;
  const existing = selected.value.find((item) => item.id === member.user_id);
  if (!existing && mentionLimit.value) return;
  const label = existing?.label ?? mentionLabel(member, members);
  const tag = `@${label} `;
  const text = draft.value.slice(0, current.start) + tag + draft.value.slice(current.end);
  if (text.length > maxLength) return;
  if (!existing) selected.value = [...selected.value, { id: member.user_id, label }];
  mention.value = null;
  writeDraft(text, current.start + tag.length);
}

function handleKeydown(event) {
  if (event.isComposing || event.keyCode === 229) return;
  if (event.key === "Enter" && (event.ctrlKey || event.metaKey)) {
    event.preventDefault();
    submit();
  } else if (mention.value && event.key === "Escape") {
    event.preventDefault();
    mention.value = null;
  } else if (mention.value && memberOptions.value.length && !mentionLimit.value) {
    const size = memberOptions.value.length;
    if (event.key === "ArrowDown" || event.key === "ArrowUp") {
      event.preventDefault();
      activeIndex.value = (activeIndex.value + (event.key === "ArrowDown" ? 1 : size - 1)) % size;
    } else if (event.key === "Enter") {
      event.preventDefault();
      chooseMember(memberOptions.value[activeIndex.value]);
    }
  }
}
</script>

<template>
  <form class="composer" aria-label="发送消息" @submit.prevent="submit">
    <div v-if="mention" class="mention-panel">
      <p class="mention-heading">提及群成员</p>
      <p v-if="mentionLimit" class="mention-note">每条消息最多提及 {{ maxGroupMentions }} 人</p>
      <p v-else-if="memberState === 'loading'" class="mention-note" role="status">正在加载成员…</p>
      <button v-else-if="memberState === 'failed'" class="mention-option" type="button" @pointerdown.prevent @click="emit('load-members')">重新加载群成员</button>
      <p v-else-if="!memberOptions.length" class="mention-note">没有匹配的群成员</p>
      <ul v-else id="group-mention-options" class="mention-options" role="listbox" aria-label="群成员">
        <li v-for="(member, index) in memberOptions" :key="member.user_id" role="presentation">
          <button
            :id="`group-mention-${index}`"
            class="mention-option"
            type="button"
            role="option"
            :aria-selected="index === activeIndex"
            @pointerdown.prevent
            @click="chooseMember(member)"
          >
            <el-avatar :size="26" :src="member.avatar">{{ member.nickname.slice(0, 1) }}</el-avatar>
            <span>{{ mentionLabel(member, members) }}</span>
          </button>
        </li>
      </ul>
    </div>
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
      <button v-if="group" class="composer-attach composer-mention" type="button" aria-label="提及群成员" @click="startMention">@</button>
      <el-input
        v-model="draft"
        ref="editor"
        class="composer-input"
        type="textarea"
        :maxlength="maxLength"
        :autosize="{ minRows: 1, maxRows: 5 }"
        aria-label="输入消息"
        aria-describedby="composer-shortcut-hint"
        :aria-controls="mention && memberOptions.length && !mentionLimit ? 'group-mention-options' : undefined"
        :aria-activedescendant="mention && memberOptions[activeIndex] && !mentionLimit ? `group-mention-${activeIndex}` : undefined"
        placeholder="写一条消息…"
        @input="refreshMention"
        @click="refreshMention"
        @blur="mention = null"
        @keydown="handleKeydown"
        @keyup.left="refreshMention"
        @keyup.right="refreshMention"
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
.composer { position: relative; }
.composer-mention { font-weight: 700; }
.mention-panel { position: absolute; z-index: 5; bottom: calc(100% + 8px); inset-inline-start: 0; width: min(100%, 276px); padding: 8px; background: var(--talk-paper); border: 1px solid var(--talk-line); border-radius: 13px; box-shadow: 0 12px 28px #30201825; }
.mention-heading, .mention-note { padding: 5px 8px; color: var(--talk-muted); font-size: 12px; }
.mention-heading { font-weight: 700; }
.mention-options { max-height: min(228px, 40dvh); overflow: auto; list-style: none; }
.mention-option { display: flex; align-items: center; gap: 8px; width: 100%; min-height: 44px; padding: 6px 9px; border: 0; border-radius: 8px; background: transparent; color: var(--talk-ink); text-align: left; cursor: pointer; }
.mention-option:hover, .mention-option[aria-selected="true"] { background: var(--talk-peach); }
.mention-option span { min-width: 0; overflow-wrap: anywhere; }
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
