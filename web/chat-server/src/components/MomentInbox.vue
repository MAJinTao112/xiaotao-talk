<script setup>
import axios from "axios";
import { computed, onBeforeUnmount, shallowRef, watch } from "vue";
import { useStore } from "vuex";
import { Bell, Close, ChatLineSquare, StarFilled } from "@element-plus/icons-vue";
import { groupMomentNotifications, momentLikeNames } from "@/utils/momentNotifications.js";

defineProps({ busy: Boolean });
const emit = defineEmits(["close", "select"]);
const store = useStore();
const rows = shallowRef([]);
const nextBefore = shallowRef(0);
const loading = shallowRef(false);
const failed = shallowRef(false);
const groups = computed(() => groupMomentNotifications(rows.value));
const dateFormatter = new Intl.DateTimeFormat("zh-CN", { month: "numeric", day: "numeric", hour: "2-digit", minute: "2-digit" });
let currentRequest = 0;

async function load(more = false) {
  const account = store.state.userInfo.uuid;
  if (!account || (more && (!nextBefore.value || loading.value))) return;
  const request = ++currentRequest;
  loading.value = true;
  failed.value = false;
  try {
    const { data } = await axios.post(store.state.backendUrl + "/moment/notifications", { before_id: more ? nextBefore.value : 0 });
    if (request !== currentRequest || account !== store.state.userInfo.uuid) return;
    if (data?.code !== 200) throw new Error("cannot load notifications");
    const items = data.data?.items || [];
    if (more) {
      const existing = new Set(rows.value.map((row) => row.id));
      rows.value = [...rows.value, ...items.filter((row) => !existing.has(row.id))];
    } else {
      rows.value = items;
    }
    nextBefore.value = Number(data.data?.next_before_id) || 0;
  } catch {
    if (request === currentRequest) failed.value = true;
  } finally {
    if (request === currentRequest) loading.value = false;
  }
}

watch(() => [store.state.userInfo.uuid, store.state.momentActivityVersion, store.state.socketOpenCount], () => { void load(); }, { immediate: true });
onBeforeUnmount(() => { currentRequest += 1; });
</script>

<template>
  <section class="activity-card" aria-label="动态提醒">
    <header class="activity-header">
      <div class="activity-title"><Bell aria-hidden="true" /><h2>互动提醒</h2></div>
      <button type="button" class="activity-close" aria-label="关闭互动提醒" @click="emit('close')"><Close aria-hidden="true" /></button>
    </header>
    <p v-if="loading && !groups.length" class="activity-note" role="status">正在加载提醒…</p>
    <p v-else-if="!groups.length && !failed" class="activity-note">还没有互动提醒</p>
    <ul v-if="groups.length" class="activity-list">
      <li v-for="item in groups" :key="item.id">
        <button type="button" class="activity-item" :disabled="busy" @click="emit('select', item)">
          <span class="activity-icon">
            <ChatLineSquare v-if="item.comment_uuid" aria-hidden="true" /><StarFilled v-else aria-hidden="true" />
          </span>
          <span class="activity-text">
            <strong>{{ item.comment_uuid ? item.nickname : momentLikeNames(item.names) }}</strong>
            {{ item.comment_uuid ? "评论了你的动态" : "赞了你的动态" }}
            <span v-if="item.content" class="activity-excerpt">{{ item.content }}</span>
          </span>
          <span class="activity-end">
            <time v-if="Number.isFinite(item.time)" :datetime="item.created_at">{{ dateFormatter.format(item.time) }}</time>
            <span v-if="item.unread" class="activity-dot" role="img" aria-label="未读"></span>
          </span>
        </button>
      </li>
    </ul>
    <button v-if="failed || nextBefore" type="button" class="activity-more" :disabled="loading" @click="load(!failed)">
      {{ loading ? "正在加载…" : failed ? "加载失败，重试" : "查看更多提醒" }}
    </button>
  </section>
</template>

<style scoped>
.activity-card { background: #fff7ed; border: 1px solid #ead8c9; border-radius: 17px; padding: 12px 14px; margin-bottom: 16px; }
.activity-header, .activity-title, .activity-item { display: flex; align-items: center; }
.activity-header { justify-content: space-between; gap: 12px; }
.activity-title { gap: 8px; color: #653a25; }
.activity-title h2 { font-size: 16px; margin: 0; }
.activity-title svg, .activity-close svg, .activity-icon svg { width: 17px; height: 17px; }
.activity-close, .activity-more { border: 0; background: transparent; color: #873f25; cursor: pointer; min-height: 39px; font: inherit; }
.activity-close { width: 40px; display: grid; place-items: center; border-radius: 9px; }
.activity-close:hover, .activity-item:hover { background: #f4e3d6; }
.activity-note { padding: 8px 0 13px; color: #775d50; font-size: 13px; }
.activity-list { list-style: none; padding: 0; max-height: min(42vh, 372px); overflow-y: auto; }
.activity-item { width: 100%; min-height: 51px; padding: 7px; border: 0; border-radius: 10px; gap: 8px; background: transparent; text-align: left; color: #513625; font: inherit; font-size: 13px; cursor: pointer; }
.activity-icon { display: grid; place-items: center; flex: none; width: 32px; height: 32px; border-radius: 10px; background: #f5decc; color: #99512f; }
.activity-text { flex: 1; min-width: 0; overflow-wrap: anywhere; }
.activity-excerpt { display: block; max-width: 100%; color: #745b4e; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: 12px; }
.activity-end { display: grid; justify-items: end; gap: 5px; flex: none; color: #765a4d; font-size: 11px; }
.activity-dot { width: 7px; height: 7px; border-radius: 50%; background: #c44035; }
.activity-more { width: 100%; font-size: 13px; }
</style>
