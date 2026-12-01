<template>

  <div class="modal-overlay" v-if="isVisible">
    <div class="modal-content" role="dialog" aria-modal="true">
      <slot name="header">
      </slot>
      <slot name="body">
      </slot>
      <slot name="footer">
      </slot>
    </div>
  </div>
</template>

<script>
export default {
  name: "SmallModal",
  props: {
    isVisible: {
      type: Boolean,
      default: false,
    },
  },
};
</script>

<style scoped>
.modal-overlay {
  position: fixed;
  inset: 0;
  background-color: rgba(25, 38, 43, .52);
  display: flex;
  justify-content: center;
  align-items: center;
  z-index: 2000;
  padding: 20px;
}

.modal-content {
  background: var(--talk-paper);
  height: 300px;
  border-radius: 20px;
  width: min(100%, 350px);
  max-height: calc(100dvh - 40px);
  overflow: auto;
  border: 1px solid var(--talk-line);
  box-shadow: var(--talk-shadow);
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  
}


</style>
