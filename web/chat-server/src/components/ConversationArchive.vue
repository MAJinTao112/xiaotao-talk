<script setup>
import axios from "axios";
import { computed, nextTick, onBeforeUnmount, onMounted, shallowRef, useTemplateRef } from "vue";
import { ArrowLeft, Close, Search } from "@element-plus/icons-vue";
import { MESSAGE_STATUS_RECALLED, MESSAGE_TYPE_IMAGE } from "@/utils/chatSync";

const { baseUrl, contactId, contactName, recalledSeqs } = defineProps({
  baseUrl: { type: String, required: true },
  contactId: { type: String, required: true },
  contactName: { type: String, required: true },
  recalledSeqs: { type: Set, required: true },
});
const emit = defineEmits(["close"]);
const dialog = useTemplateRef("dialog");
const anchorItem = useTemplateRef("anchorItem");
const draft = shallowRef("");
const keyword = shallowRef("");
const records = shallowRef([]);
const context = shallowRef(null);
const nextBefore = shallowRef(0);
const pending = shallowRef(false);
const error = shallowRef("");
let controller;
let retry = () => {};

const isRecalled = (item) => Number(item.status) === MESSAGE_STATUS_RECALLED || recalledSeqs.has(item.seq);
const visibleRecords = computed(() => keyword.value ? records.value.filter((item) => !isRecalled(item)) : records.value);
const contextItems = computed(() => context.value?.items || []);

function preview(item) {
  if (isRecalled(item)) return "消息已撤回";
  if (Number(item.type) === MESSAGE_TYPE_IMAGE) return "[图片] " + (item.file_name || "");
  if (Number(item.type) === 2) return "[文件] " + (item.file_name || "");
  return item.content;
}

function imageSrc(item) {
  if (isRecalled(item) || Number(item.type) !== MESSAGE_TYPE_IMAGE || !item.url?.startsWith("/message/image/")) return "";
  return baseUrl + item.url;
}

async function load(params, onSuccess) {
  controller?.abort();
  const current = new AbortController();
  controller = current;
  retry = () => { void load(params, onSuccess); };
  pending.value = true;
  error.value = "";
  try {
    const { data } = await axios.post(baseUrl + "/message/browse", { contact_id: contactId, ...params }, {
      signal: current.signal,
    });
    if (current.signal.aborted) return;
    if (data.code !== 200 || !Array.isArray(data.data?.messages)) throw new Error(data.message || "无法获取聊天记录");
    onSuccess(data.data);
  } catch (cause) {
    if (!current.signal.aborted) error.value = cause?.response?.data?.message || cause.message || "无法获取聊天记录";
  } finally {
    if (!current.signal.aborted) pending.value = false;
  }
}

function loadPage(before = 0) {
  const search = keyword.value;
  void load({ keyword: search, before_seq: before }, ({ messages, next_before_seq }) => {
    records.value = before ? [...records.value, ...messages] : messages;
    nextBefore.value = next_before_seq;
  });
}

function search(value = draft.value) {
  draft.value = value;
  keyword.value = value.trim();
  context.value = null;
  records.value = [];
  nextBefore.value = 0;
  loadPage();
}

function openContext(seq) {
  context.value = { seq, items: [] };
  void load({ anchor_seq: seq }, ({ messages }) => {
    context.value = { seq, items: messages };
    void nextTick(() => {
      const item = Array.isArray(anchorItem.value) ? anchorItem.value[0] : anchorItem.value;
      item?.focus({ preventScroll: true });
      item?.scrollIntoView({ block: "center" });
    });
  });
}

function backToRecords() {
  controller?.abort();
  pending.value = false;
  context.value = null;
  error.value = "";
  void nextTick(() => dialog.value?.querySelector(".archive-record")?.focus());
}

onMounted(() => {
  dialog.value.showModal();
  loadPage();
});
onBeforeUnmount(() => controller?.abort());
</script>

<template>
  <dialog ref="dialog" class="archive" aria-labelledby="archive-title" @close="emit('close')">
    <header class="archive-header">
      <div>
        <p class="archive-kicker">{{ contactName }}</p>
        <h2 id="archive-title">聊天记录</h2>
      </div>
      <button class="archive-close" type="button" aria-label="关闭聊天记录" @click="dialog?.close()">
        <el-icon aria-hidden="true"><Close /></el-icon>
      </button>
    </header>
    <form class="archive-search" @submit.prevent="search()">
      <label class="archive-field">
        <el-icon aria-hidden="true"><Search /></el-icon>
        <input v-model="draft" maxlength="100" placeholder="搜索正文或附件名称" aria-label="搜索聊天记录" />
      </label>
      <button class="archive-primary" type="submit">搜索</button>
    </form>
    <div class="archive-caption">
      <template v-if="context">
        <button class="archive-link" type="button" @click="backToRecords">
          <el-icon aria-hidden="true"><ArrowLeft /></el-icon>返回{{ keyword ? "结果" : "记录" }}
        </button>
        <span>消息上下文</span>
      </template>
      <template v-else>
        <span>{{ keyword ? `“${keyword}” 的搜索结果` : "最近的记录" }}</span>
        <button v-if="keyword" class="archive-link" type="button" @click="search('')">清除搜索</button>
      </template>
    </div>
    <div class="archive-scroll" aria-label="聊天记录结果" :aria-busy="pending" tabindex="0">
      <ul v-if="context" class="archive-list">
        <li v-for="item in contextItems" :key="item.uuid" class="archive-context" :class="{ 'archive-anchor': item.seq === context.seq }">
          <article :ref="item.seq === context.seq ? 'anchorItem' : undefined" :tabindex="item.seq === context.seq ? -1 : undefined">
            <div class="archive-record-meta"><strong>{{ item.send_name }}</strong><time>{{ item.created_at }}</time></div>
            <p>{{ preview(item) }}</p>
            <img v-if="imageSrc(item)" :src="imageSrc(item)" :alt="item.file_name || '聊天图片'" class="archive-image" loading="lazy" />
          </article>
        </li>
      </ul>
      <ul v-else class="archive-list">
        <li v-for="item in visibleRecords" :key="item.uuid">
          <button class="archive-record" type="button" @click="openContext(item.seq)">
            <span class="archive-record-meta"><strong>{{ item.send_name }}</strong><time>{{ item.created_at }}</time></span>
            <span class="archive-snippet">{{ preview(item) }}</span>
          </button>
        </li>
      </ul>
      <p v-if="pending" class="archive-note" role="status">正在加载…</p>
      <p v-else-if="error" class="archive-note" role="alert">{{ error }} <button class="archive-link" type="button" @click="retry()">重试</button></p>
      <template v-else-if="!context">
        <p v-if="!visibleRecords.length" class="archive-note">{{ keyword ? "没有找到匹配的消息。" : "这段会话还没有聊天记录。" }}</p>
        <button v-if="nextBefore" class="archive-more" type="button" @click="loadPage(nextBefore)">查看更早的记录</button>
      </template>
    </div>
  </dialog>
</template>

<style scoped>
.archive {
  box-sizing: border-box;
  position: fixed;
  inset: 0 0 0 auto;
  display: grid;
  grid-template-rows: auto auto auto minmax(0, 1fr);
  margin: 0;
  width: min(100%, 480px);
  height: 100%;
  max-width: none;
  max-height: none;
  overflow: hidden;
  border: 0;
  border-left: 1px solid var(--talk-line);
  border-radius: 20px 0 0 20px;
  background: var(--talk-paper);
  color: var(--talk-ink);
  box-shadow: -18px 0 54px #3020182b;
}
.archive:not([open]) { display: none; }
.archive::backdrop { background: #2e22204d; }
.archive-header, .archive-search, .archive-caption { padding-inline: clamp(14px, 4vw, 25px); }
.archive-header { display: flex; justify-content: space-between; align-items: center; gap: 10px; padding-top: max(16px, env(safe-area-inset-top)); padding-bottom: 14px; }
.archive-header h2 { font-size: 24px; line-height: 1.25; letter-spacing: -.035em; }
.archive-kicker { max-width: 65vw; color: var(--talk-accent-ink); font-size: 12px; font-weight: 650; margin-bottom: 3px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.archive-close, .archive-primary, .archive-link, .archive-more { min-height: 44px; border-radius: 10px; cursor: pointer; }
.archive-close { width: 44px; display: grid; place-items: center; border: 1px solid var(--talk-line); background: var(--talk-wash); color: var(--talk-ink); }
.archive-search { display: flex; gap: 8px; padding-bottom: 12px; }
.archive-field { display: flex; flex: 1; min-width: 0; align-items: center; gap: 8px; padding: 0 10px; border: 1px solid var(--talk-line); border-radius: 10px; background: var(--talk-wash); color: var(--talk-muted); }
.archive-field:focus-within { border-color: var(--talk-accent-ink); }
.archive-field input { width: 100%; min-width: 0; padding: 10px 0; border: 0; outline: none; background: transparent; color: var(--talk-ink); font-size: 16px; }
.archive-primary { border: 0; background: var(--talk-accent-ink); color: #fffdf9; padding: 0 14px; font-weight: 650; }
.archive-caption { display: flex; justify-content: space-between; align-items: center; gap: 8px; min-height: 44px; border-block: 1px solid var(--talk-line); background: var(--talk-wash); color: var(--talk-muted); font-size: 12px; overflow-wrap: anywhere; }
.archive-link { display: inline-flex; align-items: center; gap: 4px; border: 0; padding: 0 4px; background: transparent; color: var(--talk-accent-ink); font-weight: 650; white-space: nowrap; }
.archive-scroll { overflow: auto; padding: 6px 12px max(14px, env(safe-area-inset-bottom)); }
.archive-list { list-style: none; }
.archive-record, .archive-context { width: 100%; padding: 12px; text-align: left; border: 0; border-bottom: 1px solid var(--talk-line); background: transparent; color: var(--talk-ink); }
.archive-record { display: grid; gap: 5px; cursor: pointer; }
.archive-record:hover, .archive-anchor { border-radius: 10px; background: var(--talk-peach); }
.archive-record-meta { display: flex; gap: 8px; align-items: baseline; justify-content: space-between; font-size: 12px; color: var(--talk-muted); }
.archive-record-meta strong { overflow-wrap: anywhere; }
.archive-record-meta time { flex: none; }
.archive-snippet { display: -webkit-box; -webkit-line-clamp: 3; -webkit-box-orient: vertical; overflow: hidden; }
.archive-snippet, .archive-context p { font-size: 14px; line-height: 1.55; white-space: pre-wrap; overflow-wrap: anywhere; }
.archive-context p { margin-top: 5px; }
.archive-note { text-align: center; color: var(--talk-muted); padding: 20px 12px; font-size: 13px; }
.archive-more { display: block; margin: 10px auto; padding: 0 14px; border: 1px solid var(--talk-line); background: var(--talk-wash); color: var(--talk-accent-ink); }
.archive-image { display: block; max-width: min(100%, 180px); max-height: 140px; margin-top: 6px; border-radius: 8px; object-fit: contain; }
@media (max-width: 600px) {
  .archive { border: 0; border-radius: 0; }
}
</style>
