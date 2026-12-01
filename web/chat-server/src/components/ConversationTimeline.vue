<script setup>
import { computed } from "vue";
import { ChatDotRound, Document, Download } from "@element-plus/icons-vue";

const { messages, viewerId } = defineProps({
  messages: { type: Array, required: true },
  viewerId: { type: String, required: true },
});
const emit = defineEmits(["download"]);
const mergeWithinSeconds = 5 * 60;

const days = computed(() => {
  const buckets = [];
  for (const [index, message] of messages.entries()) {
    const type = Number(message.type);
    if (type !== 0 && type !== 2) continue;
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
    group.items.push({
      ...message,
      key: index,
      isFile: type === 2,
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
          <div v-for="item in group.items" :key="item.key" class="message-bubble" :class="{ 'message-bubble--file': item.isFile }">
            <div v-if="item.isFile" class="message-file">
              <span class="message-file-icon"><el-icon aria-hidden="true"><Document /></el-icon></span>
              <div class="message-file-copy">
                <strong>{{ item.file_name }}</strong>
                <small>{{ item.file_size }}</small>
              </div>
              <button v-if="!group.own" type="button" class="message-file-download" @click="emit('download', item.file_name)">
                <el-icon aria-hidden="true"><Download /></el-icon><span>下载</span>
              </button>
              <span v-else class="message-file-state">已发送</span>
            </div>
            <p v-else class="message-body">{{ item.content }}</p>
            <time v-if="item.time" :datetime="item.dateTime" class="message-time">{{ item.time }}</time>
          </div>
        </div>
      </li>
    </ul>
  </section>
</template>

<style scoped>
.transcript-empty { display: grid; justify-items: center; gap: 12px; padding: 36px 16px; text-align: center; color: var(--talk-muted); font-size: 13px; }
.transcript-empty-icon { display: grid; place-items: center; width: 42px; height: 42px; border-radius: 13px; background: var(--talk-peach); color: var(--talk-accent-ink); font-size: 21px; }
.transcript-day + .transcript-day { margin-top: 25px; }
.transcript-date { display: flex; align-items: center; gap: 14px; margin: 0 0 22px; color: var(--talk-muted); font-size: 11px; font-weight: 600; }
.transcript-date::before, .transcript-date::after { content: ""; flex: 1; height: 1px; background: var(--talk-line); }
.transcript-groups { display: grid; gap: 16px; list-style: none; }
.message-group { display: flex; gap: 9px; align-items: flex-end; min-width: 0; }
.message-group--own { justify-content: flex-end; }
.message-avatar { flex: none; background: var(--talk-stone); color: var(--talk-ink); }
.message-stack { display: grid; justify-items: start; min-width: 0; max-width: min(78%, 620px); gap: 3px; }
.message-group--own .message-stack { justify-items: end; }
.message-author { color: var(--talk-muted); font-size: 11px; font-weight: 650; padding: 0 4px 3px; }
.message-bubble { min-width: 0; max-width: 100%; padding: 8px 11px 6px; border-radius: 15px 15px 15px 5px; background: var(--talk-stone); }
.message-group--own .message-bubble { background: var(--talk-peach); border-radius: 15px 15px 5px 15px; }
.message-body { font-size: 14px; line-height: 1.57; white-space: pre-wrap; overflow-wrap: anywhere; }
.message-time { display: block; text-align: end; margin-top: 3px; color: var(--talk-muted); font-size: 10px; line-height: 1.2; font-variant-numeric: tabular-nums; }
.message-bubble--file { padding: 8px; background: var(--talk-paper); border: 1px solid var(--talk-line); }
.message-file { display: flex; align-items: center; gap: 9px; }
.message-file-icon { flex: none; width: 34px; height: 34px; display: grid; place-items: center; border-radius: 9px; background: var(--talk-paper); border: 1px solid var(--talk-line); color: var(--talk-accent-ink); }
.message-file-copy { min-width: 0; display: grid; gap: 2px; }
.message-file-copy strong { font-size: 13px; overflow-wrap: anywhere; }
.message-file-copy small { font-size: 11px; color: var(--talk-muted); }
.message-file-state { flex: none; color: var(--talk-muted); font-size: 11px; }
.message-file-download { flex: none; display: inline-flex; align-items: center; justify-content: center; gap: 4px; padding-inline: 7px; border: 0; border-radius: 8px; min-height: 38px; background: var(--talk-wash); color: var(--talk-ink); font-size: 12px; cursor: pointer; }
.message-file-download:hover { background: var(--talk-peach); }

@media (max-width: 760px) {
  .transcript-groups { gap: 13px; }
  .message-stack { max-width: 84%; }
  .message-body { font-size: 15px; }
  .message-file-download { min-height: 44px; }
}
</style>
