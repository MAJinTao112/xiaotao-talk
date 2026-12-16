<script setup>
import { computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useStore } from 'vuex'
import TigerMascot from '@/components/TigerMascot.vue'

const route = useRoute()
const router = useRouter()
const store = useStore()
const mascotPlacement = computed(() => {
  if (!route.matched.length) return null
  return route.meta.public ? 'access' : 'workspace'
})

watch(() => store.state.userInfo.uuid, (userID, previousUserID) => {
  if (previousUserID && !userID && !route.meta.public) router.replace({ name: 'Login' })
})

watch(() => store.state.userInfo.uuid, (userID, _, onCleanup) => {
  if (!userID) return
  const refresh = () => {
    if (!document.hidden) void store.dispatch('refreshMomentBadge')
  }
  const timer = setInterval(refresh, 45000)
  document.addEventListener('visibilitychange', refresh)
  onCleanup(() => {
    clearInterval(timer)
    document.removeEventListener('visibilitychange', refresh)
  })
}, { immediate: true })
</script>

<template>
  <div class="talk-app" :class="{ 'talk-app--workspace': mascotPlacement === 'workspace' }">
    <RouterView />
    <TigerMascot v-if="mascotPlacement" :placement="mascotPlacement" />
  </div>
</template>

<style>
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box; /* 推荐使用，以确保布局计算的一致性 */
}
</style>
