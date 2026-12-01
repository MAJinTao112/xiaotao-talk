<script setup>
defineProps({
  compact: Boolean,
  decorative: Boolean,
});

const markUrl = `${process.env.BASE_URL}xiaotao-emblem.png`;
const wordmarkUrl = `${process.env.BASE_URL}xiaotao-wordmark.jpg`;
</script>

<template>
  <img
    class="talk-brand"
    :class="compact ? 'talk-brand--mark' : 'talk-brand--wordmark'"
    :src="compact ? markUrl : wordmarkUrl"
    :width="compact ? 160 : 1086"
    :height="compact ? 160 : 362"
    :alt="decorative ? '' : 'xiaotao talk'"
  />
</template>

<style scoped>
.talk-brand {
  display: block;
  flex: none;
  max-width: 100%;
  height: auto;
  object-fit: contain;
}
.talk-brand--mark { width: var(--talk-mark-width, 44px); }
.talk-brand--wordmark {
  width: var(--talk-wordmark-width, 164px);
  mix-blend-mode: multiply;
}
</style>
