<template>
  <main class="chat-wrap workspace-overview">
    <div class="chat-window">
      <div class="chat-window-container">
        <aside class="aside-container">
          <NavigationModal />
          <SessionSidebar />
        </aside>
        <section class="chat-container workspace-overview-content">
          <header class="workspace-topline"><TalkBrand /></header>
          <WorkspaceEmpty eyebrow="MESSAGES" title="开始一段对话" description="选择一个已有会话，或从通讯录找一位朋友。">
            <RouterLink :to="{ name: 'ContactList' }" class="workspace-action">
              打开通讯录 <el-icon aria-hidden="true"><ArrowRight /></el-icon>
            </RouterLink>
          </WorkspaceEmpty>
        </section>
      </div>
    </div>
  </main>
</template>

<script>
import NavigationModal from "@/components/NavigationModal.vue";
import SessionSidebar from "@/components/SessionSidebar.vue";
import TalkBrand from "@/components/TalkBrand.vue";
import WorkspaceEmpty from "@/components/WorkspaceEmpty.vue";

export default {
  name: "SessionList",
  components: { NavigationModal, SessionSidebar, TalkBrand, WorkspaceEmpty },
};
</script>
