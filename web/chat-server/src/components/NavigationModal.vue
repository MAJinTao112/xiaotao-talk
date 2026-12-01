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

<script>
import { useRouter } from "vue-router";
import { useStore } from "vuex";
import { ElMessage } from "element-plus";
import { computed } from "vue";
import axios from "axios";
import TalkBrand from "./TalkBrand.vue";
export default {
  name: "NavigationModal",
  components: { TalkBrand },
  setup() {
    const router = useRouter();
    const store = useStore();
    const userInfo = computed(() => store.state.userInfo);

    const handleToManager = () => {
      router.push("/manager");
    };
    const logout = async () => {
      const req = {
        owner_id: userInfo.value.uuid,
      };
      store.commit("cleanUserInfo");
      const rsp = await axios.post(
        store.state.backendUrl + "/user/wsLogout",
        req
      );
      if (rsp.data.code == 200) {
        router.push("/login");
        ElMessage.success(rsp.data.message);
      } else {
        ElMessage.error(rsp.data.message);
      }
    };
    return {
      userInfo,
      logout,
      handleToManager,
    };
  },
};
</script>
