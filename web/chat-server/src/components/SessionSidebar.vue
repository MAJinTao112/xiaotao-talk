<template>
  <section class="workspace-sidebar sessionlist-container" aria-label="会话列表">
    <TalkBrand class="session-brand" />
    <header class="sidebar-heading">
      <div>
        <h2>会话</h2>
        <p>查看消息，继续和朋友聊天</p>
      </div>
      <RouterLink
        :to="{ name: 'ContactList' }"
        class="sidebar-heading-action"
        aria-label="从通讯录发起会话"
        title="从通讯录发起会话"
      >
        <el-icon aria-hidden="true"><Plus /></el-icon>
      </RouterLink>
    </header>
    <div class="sidebar-search">
      <el-input v-model="query" placeholder="搜索会话" aria-label="搜索会话" clearable prefix-icon="Search" />
    </div>
    <div class="session-filters" role="group" aria-label="会话类型">
      <button
        v-for="filter in filters"
        :key="filter.key"
        type="button"
        :aria-pressed="selectedKind === filter.key"
        @click="selectedKind = filter.key"
      >{{ filter.title }}</button>
    </div>
    <div class="session-scroll">
      <p v-if="loading && !items.length" class="sidebar-note" role="status">正在加载会话…</p>
      <div v-else>
        <p v-if="visibleItems.length" class="session-caption">
          {{ query.trim() ? "搜索结果" : selectedKind === "unread" ? "未读会话" : "会话列表" }}
        </p>
        <RouterLink
          v-for="item in visibleItems"
          :key="item.id"
          :to="{ name: 'ContactChat', params: { id: item.id } }"
          class="session-row"
          exact-active-class="is-current"
        >
          <el-avatar :size="42" :src="item.avatar">{{ item.name.slice(0, 1) }}</el-avatar>
          <span class="session-row-copy">
            <strong>{{ item.name }}</strong>
            <small v-if="item.hasMention && hasUnread(item.id)" class="session-mention">有人 @ 我</small>
            <small v-else>{{ item.subtitle }}</small>
          </span>
          <span class="session-row-end">
            <span
              v-if="hasUnread(item.id)"
              class="session-unread-dot"
              role="status"
              aria-label="有未读消息"
              title="有未读消息"
            />
            <el-icon v-else class="session-row-arrow" aria-hidden="true"><ArrowRight /></el-icon>
          </span>
        </RouterLink>
        <p v-if="failed && !visibleItems.length" class="sidebar-note" role="status">
          无法加载会话。<button type="button" class="text-action" @click="loadSessions()">重试</button>
        </p>
        <p v-else-if="!visibleItems.length" class="sidebar-note">
          {{ query.trim() ? "没有匹配的会话。" : emptyLabels[selectedKind] }}
        </p>
        <p v-else-if="failed" class="sidebar-note" role="status">部分会话未加载。<button type="button" class="text-action" @click="loadSessions()">重试</button></p>
      </div>
    </div>
  </section>
</template>

<script setup>
import axios from "axios";
import { computed, onBeforeUnmount, onMounted, shallowRef, watch } from "vue";
import { useStore } from "vuex";
import { ArrowRight, Plus } from "@element-plus/icons-vue";
import TalkBrand from "./TalkBrand.vue";

const kinds = [
  { key: "user", title: "私聊", subtitle: "一对一会话", path: "/session/getUserSessionList" },
  { key: "group", title: "群聊", subtitle: "群组会话", path: "/session/getGroupSessionList" },
];

const store = useStore();
const query = shallowRef("");
const selectedKind = shallowRef("all");
const filters = [{ key: "all", title: "全部" }, ...kinds, { key: "unread", title: "未读" }];
const emptyLabels = {
  all: "还没有会话，可从通讯录开始聊天。",
  unread: "没有未读会话。",
  user: "还没有私聊会话。",
  group: "还没有群聊会话。",
};
const items = shallowRef([]);
const loading = shallowRef(true);
const failed = shallowRef(false);
let loadVersion = 0;

function hasUnread(contactId) {
  return store.getters.hasUnread(store.state.userInfo.uuid, contactId);
}

async function loadSessions(silent = false) {
  const ownerId = store.state.userInfo.uuid;
  if (!ownerId) return;
  const version = ++loadVersion;
  const requestedRevision = store.state.unreadRevision;
  if (!silent) loading.value = true;
  failed.value = false;
  const baseUrl = store.state.backendUrl;
  const results = await Promise.allSettled(kinds.map(async (kind) => {
    const { data } = await axios.post(baseUrl + kind.path, { owner_id: ownerId });
    if (data.code !== 200) throw new Error(data.message);
    return { kind, rows: Array.isArray(data.data) ? data.data : [] };
  }));
  if (version !== loadVersion || ownerId !== store.state.userInfo.uuid) return;
  failed.value = results.some((result) => result.status === "rejected");
  items.value = results.flatMap((result) => {
    if (result.status !== "fulfilled") return [];
    const { kind, rows } = result.value;
    return rows.map((item) => {
      const contactId = item[kind.key + "_id"];
      store.commit("syncServerUnread", {
        accountId: ownerId,
        contactId,
        hasUnread: Boolean(item.has_unread),
        requestedRevision,
      });
      return {
        id: contactId,
        name: item[kind.key + "_name"] || "未命名会话",
        avatar: item.avatar?.startsWith("/") ? baseUrl + item.avatar : item.avatar,
        subtitle: kind.subtitle,
        hasMention: item.has_mention === true,
        kind: kind.key,
      };
    });
  });
  loading.value = false;
}

onMounted(() => loadSessions(false));
onBeforeUnmount(() => { loadVersion += 1; });
watch(() => store.state.sessionListVersion, () => {
  void loadSessions(true);
});
watch(() => store.state.userInfo.uuid, (uid, prev) => {
  if (uid && uid !== prev) void loadSessions(false);
});

const visibleItems = computed(() => {
  const needle = query.value.trim().toLowerCase();
  return items.value.filter((item) => {
    const kind = selectedKind.value;
    const matchesKind = kind === "all" || kind === item.kind || (kind === "unread" && hasUnread(item.id));
    return matchesKind && item.name.toLowerCase().includes(needle);
  });
});
</script>

<style scoped>
.session-brand {
  --talk-wordmark-width: 125px;
  align-self: flex-start;
  margin: 19px 0 0 19px;
}
.sidebar-heading {
  min-height: 0;
  align-items: flex-end;
  padding: 19px 18px 15px;
}
.sidebar-heading h2 {
  font-family: var(--talk-display);
  font-size: 31px;
  line-height: 1.15;
  letter-spacing: -.05em;
}
.sidebar-heading p { margin-top: 5px; font-size: 12px; color: var(--talk-muted); }
.sidebar-heading-action { width: 44px; height: 44px; background: var(--talk-peach); }
.sidebar-search { padding-inline: 16px; }
.sidebar-search .el-input { --el-input-height: 44px; }
.session-caption {
  display: flex;
  align-items: center;
  gap: 9px;
  padding: 3px 6px 6px;
  font-size: 11px;
  color: var(--talk-muted);
}
.session-caption::after { content: ""; height: 1px; flex: 1; background: var(--talk-line); }
.session-row {
  min-height: 65px;
  border: 1px solid transparent;
  margin-block: 3px;
}
.session-row.is-current { border-color: var(--talk-line); }
.session-row .el-avatar { border-radius: 13px; }
.session-row-copy { gap: 4px; }
.session-row-copy small { font-size: 12px; }
.session-row-copy .session-mention { color: var(--talk-accent-ink); font-weight: 700; }
.session-row-end {
  min-width: 17px;
  display: grid;
  justify-items: center;
}
.session-unread-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--talk-accent-ink);
}
.session-filters {
  display: flex;
  gap: 4px;
  margin: 10px 16px 2px;
}
.session-filters button {
  min-height: 36px;
  padding: 5px 9px;
  border: 1px solid transparent;
  border-radius: 8px;
  background: transparent;
  color: var(--talk-muted);
  cursor: pointer;
  font-size: 12px;
  font-weight: 600;
}
.session-filters button:hover { color: var(--talk-ink); }
.session-filters button[aria-pressed="true"] {
  background: var(--talk-peach);
  color: var(--talk-accent-ink);
}
@media (max-width: 760px) {
  .session-brand { margin-top: 14px; }
  .sidebar-heading { padding-block: 12px 14px; }
  .session-row-copy strong { font-size: 15px; }
  .session-filters button { min-height: 44px; padding-inline: 16px; }
}
</style>
