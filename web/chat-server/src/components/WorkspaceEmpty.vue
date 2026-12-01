<script setup>
import TalkBrand from "./TalkBrand.vue";

defineProps({
  eyebrow: { type: String, required: true },
  title: { type: String, required: true },
  description: { type: String, required: true },
});
</script>

<template>
  <div class="workspace-empty">
    <div class="workspace-empty-panel">
      <div class="workspace-emblem" aria-hidden="true">
        <TalkBrand compact decorative />
      </div>
      <p class="workspace-kicker">{{ eyebrow }}</p>
      <h1>{{ title }}</h1>
      <p class="workspace-description">{{ description }}</p>
      <slot />
    </div>
  </div>
</template>

