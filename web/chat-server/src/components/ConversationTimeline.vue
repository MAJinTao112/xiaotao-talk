<script setup>
import { computed, onBeforeUnmount, onMounted, ref, shallowRef } from "vue";
import { ChatDotRound, Close, Document, Download } from "@element-plus/icons-vue";
import { MESSAGE_STATUS_RECALLED, MESSAGE_TYPE_IMAGE } from "@/utils/chatSync";

const { messages, viewerId } = defineProps({
  messages: { type: Array, required: true },
  viewerId: { type: String, required: true },
});
const emit = defineEmits(["download", "retry", "recall"]);
const mergeWithinSeconds = 5 * 60;
const recallWindowMs = 180 * 1000;

const nowMs = ref(Date.now());
const previewSrc = shallowRef("");
const previewTitle = shallowRef("");
let clockTimer = null;

onMounted(() => {
  clockTimer = setInterval(() => {
    nowMs.value = Date.now();
  }, 1000);
});

onBeforeUnmount(() => {
  if (clockTimer) {
    clearInterval(clockTimer);
    clockTimer = null;
  }
});

function parseLocalEpochMs(raw) {
  const match = raw?.match(/^(\d{4})-(\d{2})-(\d{2})[ T](\d{2}):(\d{2}):(\d{2})/);
  if (!match) return NaN;
  const [, y, m, d, hh, mm, ss] = match;
  return new Date(
    Number(y),
    Number(m) - 1,
    Number(d),
    Number(hh),
    Number(mm),
    Number(ss)
  ).getTime();
}

function openImagePreview(item) {
  if (!item?.imageSrc) return;
  previewSrc.value = item.imageSrc;
  previewTitle.value = item.file_name || "聊天图片";
}

function closeImagePreview() {
  previewSrc.value = "";
  previewTitle.value = "";
}

const days = computed(() => {
  const currentNow = nowMs.value;
  const buckets = [];
  for (const [index, message] of messages.entries()) {
    const type = Number(message.type);
    const isRecalled = Number(message.status) === MESSAGE_STATUS_RECALLED;
    if (!isRecalled && type !== 0 && type !== 2 && type !== MESSAGE_TYPE_IMAGE) continue;

    const timestamp = message.created_at?.match(/^(\d{4}-\d{2}-\d{2})[ T](\d{2}:\d{2}:\d{2})/);
    const date = timestamp?.[1] || "";
    const seconds = timestamp?.[2].split(":").reduce((total, part) => total * 60 + Number(part), 0);
    let bucket = buckets.at(-1);
    if (!bucket || bucket.date !== date) {
      bucket = { date, key: index, groups: [] };
      buckets.push(bucket);
    }
    let group = bucket.groups.at(-1);
    const interval = seconds - group?.lastSeconds;
    if (!group || group.senderId !== message.send_id || !Number.isFinite(interval) || interval < 0 || interval > mergeWithinSeconds) {
      group = {
        key: index,
        senderId: message.send_id,
        senderName: message.send_name || "未命名用户",
        avatar: message.send_avatar,
        own: message.send_id === viewerId,
        items: [],
      };
      bucket.groups.push(group);
    }
    group.lastSeconds = seconds;

    const isPending = !message.uuid && Number(message.status) === 0;
    const sentAtMs = parseLocalEpochMs(message.created_at);
    const withinRecallWindow = !Number.isFinite(sentAtMs) || currentNow - sentAtMs < recallWindowMs;
    const canRecall =
      group.own &&
      !isPending &&
      !isRecalled &&
      Boolean(message.uuid) &&
      (type === 0 || type === MESSAGE_TYPE_IMAGE) &&
      withinRecallWindow;

    group.items.push({
      ...message,
      key: message.uuid || message.client_msg_id || index,
      isRecalled,
      isFile: !isRecalled && type === 2,
      isImage: !isRecalled && type === MESSAGE_TYPE_IMAGE,
      isPending,
      canRecall,
      time: timestamp?.[2].slice(0, 5) || "",
      dateTime: timestamp ? `${date}T${timestamp[2]}` : "",
    });
  }
  return buckets;
});

function dateLabel(date) {
  const [year, month, day] = date.split("-");
  return `${year}年${Number(month)}月${Number(day)}日`;
}
</script>

<template>
  <div v-if="!days.length" class="transcript-empty">
    <span class="transcript-empty-icon"><el-icon aria-hidden="true"><ChatDotRound /></el-icon></span>
    <p>还没有消息，发一句打个招呼吧。</p>
  </div>
  <section v-for="day in days" :key="day.key" class="transcript-day">
    <h2 v-if="day.date" class="transcript-date">
      <time :datetime="day.date">{{ dateLabel(day.date) }}</time>
    </h2>
    <ul class="transcript-groups">
      <li
        v-for="group in day.groups"
        :key="group.key"
        class="message-group"
        :class="{ 'message-group--own': group.own }"
        :aria-label="group.own ? '我' : group.senderName"
      >
        <el-avatar v-if="!group.own" :size="32" :src="group.avatar" class="message-avatar">
          {{ group.senderName.slice(0, 1) }}
        </el-avatar>
        <div class="message-stack">
          <span v-if="!group.own" class="message-author">{{ group.senderName }}</span>
          <div
            v-for="(item, itemIndex) in group.items"
            :key="item.key"
            class="message-bubble"
            :class="{
              'message-bubble--file': item.isFile,
              'message-bubble--image': item.isImage,
              'message-bubble--recalled': item.isRecalled,
            }"
          >
            <p v-if="item.isRecalled" class="message-recalled" role="status">消息已撤回</p>
            <div v-else-if="item.isFile" class="message-file">
              <span class="message-file-icon"><el-icon aria-hidden="true"><Document /></el-icon></span>
              <div class="message-file-copy">
                <strong>{{ item.file_name }}</strong>
                <small>{{ item.file_size }}</small>
              </div>
              <button
                v-if="!item.isPending"
                type="button"
                class="message-file-download"
                :aria-label="`下载：${item.file_name}`"
                @click="emit('download', item)"
              >
                <el-icon aria-hidden="true"><Download /></el-icon><span>下载</span>
              </button>
            </div>
            <div v-else-if="item.isImage" class="message-image-wrap">
              <button
                type="button"
                class="message-image-btn"
                :aria-label="item.file_name ? `查看大图：${item.file_name}` : '查看大图'"
                @click="openImagePreview(item)"
              >
                <img
                  :src="item.imageSrc"
                  :alt="item.file_name || '聊天图片'"
                  class="message-image-thumb"
                  loading="lazy"
                />
              </button>
            </div>
            <p v-else class="message-body">
              <span v-if="item.mention_ids?.includes(viewerId)" class="message-mention">提到了我</span>
              {{ item.content }}
            </p>
            <div class="message-meta">
              <template v-if="group.own">
                <button
                  v-if="item.isPending && item.client_msg_id"
                  type="button"
                  class="message-retry"
                  @click="emit('retry', item.client_msg_id)"
                >
                  重试
                </button>
                <button
                  v-else-if="item.canRecall"
                  type="button"
                  class="message-recall"
                  @click="emit('recall', item.uuid)"
                >
                  撤回
                </button>
                <span
                  v-if="item.isRecalled || item.isPending || itemIndex === group.items.length - 1"
                  class="message-delivery-state"
                >{{
                  item.isRecalled ? "已撤回" : item.isPending ? "保存中" : "已保存"
                }}</span>
              </template>
              <time v-if="item.time && itemIndex === group.items.length - 1" :datetime="item.dateTime" class="message-time">{{ item.time }}</time>
            </div>
          </div>
        </div>
      </li>
    </ul>
  </section>

  <div
    v-if="previewSrc"
    class="image-lightbox"
    role="dialog"
    aria-modal="true"
    :aria-label="previewTitle || '图片预览'"
    @click.self="closeImagePreview"
  >
    <div class="image-lightbox-panel">
      <div class="image-lightbox-bar">
        <span class="image-lightbox-title">{{ previewTitle }}</span>
        <button type="button" class="image-lightbox-close" aria-label="关闭大图预览" @click="closeImagePreview">
          <el-icon aria-hidden="true"><Close /></el-icon>
        </button>
      </div>
      <img :src="previewSrc" :alt="previewTitle || '聊天图片预览'" class="image-lightbox-img" />
    </div>
  </div>
</template>

<style scoped>
.transcript-empty { display: grid; justify-items: center; gap: 12px; padding: 36px 16px; text-align: center; color: var(--talk-muted); font-size: 13px; }
.transcript-empty-icon { display: grid; place-items: center; width: 42px; height: 42px; border-radius: 13px; background: var(--talk-peach); color: var(--talk-accent-ink); font-size: 21px; }
.transcript-day + .transcript-day { margin-top: 25px; }
.transcript-date { display: table; margin: 0 auto 24px; padding: 4px 12px; border: 1px solid var(--talk-line); border-radius: 999px; background: var(--talk-wash); color: var(--talk-muted); font-size: 11px; font-weight: 600; }
.transcript-groups { display: grid; gap: 19px; list-style: none; }
.message-group { display: flex; gap: 10px; align-items: flex-start; min-width: 0; }
.message-group--own { justify-content: flex-end; }
.message-avatar { flex: none; border-radius: 10px; background: var(--talk-stone); color: var(--talk-ink); }
.message-stack { display: grid; justify-items: start; min-width: 0; max-width: min(86%, 550px); gap: 4px; }
.message-group--own .message-stack { justify-items: end; }
.message-author { color: var(--talk-muted); font-size: 11px; font-weight: 650; padding: 0 3px 2px; }
.message-bubble { min-width: 0; max-width: 100%; padding: 9px 12px; border: 1px solid var(--talk-line); border-radius: 5px 15px 15px 15px; background: var(--talk-wash); }
.message-group--own .message-bubble { background: var(--talk-peach); border-radius: 15px 5px 15px 15px; }
.message-body { font-size: 14px; line-height: 1.64; white-space: pre-wrap; overflow-wrap: anywhere; }
.message-mention { display: table; margin-bottom: 3px; padding: 1px 6px; border-radius: 6px; background: var(--talk-peach); color: var(--talk-accent-ink); font-size: 11px; font-weight: 700; }
.message-recalled { font-size: 13px; font-style: italic; color: var(--talk-muted); line-height: 1.45; }
.message-bubble--recalled { background: var(--talk-wash); border: 1px dashed var(--talk-line); }
.message-group--own .message-bubble--recalled { background: var(--talk-wash); }
.message-meta { display: flex; justify-content: flex-end; align-items: center; gap: 6px; margin-top: 3px; }
.message-meta:empty { display: none; }
.message-delivery-state { color: var(--talk-muted); font-size: 10px; line-height: 1.2; }
.message-retry,
.message-recall { border: 0; padding: 0; background: transparent; color: var(--talk-accent-ink); font-size: 10px; font-weight: 600; cursor: pointer; text-decoration: underline; }
.message-time { display: block; text-align: end; color: var(--talk-muted); font-size: 10px; line-height: 1.2; font-variant-numeric: tabular-nums; }
.message-bubble--file { padding: 8px; background: var(--talk-paper); border: 1px solid var(--talk-line); }
.message-file { display: flex; align-items: center; gap: 9px; }
.message-file-icon { flex: none; width: 34px; height: 34px; display: grid; place-items: center; border-radius: 9px; background: var(--talk-paper); border: 1px solid var(--talk-line); color: var(--talk-accent-ink); }
.message-file-copy { min-width: 0; display: grid; gap: 2px; }
.message-file-copy strong { font-size: 13px; overflow-wrap: anywhere; }
.message-file-copy small { font-size: 11px; color: var(--talk-muted); }
.message-file-download { flex: none; display: inline-flex; align-items: center; justify-content: center; gap: 4px; padding-inline: 7px; border: 0; border-radius: 8px; min-width: 44px; min-height: 44px; background: var(--talk-wash); color: var(--talk-ink); font-size: 12px; cursor: pointer; }
.message-file-download:hover { background: var(--talk-peach); }

.message-bubble--image { padding: 6px; }
.message-image-wrap { display: block; }
.message-image-btn { display: block; border: 0; padding: 0; background: transparent; cursor: zoom-in; border-radius: 10px; overflow: hidden; }
.message-image-thumb { display: block; max-width: min(240px, 56vw); max-height: 220px; width: auto; height: auto; object-fit: cover; border-radius: 10px; background: var(--talk-wash); }

@media (max-width: 760px) {
  .transcript-date { margin-bottom: 17px; }
  .transcript-groups { gap: 15px; }
  .message-group { gap: 7px; }
  .message-avatar { width: 30px; height: 30px; }
}

.image-lightbox {
  position: fixed;
  inset: 0;
  z-index: 2600;
  background: rgba(18, 25, 30, 0.78);
  display: grid;
  place-items: center;
  padding: 20px;
}
.image-lightbox-panel {
  max-width: min(92vw, 960px);
  max-height: 90dvh;
  display: grid;
  gap: 10px;
}
.image-lightbox-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  color: #fff;
}
.image-lightbox-title {
  font-size: 13px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.image-lightbox-close {
  width: 34px;
  height: 34px;
  border-radius: 50%;
  border: 0;
  background: rgba(255, 255, 255, 0.16);
  color: #fff;
  display: grid;
  place-items: center;
  cursor: pointer;
}
.image-lightbox-close:hover { background: rgba(255, 255, 255, 0.28); }
.image-lightbox-img {
  display: block;
  max-width: min(92vw, 960px);
  max-height: calc(90dvh - 48px);
  width: auto;
  height: auto;
  object-fit: contain;
  border-radius: 12px;
  background: #111;
}

@media (max-width: 760px) {
  .transcript-groups { gap: 13px; }
  .message-stack { max-width: 84%; }
  .message-body { font-size: 15px; }
  .message-file-download { min-height: 44px; }
}
</style>
