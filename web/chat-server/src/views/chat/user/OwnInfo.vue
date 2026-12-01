<template>
  <main class="chat-wrap workspace-profile">
    <div class="chat-window">
      <el-container class="chat-window-container">
        <el-aside class="aside-container">
          <NavigationModal />
          <ContactListModal />
        </el-aside>
        <section class="chat-container">
          <header class="workspace-topline"><TalkBrand /></header>
          <div class="profile-content">
            <p class="workspace-kicker">PROFILE</p>
            <h1>个人资料</h1>
            <div class="profile-card">
              <div class="profile-header">
                <el-avatar :size="60" :src="userInfo.avatar">{{ (userInfo.nickname || "我").slice(0, 1) }}</el-avatar>
                <div>
                  <h2>{{ userInfo.nickname || "未设置昵称" }}</h2>
                  <p>{{ userInfo.signature || "还没有填写个性签名" }}</p>
                </div>
                <el-button @click="showMyInfoModal"><el-icon><Edit /></el-icon> 编辑资料</el-button>
              </div>
              <dl class="profile-details">
                <div><dt>用户 ID</dt><dd>{{ userInfo.uuid }}</dd></div>
                <div><dt>手机号</dt><dd>{{ userInfo.telephone || "未填写" }}</dd></div>
                <div><dt>邮箱</dt><dd>{{ userInfo.email || "未填写" }}</dd></div>
                <div><dt>性别</dt><dd>{{ userInfo.gender === 0 ? "男" : userInfo.gender === 1 ? "女" : "未填写" }}</dd></div>
                <div><dt>生日</dt><dd>{{ userInfo.birthday || "未填写" }}</dd></div>
                <div><dt>加入 xiaotao talk</dt><dd>{{ userInfo.created_at || "—" }}</dd></div>
              </dl>
            </div>
          </div>
        </section>
        <Modal :isVisible="isMyInfoModalVisible">
          <template v-slot:header>
            <div class="modal-header">
              <div class="modal-quit-btn-container">
                <button class="modal-quit-btn" @click="quitMyInfoModal">
                  <el-icon><Close /></el-icon>
                </button>
              </div>
              <div class="modal-header-title">
                <h3>修改主页</h3>
              </div>
            </div>
          </template>
          <template v-slot:body>
            <el-scrollbar
              max-height="300px"
              style="
                width: 400px;
                display: flex;
                align-items: center;
                justify-content: center;
                margin-top: 20px;
              "
            >
              <div class="modal-body">
                <el-form ref="formRef" :model="updateInfo" label-width="70px">
                  <el-form-item
                    prop="nickname"
                    label="昵称"
                    :rules="[
                      {
                        min: 3,
                        max: 10,
                        message: '昵称长度在 3 到 10 个字符',
                        trigger: 'blur',
                      },
                    ]"
                  >
                    <el-input
                      v-model="updateInfo.nickname"
                      placeholder="选填"
                    />
                  </el-form-item>
                  <el-form-item prop="email" label="邮箱">
                    <el-input v-model="updateInfo.email" placeholder="选填" />
                  </el-form-item>
                  <el-form-item prop="birthday" label="生日">
                    <el-input
                      v-model="updateInfo.birthday"
                      placeholder="选填，格式为2024.1.1"
                    />
                  </el-form-item>
                  <el-form-item prop="signature" label="个性签名">
                    <el-input
                      v-model="updateInfo.signature"
                      placeholder="选填"
                    />
                  </el-form-item>
                  <el-form-item prop="avatar" label="头像">
                    <el-upload
                      v-model:file-list="fileList"
                      ref="uploadRef"
                      :auto-upload="false"
                      :action="uploadPath"
                      :on-success="handleUploadSuccess"
                      :before-upload="beforeFileUpload"
                    >
                      <template #trigger>
                        <el-button
                          style="background-color: var(--talk-peach)"
                          >上传图片</el-button
                        >
                      </template>
                    </el-upload>
                  </el-form-item>
                </el-form>
              </div>
            </el-scrollbar>
          </template>
          <template v-slot:footer>
            <div class="modal-footer">
              <el-button class="modal-close-btn" @click="closeMyInfoModal">
                完成
              </el-button>
            </div>
          </template>
        </Modal>
      </el-container>
    </div>
  </main>
</template>

<script>
import { reactive, toRefs } from "vue";
import { useStore } from "vuex";
import axios from "axios";
import { useRouter } from "vue-router";
import Modal from "@/components/Modal.vue";
import { checkEmailValid } from "@/assets/js/valid.js";
import NavigationModal from "@/components/NavigationModal.vue";
import TalkBrand from "@/components/TalkBrand.vue";
import ContactListModal from "@/components/ContactListModal.vue";
import { ElMessage } from "element-plus";
export default {
  name: "OwnInfo",
  components: {
    Modal,
    ContactListModal,
    NavigationModal,
    TalkBrand,
  },
  setup() {
    const router = useRouter();
    const store = useStore();
    const data = reactive({
      userInfo: store.state.userInfo,
      updateInfo: {
        uuid: "",
        nickname: "",
        email: "",
        birthday: "",
        signature: "",
        avatar: "",
      },
      isMyInfoModalVisible: false,
      ownListReq: {
        owner_id: "",
      },
      uploadRef: null,
      uploadPath: store.state.backendUrl + "/message/uploadAvatar",
      fileList: [],
      cnt: 0,
    });
    const showMyInfoModal = () => {
      data.isMyInfoModalVisible = true;
    };
    const closeMyInfoModal = async () => {
      console.log(data.fileList);
      if (
        data.updateInfo.nickname == "" &&
        data.fileList.length == 0 &&
        data.updateInfo.email == "" &&
        data.updateInfo.birthday == "" &&
        data.updateInfo.signature == ""
      ) {
        ElMessage("请至少修改一项");
        return;
      }
      if (data.updateInfo.nickname != "") {
        if (
          data.updateInfo.nickname.length < 3 ||
          data.updateInfo.nickname.length > 10
        ) {
          return;
        }
      }
      if (data.updateInfo.email != "") {
        if (!checkEmailValid(data.updateInfo.email)) {
          ElMessage("请输入有效的邮箱。");
          return;
        }
      }
      if (data.updateInfo.nickname != "") {
        data.userInfo.nickname = data.updateInfo.nickname;
      }
      if (data.updateInfo.email != "") {
        data.userInfo.email = data.updateInfo.email;
      }
      if (data.fileList.length != 0) {
        try {
          data.updateInfo.avatar = "/static/avatars/" + data.fileList[0].name;
          console.log(data.updateInfo.avatar);
          data.userInfo.avatar = store.state.backendUrl + data.updateInfo.avatar;
          store.commit("setUserInfo", data.userInfo);
          data.uploadRef.submit();
        } catch (error) {
          console.log(error);
        }
      }

      if (data.updateInfo.birthday != "") {
        data.userInfo.birthday = data.updateInfo.birthday;
      }
      if (data.updateInfo.signature != "") {
        data.userInfo.signature = data.updateInfo.signature;
      }
      data.isMyInfoModalVisible = false;
      data.fileList = [];
      data.cnt = 0;
      data.updateInfo.uuid = data.userInfo.uuid;
      store.commit("setUserInfo", data.userInfo);
      try {
        const rsp = await axios.post(
          store.state.backendUrl + "/user/updateUserInfo",
          data.updateInfo
        );
        console.log(rsp);
        if (rsp.data.code == 200) {
          ElMessage.success(rsp.data.message);
        } else if (rsp.data.code == 400) {
          ElMessage.error(rsp.data.message);
        } else if (rsp.data.code == 500) {
          ElMessage.error(rsp.data.message);
        }
      } catch (error) {
        console.log(error);
      }
      router.go(0);
    };
    const quitMyInfoModal = () => {
      data.isMyInfoModalVisible = false;
      data.fileList = [];
      data.cnt = 0;
    };
    const handleUploadSuccess = () => {
      ElMessage.success("头像上传成功");
      data.fileList = [];
    };
    const beforeFileUpload = (file) => {
      console.log("上传前file====>", file);
      console.log(data.fileList);
      console.log(file);
      if (data.fileList.length > 1) {
        ElMessage.error("只能上传一张头像");
        return false;
      }
      const isLt50M = file.size / 1024 / 1024 < 50;
      if (!isLt50M) {
        ElMessage.error("上传头像图片大小不能超过 50MB!");
        return false;
      }
    };
    return {
      ...toRefs(data),
      router,
      showMyInfoModal,
      closeMyInfoModal,
      quitMyInfoModal,
      handleUploadSuccess,
      beforeFileUpload,
    };
  },
};
</script>

<style scoped>
.profile-content { flex: 1; min-height: 0; overflow: auto; width: min(100%, 900px); padding: clamp(25px, 4vw, 56px); margin-inline: auto; }
.profile-content h1 { font-size: clamp(30px, 4vw, 42px); margin: 5px 0 20px; letter-spacing: -.06em; }
.profile-card { border: 1px solid var(--talk-line); border-radius: 15px; overflow: hidden; }
.profile-header { display: flex; align-items: center; gap: 14px; padding: 22px; background: var(--talk-wash); }
.profile-header > div { flex: 1; min-width: 0; }
.profile-header h2 { font-size: 21px; overflow-wrap: anywhere; }
.profile-header p { color: var(--talk-muted); font-size: 13px; margin-top: 4px; overflow-wrap: anywhere; }
.profile-header .el-icon { margin-right: 4px; }
.profile-details { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); }
.profile-details > div { padding: 14px 22px; border-top: 1px solid var(--talk-line); }
.profile-details dt { color: var(--talk-muted); font-size: 12px; }
.profile-details dd { font-size: 14px; font-weight: 600; margin-top: 5px; overflow-wrap: anywhere; }

@media (max-width: 760px) {
  .profile-content { padding: 18px 14px 24px; }
  .profile-header { display: grid; grid-template-columns: auto minmax(0, 1fr); padding: 16px; gap: 10px; }
  .profile-header .el-button { grid-column: 1 / -1; margin: 0; width: 100%; min-height: 44px; }
  .profile-details { grid-template-columns: 1fr; }
  .profile-details > div { padding-inline: 16px; }
}

h3 {
  font-family: var(--talk-body);
  color: rgb(69, 69, 68);
}

.modal-quit-btn-container {
  height: 30%;
  width: 100%;
  display: flex;
  flex-direction: row-reverse;
}

.modal-quit-btn {
  background-color: rgba(255, 255, 255, 0);
  color: rgb(229, 25, 25);
  padding: 15px;
  border: none;
  cursor: pointer;
  position: fixed;
  justify-content: center;
  align-items: center;
}

.modal-header {
  height: 20%;
  width: 100%;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
}

.modal-body {
  height: 100%;
  width: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
}

.modal-footer {
  height: 20%;
  width: 100%;
  display: flex;
  justify-content: center;
  align-items: center;
}

.modal-header-title {
  height: 70%;
  width: 100%;
  display: flex;
  justify-content: center;
  align-items: center;
}

h2 {
  margin-bottom: 20px;
  font-family: var(--talk-body);
}

.el-menu {
  background-color: var(--talk-peach);
  width: 101%;
}

.el-menu-item {
  background-color: rgb(255, 255, 255);
  height: 45px;
}
</style>
