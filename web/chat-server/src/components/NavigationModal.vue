<script setup>
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { useStore } from 'vuex'
import { ElMessage } from 'element-plus'
import TalkBrand from './TalkBrand.vue'

const router = useRouter()
const store = useStore()
const userInfo = computed(() => store.state.userInfo)
const momentUnread = computed(() => store.state.momentUnread)
const handleToManager = () => router.push({ name: 'Manager' })

async function logout() {
  try {
    await store.dispatch('logout')
    ElMessage.success('已退出登录')
  } catch (error) {
    if (error.response?.status !== 401) ElMessage.error('退出失败，请重试')
  }
}
</script>

<template>
  <nav class="navigation-bar" aria-label="主导航">
    <div class="up-bar">
      <RouterLink class="rail-brand" :to="{ name: 'SessionList' }" aria-label="xiaotao talk · 会话">
        <TalkBrand compact decorative />
      </RouterLink>
    </div>
    <div class="middle-bar">
      <el-tooltip
        effect="customized"
        content="会话聊天"
        placement="right"
        hide-after="0"
        enterable="false"
      >
        <RouterLink class="icon-btn" :class="{ 'is-current': $route.name === 'ContactChat' || $route.name === 'SessionList' }" :to="{ name: 'SessionList' }" aria-label="会话">
          <el-icon>
            <ChatRound />
          </el-icon>
          <span class="nav-label" aria-hidden="true">会话</span>
        </RouterLink>
      </el-tooltip>
      <el-tooltip
        effect="customized"
        content="通讯录管理"
        placement="right"
        hide-after="0"
        enterable="false"
      >
        <RouterLink class="icon-btn" exact-active-class="is-current" :to="{ name: 'ContactList' }" aria-label="通讯录">
          <el-icon>
            <User />
          </el-icon>
          <span class="nav-label" aria-hidden="true">通讯录</span>
        </RouterLink>
      </el-tooltip>
      <el-tooltip
        effect="customized"
        content="好友动态"
        placement="right"
        hide-after="0"
        enterable="false"
      >
        <RouterLink class="icon-btn" exact-active-class="is-current" :to="{ name: 'Moments' }" :aria-label="momentUnread ? `好友动态，${momentUnread} 条未读提醒` : '好友动态'">
          <el-icon class="moment-nav-icon">
            <Compass />
            <span v-if="momentUnread" class="moment-nav-dot" aria-hidden="true"></span>
          </el-icon>
          <span class="nav-label" aria-hidden="true">动态</span>
        </RouterLink>
      </el-tooltip>
    </div>
    <div class="down-bar">
      <el-tooltip
        effect="customized"
        content="我的主页"
        placement="right"
        hide-after="0"
        enterable="false"
      >
        <RouterLink class="icon-btn" exact-active-class="is-current" :to="{ name: 'OwnInfo' }" aria-label="我的资料">
          <el-avatar :src="userInfo.avatar" :size="34">{{ (userInfo.nickname || "我").slice(0, 1) }}</el-avatar>
          <span class="nav-label" aria-hidden="true">我的</span>
        </RouterLink>
      </el-tooltip>
      <el-tooltip
        effect="customized"
        content="设置"
        placement="right"
        hide-after="0"
        enterable="false"
      >
        <el-dropdown trigger="click" placement="right">
          <button type="button" class="icon-btn" aria-label="设置">
            <el-icon>
              <Setting />
            </el-icon>
            <span class="nav-label" aria-hidden="true">设置</span>
          </button>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item
                v-if="userInfo.is_admin == 1"
                @click="handleToManager"
              >
                管理员模式
              </el-dropdown-item>
              <el-dropdown-item @click="logout">退出登录</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </el-tooltip>
    </div>
  </nav>
</template>

<style scoped>
.moment-nav-icon { position: relative; }
.moment-nav-dot { position: absolute; top: -4px; right: -5px; width: 9px; height: 9px; border-radius: 50%; background: #c44035; box-shadow: 0 0 0 2px #fff8f0; }
</style>
