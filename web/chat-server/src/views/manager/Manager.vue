<template>
  <main class="chat-wrap workspace-manager">
    <div class="chat-window">
      <div class="chat-window-container manager-shell">
        <header class="workspace-topline manager-topline">
          <TalkBrand />
          <RouterLink class="workspace-action" :to="{ name: 'SessionList' }">
            <el-icon aria-hidden="true"><ArrowLeft /></el-icon> 返回会话
          </RouterLink>
        </header>
        <div class="manager-content">
          <p class="workspace-kicker">ADMINISTRATION</p>
          <h1>管理台</h1>
          <p class="manager-intro">管理 xiaotao talk 的用户、管理员和群聊。</p>
          <div v-if="!selectedSection" class="manager-grid">
            <section class="manager-panel">
              <div class="manager-icon"><el-icon><User /></el-icon></div>
              <h2>用户管理</h2>
              <el-button @click="selectSection('disableUser')">启用 / 禁用用户</el-button>
              <el-button @click="selectSection('setAdmin')">设置管理员</el-button>
              <el-button @click="selectSection('deleteUser')">删除用户</el-button>
            </section>
            <section class="manager-panel">
              <div class="manager-icon"><el-icon><ChatLineRound /></el-icon></div>
              <h2>群聊管理</h2>
              <el-button @click="selectSection('disableGroup')">启用 / 禁用群聊</el-button>
              <el-button @click="selectSection('deleteGroup')">解散群聊</el-button>
            </section>
          </div>
          <section v-else class="manager-table-panel" aria-label="管理表格">
            <header class="manager-table-heading">
              <h2>{{ selectedSection.title }}</h2>
              <el-button @click="selectSection('')">所有管理选项</el-button>
            </header>
            <div class="manager-table-body">
              <component :is="selectedSection.view" :isVisible="true" />
            </div>
          </section>
        </div>
      </div>
    </div>
  </main>
</template>

<script>
import { computed, ref } from "vue";
import TalkBrand from "@/components/TalkBrand.vue";
import DisableUserModal from "@/components/DisableUserModal.vue";
import DeleteUserModal from "@/components/DeleteUserModal.vue";
import SetAdminModal from "@/components/SetAdminModal.vue";
import DeleteGroupModal from "@/components/DeleteGroupModal.vue";
import DisableGroupModal from "@/components/DisableGroupModal.vue";

const sections = {
  disableUser: { title: "启用 / 禁用用户", view: DisableUserModal },
  deleteUser: { title: "删除用户", view: DeleteUserModal },
  setAdmin: { title: "设置管理员", view: SetAdminModal },
  deleteGroup: { title: "解散群聊", view: DeleteGroupModal },
  disableGroup: { title: "启用 / 禁用群聊", view: DisableGroupModal },
};

export default {
  name: "ManagerView",
  components: { TalkBrand },
  setup() {
    const selection = ref("");
    const selectedSection = computed(() => sections[selection.value]);
    function selectSection(key) {
      selection.value = key;
    }
    return { selectedSection, selectSection };
  },
};
</script>

<style scoped>
.manager-shell { flex-direction: column; }
.manager-topline { justify-content: space-between; flex-shrink: 0; }
.manager-topline .workspace-action { margin-top: 0; }
.manager-content { flex: 1; overflow: auto; padding: clamp(28px, 5vw, 72px); width: min(100%, 1060px); margin-inline: auto; }
.manager-content h1 { margin-top: 7px; font-size: clamp(32px, 4vw, 48px); line-height: 1.2; letter-spacing: -.06em; }
.manager-intro { margin-top: 9px; color: var(--talk-muted); }
.manager-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 18px; margin-top: 30px; }
.manager-panel { display: flex; flex-direction: column; align-items: flex-start; gap: 8px; padding: 21px; border: 1px solid var(--talk-line); border-radius: 16px; background: var(--talk-wash); }
.manager-icon { display: grid; place-items: center; width: 40px; height: 40px; border-radius: 11px; background: var(--talk-peach); font-size: 20px; }
.manager-panel h2 { margin: 3px 0 8px; font-size: 19px; }
.manager-panel .el-button { width: 100%; justify-content: flex-start; margin-left: 0; }
.manager-table-panel { display: flex; flex-direction: column; height: min(450px, 58vh); min-height: 260px; margin-top: 22px; border: 1px solid var(--talk-line); border-radius: 15px; overflow: hidden; }
.manager-table-heading { display: flex; flex-shrink: 0; align-items: center; justify-content: space-between; padding: 10px 16px; background: var(--talk-wash); }
.manager-table-heading h2 { font-size: 17px; }
.manager-table-body { flex: 1; min-height: 0; }

@media (max-width: 760px) {
  .manager-content { padding: 20px 14px max(20px, env(safe-area-inset-bottom)); }
  .manager-grid { grid-template-columns: 1fr; margin-top: 20px; }
  .manager-panel .el-button, .manager-topline .workspace-action { min-height: 44px; }
}
</style>
