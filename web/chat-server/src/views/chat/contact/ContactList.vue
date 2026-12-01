<template>
  <main class="chat-wrap workspace-overview">
    <div class="chat-window">
      <div class="chat-window-container">
        <aside class="aside-container">
          <NavigationModal />
          <ContactListModal />
        </aside>
        <section class="chat-container workspace-overview-content">
          <header class="workspace-topline"><TalkBrand /></header>
          <WorkspaceEmpty eyebrow="CONTACTS" title="找到想聊的人" description="从左侧选择联系人或群聊，开始聊天。" />
        </section>
      </div>
    </div>
  </main>
</template>

<script setup>
import NavigationModal from "@/components/NavigationModal.vue";
import ContactListModal from "@/components/ContactListModal.vue";
import TalkBrand from "@/components/TalkBrand.vue";
import WorkspaceEmpty from "@/components/WorkspaceEmpty.vue";
</script>
