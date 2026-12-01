<script setup>
import TalkBrand from "./TalkBrand.vue";

defineProps({
  eyebrow: { type: String, required: true },
  title: { type: String, required: true },
  description: { type: String, required: true },
});
</script>

<template>
  <main class="auth-layout">
    <div class="auth-orbit" aria-hidden="true"><span></span><span></span></div>
    <div class="auth-stack">
      <TalkBrand class="auth-wordmark" />
      <section class="auth-card" aria-labelledby="auth-title">
        <header class="auth-form-heading">
          <p class="auth-kicker">{{ eyebrow }}</p>
          <h1 id="auth-title">{{ title }}</h1>
          <p>{{ description }}</p>
        </header>
        <slot />
        <nav class="auth-links" aria-label="账号入口">
          <slot name="links" />
        </nav>
      </section>
    </div>
  </main>
</template>

<style scoped>
.auth-stack {
  display: grid;
  justify-items: center;
  gap: 12px;
  width: min(100%, 560px);
}

.auth-wordmark {
  --talk-wordmark-width: 354px;
}
@media (max-width: 760px) {
  .auth-wordmark { --talk-wordmark-width: 280px; }
}
</style>
