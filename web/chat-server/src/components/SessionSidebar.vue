<template>
  <section class="workspace-sidebar sessionlist-container" aria-label="会话列表">
    <header class="sidebar-heading">
      <h2>会话</h2>
      <TalkBrand class="sidebar-mobile-brand" />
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
      <p v-if="loading" class="sidebar-note" role="status">正在加载会话…</p>
      <div v-else>
        <RouterLink
          v-for="item in visibleItems"
          :key="item.id"
          :to="{ name: 'ContactChat', params: { id: item.id } }"
          class="session-row"
          exact-active-class="is-current"
        >
          <el-avatar :size="40" :src="item.avatar">{{ item.name.slice(0, 1) }}</el-avatar>
          <span class="session-row-copy">
            <strong>{{ item.name }}</strong>
            <small>{{ item.subtitle }}</small>
          </span>
          <el-icon class="session-row-arrow" aria-hidden="true"><ArrowRight /></el-icon>
        </RouterLink>
        <p v-if="failed && !visibleItems.length" class="sidebar-note" role="status">
          无法加载会话。<button type="button" class="text-action" @click="loadSessions">重试</button>
        </p>
        <p v-else-if="!visibleItems.length" class="sidebar-note">
          {{ query.trim() ? "没有匹配的会话。" : selectedKind === "all" ? "还没有会话，可从通讯录开始聊天。" : "暂无此类会话。" }}
        </p>
        <p v-else-if="failed" class="sidebar-note" role="status">部分会话未加载。<button type="button" class="text-action" @click="loadSessions">重试</button></p>
      </div>
    </div>
  </section>
</template>

<script setup>
import axios from "axios";
import { computed, onMounted, shallowRef } from "vue";
import { useStore } from "vuex";
import { Plus } from "@element-plus/icons-vue";
import TalkBrand from "./TalkBrand.vue";

const kinds = [
  { key: "user", title: "私聊", subtitle: "一对一会话", path: "/session/getUserSessionList" },
  { key: "group", title: "群聊", subtitle: "群组会话", path: "/session/getGroupSessionList" },
];

const store = useStore();
const query = shallowRef("");
const selectedKind = shallowRef("all");
const filters = [{ key: "all", title: "全部" }, ...kinds];
const sections = shallowRef([]);
const loading = shallowRef(true);
const failed = shallowRef(false);

async function loadSessions() {
  loading.value = true;
  failed.value = false;
  const baseUrl = store.state.backendUrl;
  const results = await Promise.allSettled(kinds.map(async (kind) => {
    const { data } = await axios.post(baseUrl + kind.path, { owner_id: store.state.userInfo.uuid });
    if (data.code !== 200) throw new Error(data.message);
    return {
      ...kind,
      items: (Array.isArray(data.data) ? data.data : []).map((item) => ({
        id: item[kind.key + "_id"],
        name: item[kind.key + "_name"] || "未命名会话",
        avatar: item.avatar?.startsWith("/") ? baseUrl + item.avatar : item.avatar,
            subtitle: kind.subtitle,
      })),
    };
  }));
  failed.value = results.some((result) => result.status === "rejected");
  sections.value = results.filter((result) => result.status === "fulfilled").map((result) => result.value);
  loading.value = false;
}

onMounted(loadSessions);
const visibleItems = computed(() => {
  const needle = query.value.trim().toLowerCase();
  return sections.value
    .filter((section) => selectedKind.value === "all" || section.key === selectedKind.value)
    .flatMap((section) => section.items.filter((item) => item.name.toLowerCase().includes(needle)));
});
</script>

<style scoped>
.session-filters {
  display: flex;
  gap: 5px;
  margin: 12px 15px 0;
  padding-bottom: 9px;
  border-bottom: 1px solid var(--talk-line);
}
.session-filters button {
  min-height: 32px;
  padding: 5px 12px;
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
  .session-filters button { min-height: 44px; padding-inline: 16px; }
}
</style>
