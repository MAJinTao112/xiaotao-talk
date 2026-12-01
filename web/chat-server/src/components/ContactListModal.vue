<template>
  <div class="workspace-sidebar contactlist-container">
    <header class="sidebar-heading">
      <h2>通讯录</h2>
      <TalkBrand class="sidebar-mobile-brand" />
    </header>
    <div class="contactlist-header">
      <el-input
        v-model="contactSearch"
        class="contact-search-input"
        placeholder="搜索联系人或群聊"
        aria-label="搜索联系人或群聊"
        clearable
        prefix-icon="Search"
      />
    </div>
    <div class="directory-actions" role="group" aria-label="通讯录操作">
      <button type="button" @click="showApplyContactModal"><el-icon aria-hidden="true"><Plus /></el-icon> 添加</button>
      <button type="button" @click="showCreateGroupModal"><el-icon aria-hidden="true"><UserFilled /></el-icon> 建群</button>
      <button type="button" @click="showNewContactModal"><el-icon aria-hidden="true"><Bell /></el-icon> 申请</button>
    </div>
    <div class="directory-dialogs">
        <SmallModal :isVisible="isNewContactModalVisible">
          <template v-slot:header>
            <div class="modal-header">
              <div class="modal-quit-btn-container">
                <button type="button" class="modal-quit-btn" aria-label="关闭好友申请" @click="quitNewContactModal">
                  <el-icon><Close /></el-icon>
                </button>
              </div>
              <div class="modal-header-title">
                <h3>新的朋友</h3>
              </div>
            </div>
          </template>
          <template v-slot:body>
            <div class="newcontact-modal-body">
              <el-scrollbar max-height="400px">
                <p v-if="!newContactList.length" class="sidebar-note">暂时没有好友申请。</p>
                <ul v-else class="newcontact-list" style="list-style-type: none">
                  <li
                    v-for="newContact in newContactList"
                    :key="newContact.contact_id"
                    class="newcontact-item"
                  >
                    <div
                      style="
                        display: flex;
                        align-items: center;
                        justify-content: center;
                      "
                    >
                      <img
                        :src="newContact.contact_avatar"
                        style="width: 30px; height: 30px; margin-right: 10px"
                      />

                      <el-tooltip
                        effect="customized"
                        :content="newContact.message"
                        placement="top"
                        hide-after="0"
                        enterable="false"
                      >
                        <div>
                          {{ newContact.contact_name }}
                        </div>
                      </el-tooltip>
                    </div>
                    <el-dropdown placement="right" trigger="click">
                      <el-button class="action-btn"> 去处理 </el-button>
                      <template #dropdown>
                        <el-dropdown-menu>
                          <el-dropdown-item
                            @click="handleAgree(newContact.contact_id)"
                            >同意</el-dropdown-item
                          >
                          <el-dropdown-item
                            @click="handleReject(newContact.contact_id)"
                          >
                            拒绝
                          </el-dropdown-item>
                          <el-dropdown-item
                            @click="handleBlack(newContact.contact_id)"
                          >
                            拉黑
                          </el-dropdown-item>
                        </el-dropdown-menu>
                      </template>
                    </el-dropdown>
                  </li>
                </ul>
              </el-scrollbar>
            </div>
          </template>
          <template v-slot:footer>
            <div class="newcontact-modal-footer"></div>
          </template>
        </SmallModal>
        <SmallModal :isVisible="isApplyContactModalVisible">
          <template v-slot:header>
            <div class="modal-header">
              <div class="modal-quit-btn-container">
                <button type="button" class="modal-quit-btn" aria-label="关闭添加窗口" @click="quitApplyContactModal">
                  <el-icon><Close /></el-icon>
                </button>
              </div>
              <div class="modal-header-title">
                <h3>添加用户/群聊</h3>
              </div>
            </div>
          </template>
          <template v-slot:body>
            <div class="modal-body">
              <el-form
                :model="applyContactReq"
                label-width="100px"
                class="apply-contact-form"
              >
                <el-form-item
                  prop="contact_id"
                  label="用户/群聊id"
                  :rules="[
                    {
                      required: true,
                      message: '此项为必填项',
                      trigger: 'blur',
                    },
                  ]"
                >
                  <el-input
                    v-model="applyContactReq.contact_id"
                    placeholder="请填写申请的用户/群聊id"
                  />
                </el-form-item>
                <el-form-item prop="message" label="申请消息">
                  <el-input
                    v-model="applyContactReq.message"
                    placeholder="选填，填写更容易通过"
                    type="textarea"
                    show-word-limit
                    maxlength="100"
                    :autosize="{ minRows: 3, maxRows: 3 }"
                  />
                </el-form-item>
              </el-form>
            </div>
          </template>
          <template v-slot:footer>
            <div class="modal-footer">
              <el-button
                class="modal-close-btn"
                @click="closeApplyContactModal"
              >
                完成
              </el-button>
            </div>
          </template>
        </SmallModal>
        <Modal :isVisible="isCreateGroupModalVisible">
          <template v-slot:header>
            <div class="modal-header">
              <div class="modal-quit-btn-container">
                <button type="button" class="modal-quit-btn" aria-label="关闭建群窗口" @click="quitCreateGroupModal">
                  <el-icon><Close /></el-icon>
                </button>
              </div>
              <div class="modal-header-title">
                <h3>创建群聊</h3>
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
              <div class="creatgroup-modal-body">
                <el-form
                  :model="createGroupReq"
                  label-width="80px"
                  class="demo-dynamic"
                >
                  <el-form-item
                    prop="name"
                    label="群名称"
                    :rules="[
                      {
                        required: true,
                        message: '此项为必填项',
                        trigger: 'blur',
                      },
                    ]"
                  >
                    <el-input
                      v-model="createGroupReq.name"
                      placeholder="必填"
                    />
                  </el-form-item>
                  <el-form-item prop="notice" label="群公告">
                    <el-input
                      v-model="createGroupReq.notice"
                      type="textarea"
                      show-word-limit
                      maxlength="500"
                      :autosize="{ minRows: 3, maxRows: 3 }"
                      placeholder="选填"
                    />
                  </el-form-item>
                  <el-form-item
                    prop="add_mode"
                    label="加群方式"
                    :rules="[
                      {
                        required: true,
                        message: '请选择加群方式',
                        trigger: 'change',
                      },
                    ]"
                  >
                    <el-radio-group v-model="createGroupReq.add_mode">
                      <el-radio :value="0">直接加入</el-radio>
                      <el-radio :value="1">群主审核</el-radio>
                    </el-radio-group>
                  </el-form-item>
                  <el-form-item prop="avatar" label="群头像">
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
            <div class="creategroup-modal-footer">
              <el-button class="modal-close-btn" @click="closeCreateGroupModal">
                完成
              </el-button>
            </div>
          </template>
        </Modal>
    </div>
    <div class="contactlist-body">
      <p v-if="directoryLoading" class="sidebar-note" role="status">正在加载通讯录…</p>
      <template v-else>
        <p v-if="directoryFailed" class="sidebar-note" role="status">
          部分列表未加载。<button type="button" class="text-action" @click="loadDirectory">重试</button>
        </p>
        <p v-if="contactSearch.trim() && !directoryHasMatches" class="sidebar-note">没有匹配的联系人或群聊。</p>
        <section v-for="section in directorySections" :key="section.title" class="session-section">
          <div class="session-section-title"><h3>{{ section.title }}</h3><span>{{ section.items.length }}</span></div>
          <p v-if="!section.items.length" class="directory-empty">{{ section.emptyLabel }}</p>
          <div v-for="item in section.items" :key="item.id" class="directory-row">
            <button type="button" class="session-row directory-contact" @click="section.open(item.raw)">
              <el-avatar :size="33" :src="item.avatar">{{ item.name.slice(0, 1) }}</el-avatar>
              <span class="session-row-copy"><strong>{{ item.name }}</strong></span>
              <el-icon v-if="section.kind === 'group'" class="session-row-arrow" aria-hidden="true"><ArrowRight /></el-icon>
            </button>
            <el-dropdown v-if="section.kind === 'user'" placement="bottom-end" trigger="click">
              <button type="button" class="directory-more" :aria-label="'管理 ' + item.name">
                <el-icon aria-hidden="true"><MoreFilled /></el-icon>
              </button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item @click="handleCancelBlack(item.raw)">解除拉黑</el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </div>
        </section>
      </template>
    </div>
  </div>
</template>

<script>
import { computed, onMounted, reactive, toRefs } from "vue";
import { useRouter } from "vue-router";
import { useStore } from "vuex";
import axios from "axios";
import { ElMessage } from "element-plus";
import Modal from "./Modal.vue";
import SmallModal from "./SmallModal.vue";
import TalkBrand from "./TalkBrand.vue";
export default {
  name: "ContactListModal",
  props: {
    isVisible: {
      type: Boolean,
      default: true,
    },
  },
  components: {
    Modal,
    SmallModal,
    TalkBrand,
  },
  setup() {
    const router = useRouter();
    const store = useStore();
    const data = reactive({
      chatMessage: "",
      chatName: "",
      userInfo: store.state.userInfo,
      contactSearch: "",
      createGroupReq: {
        owner_id: "",
        name: "",
        notice: "",
        add_mode: null,
        avatar: "",
      },
      isCreateGroupModalVisible: false,
      isApplyContactModalVisible: false,
      isNewContactModalVisible: false,
      contactUserList: [],
      myGroupList: [],
      myJoinedGroupList: [],
      directoryLoading: true,
      directoryFailed: false,
      applyContactReq: {
        owner_id: "",
        contact_id: "",
        message: "",
      },
      ownListReq: {
        owner_id: "",
      },
      newContactList: [],
      applyContent: "",
      uploadRef: null,
      uploadPath: store.state.backendUrl + "/message/uploadAvatar",
      fileList: [],
      cnt: 0,
    });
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
    const handleCreateGroup = async () => {
      try {
        data.createGroupReq.owner_id = data.userInfo.uuid;
        if (data.fileList.length > 0) {
          data.createGroupReq.avatar =
            "/static/avatars/" + data.fileList[0].name;
          console.log(data.createGroupReq.avatar);
          data.uploadRef.submit();
        }
        const { data: response } = await axios.post(
          store.state.backendUrl + "/group/createGroup",
          data.createGroupReq
        );
        if (response.code === 200) await loadDirectory();
      } catch (error) {
        console.error(error);
      }
    };
    const showCreateGroupModal = () => {
      data.isCreateGroupModalVisible = true;
    };
    const quitCreateGroupModal = () => {
      data.isCreateGroupModalVisible = false;
    };
    const closeCreateGroupModal = () => {
      if (data.createGroupReq.name == "") {
        ElMessage("请输入群聊名称");
        return;
      }
      if (data.createGroupReq.add_mode == null) {
        ElMessage("请选择加群方式");
        return;
      }
      data.isCreateGroupModalVisible = false;
      handleCreateGroup();
    };
    const showApplyContactModal = () => {
      data.isApplyContactModalVisible = true;
    };
    const quitApplyContactModal = () => {
      data.isApplyContactModalVisible = false;
    };
    const closeApplyContactModal = () => {
      if (data.applyContactReq.contact_id == "") {
        ElMessage.error("请输入申请用户/群组id");
        return;
      }
      if (data.applyContactReq.contact_id[0] == "G") {
        handleApplyGroup();
      } else {
        handleApplyContact();
      }
    };

    const showNewContactModal = () => {
      handleNewContactList();
    };

    const quitNewContactModal = () => {
      data.isNewContactModalVisible = false;
      data.newContactList = [];
    };
    const handleApplyGroup = async () => {
      try {
        let req = {
          group_id: data.applyContactReq.contact_id,
        };
        let rsp = await axios.post(
          store.state.backendUrl + "/group/checkGroupAddMode",
          req
        );
        if (rsp.data.code == 200) {
          if (rsp.data.data == 0) {
            // 直接加入
            handleEnterDirectly(data.applyContactReq.contact_id);
            return;
          }
        } else {
          ElMessage.error("申请失败");
          return;
        }
        data.applyContactReq.owner_id = data.userInfo.uuid;
        rsp = await axios.post(
          store.state.backendUrl + "/contact/applyContact",
          data.applyContactReq
        );
        console.log(rsp);
        if (rsp.data.code == 200) {
          if (rsp.data.message == "申请成功") {
            data.isApplyContactModalVisible = false;
            ElMessage.success("申请成功");
            return;
          } else {
            ElMessage.error(rsp.data.message);
          }
        } else {
          ElMessage.error("申请失败");
        }
      } catch (error) {
        console.error(error);
      }
    };
    const handleApplyContact = async () => {
      try {
        data.applyContactReq.owner_id = data.userInfo.uuid;
        const rsp = await axios.post(
          store.state.backendUrl + "/contact/applyContact",
          data.applyContactReq
        );
        console.log(rsp);
        if (rsp.data.code == 200) {
          if (rsp.data.message == "申请成功") {
            data.isApplyContactModalVisible = false;
            ElMessage.success("申请成功");
            return;
          }
        }
        ElMessage.error(rsp.data.message);
      } catch (error) {
        console.error(error);
      }
    };
    const endpoints = [
      { key: "contactUserList", path: "/contact/getUserList" },
      { key: "myGroupList", path: "/group/loadMyGroup" },
      { key: "myJoinedGroupList", path: "/contact/loadMyJoinedGroup" },
    ];
    const loadDirectory = async () => {
      data.directoryLoading = true;
      const { backendUrl } = store.state;
      const results = await Promise.allSettled(endpoints.map(async ({ key, path }) => {
        const { data: response } = await axios.post(backendUrl + path, { owner_id: data.userInfo.uuid });
        if (response.code !== 200) throw new Error(response.message);
        data[key] = Array.isArray(response.data) ? response.data : [];
      }));
      data.directoryFailed = results.some((result) => result.status === "rejected");
      data.directoryLoading = false;
    };
    onMounted(loadDirectory);

    const handleToChatUser = async (user) => {
      try {
        const req = {
          send_id: data.userInfo.uuid,
          receive_id: user.user_id,
        };
        const rsp = await axios.post(
          store.state.backendUrl + "/session/checkOpenSessionAllowed",
          req
        );
        if (rsp.data.code == 200) {
          if (rsp.data.data == true) {
            router.push("/chat/" + user.user_id);
          } else {
            ElMessage.warning(rsp.data.message);
            console.error(rsp.data.message);
          }
        } else {
          ElMessage.error(rsp.data.message);
          console.error(rsp.data.message);
        }
      } catch (error) {
        ElMessage.error(error);
        console.error(error);
      }
    };

    const handleToChatGroup = async (group) => {
      try {
        const req = {
          send_id: data.userInfo.uuid,
          receive_id: group.group_id,
        };
        const rsp = await axios.post(
          store.state.backendUrl + "/session/checkOpenSessionAllowed",
          req
        );
        if (rsp.data.code == 200) {
          if (rsp.data.data == true) {
            router.push("/chat/" + group.group_id);
          } else {
            ElMessage.warning(rsp.data.message);
            console.error(rsp.data.message);
          }
        } else {
          if (rsp.data.code == 400) {
            ElMessage.warning(rsp.data.message);
            console.error(rsp.data.message);
          } else {
            ElMessage.error(rsp.data.message);
            console.error(rsp.data.message);
          }
        }
      } catch (error) {
        console.error(error);
      }
    };

    const handleNewContactList = async () => {
      try {
        data.ownListReq.owner_id = data.userInfo.uuid;
        const rsp = await axios.post(
          store.state.backendUrl + "/contact/getNewContactList",
          data.ownListReq
        );
        console.log(rsp);
        if (rsp.data.code !== 200) {
          ElMessage.warning(rsp.data.message);
          return;
        }
        data.newContactList = rsp.data.data || [];
        for (let i = 0; i < data.newContactList.length; i++) {
          if (!data.newContactList[i].contact_avatar.startsWith("http")) {
            data.newContactList[i].contact_avatar =
              store.state.backendUrl + data.newContactList[i].contact_avatar;
          }
        }
        data.isNewContactModalVisible = true;
        console.log(rsp);
      } catch (error) {
        console.error(error);
      }
    };

    const handleAgree = async (contactId) => {
      try {
        const req = {
          owner_id: data.userInfo.uuid,
          contact_id: contactId,
        };
        const rsp = await axios.post(
          store.state.backendUrl + "/contact/passContactApply",
          req
        );
        console.log(rsp);
        if (rsp.data.code == 200) {
          ElMessage.success(rsp.data.message);
          data.newContactList = data.newContactList.filter(
            (c) => c.contact_id !== contactId
          );
          await loadDirectory();
        } else {
          ElMessage.error(rsp.data.message);
        }
      } catch (error) {
        console.error(error);
      }
    };
    const handleEnterDirectly = async (groupId) => {
      try {
        const req = {
          owner_id: groupId,
          contact_id: data.userInfo.uuid,
        };
        const rsp = await axios.post(
          store.state.backendUrl + "/group/enterGroupDirectly",
          req
        );
        console.log(rsp);
        if (rsp.data.code == 200) {
          ElMessage.success(rsp.data.message);
          data.isApplyContactModalVisible = false;
          await loadDirectory();
        } else {
          ElMessage.error(rsp.data.message);
        }
      } catch (error) {
        console.error(error);
      }
    };
    const handleReject = async (contactId) => {
      try {
        const req = {
          owner_id: data.userInfo.uuid,
          contact_id: contactId,
        };
        const rsp = await axios.post(
          store.state.backendUrl + "/contact/refuseContactApply",
          req
        );
        console.log(rsp);
        if (rsp.data.code == 200) {
          ElMessage.success(rsp.data.message);
          console.log(rsp.data.message);
          data.newContactList = data.newContactList.filter(
            (c) => c.contact_id !== contactId
          );
        } else if (rsp.data.code == 400) {
          ElMessage.warning(rsp.data.message);
          console.log(rsp.data.message);
        } else if (rsp.data.code == 500) {
          ElMessage.error(rsp.data.message);
          console.log(rsp.data.message);
        }
      } catch (error) {
        console.error(error);
      }
    };
    const handleBlack = async (contactId) => {
      try {
        const req = {
          owner_id: data.userInfo.uuid,
          contact_id: contactId,
        };
        const rsp = await axios.post(
          store.state.backendUrl + "/contact/blackApply",
          req
        );
        if (rsp.data.code == 200) {
          ElMessage.success(rsp.data.message);
          console.log(rsp.data.message);
          data.newContactList = data.newContactList.filter(
            (c) => c.contact_id !== contactId
          );
        } else if (rsp.data.code == 400) {
          ElMessage.warning(rsp.data.message);
          console.log(rsp.data.message);
        } else if (rsp.data.code == 500) {
          ElMessage.error(rsp.data.message);
          console.log(rsp.data.message);
        }
      } catch (error) {
        ElMessage.error(error);
        console.error(error);
      }
    };
    const handleCancelBlack = async (user) => {
      try {
        const req = {
          owner_id: data.userInfo.uuid,
          contact_id: user.user_id,
        };
        const rsp = await axios.post(
          store.state.backendUrl + "/contact/cancelBlackContact",
          req
        );
        if (rsp.data.code == 200) {
          ElMessage.success(rsp.data.message);
          console.log(rsp.data.message);
        } else if (rsp.data.code == 400) {
          ElMessage.warning(rsp.data.message);
          console.log(rsp.data.message);
        } else if (rsp.data.code == 500) {
          ElMessage.error(rsp.data.message);
          console.log(rsp.data.message);
        }
      } catch (error) {
        ElMessage.error(error);
        console.error(error);
      }
    };

    const directorySections = computed(() => {
      const needle = data.contactSearch.trim().toLowerCase();
      return [
        { title: "联系人", emptyLabel: "暂无联系人", items: data.contactUserList, kind: "user", open: handleToChatUser },
        { title: "我创建的群聊", emptyLabel: "还没有创建群聊", items: data.myGroupList, kind: "group", open: handleToChatGroup },
        { title: "我加入的群聊", emptyLabel: "还没有加入群聊", items: data.myJoinedGroupList, kind: "group", open: handleToChatGroup },
      ].map((section) => ({
        ...section,
        items: section.items.map((raw) => ({
          raw,
          id: raw[section.kind + "_id"],
          name: raw[section.kind + "_name"] || "未命名",
          avatar: raw.avatar?.startsWith("/") ? store.state.backendUrl + raw.avatar : raw.avatar,
        })).filter((item) => item.name.toLowerCase().includes(needle)),
      })).filter((section) => !needle || section.items.length);
    });
    const directoryHasMatches = computed(() => directorySections.value.some((section) => section.items.length));
    return {
      ...toRefs(data),
      directorySections,
      directoryHasMatches,
      loadDirectory,
      router,
      handleCreateGroup,
      showCreateGroupModal,
      closeCreateGroupModal,
      quitCreateGroupModal,
      showApplyContactModal,
      quitApplyContactModal,
      closeApplyContactModal,
      showNewContactModal,
      quitNewContactModal,
      handleToChatUser,
      handleToChatGroup,
      handleNewContactList,
      handleAgree,
      handleReject,
      handleCancelBlack,
      handleBlack,
      handleUploadSuccess,
      beforeFileUpload,
    };
  },
};
</script>

<style scoped>
.contactlist-header {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 0 14px;
}

.contact-search-input {
  flex: 1;
  min-width: 0;
}

.directory-actions { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 5px; margin: 11px 14px 0; }
.directory-actions button, .directory-more {
  border: 1px solid var(--talk-line);
  border-radius: 8px;
  background: var(--talk-paper);
  color: var(--talk-ink);
  cursor: pointer;
}
.directory-actions button { display: flex; align-items: center; justify-content: center; gap: 4px; padding: 7px 2px; font-size: 12px; font-weight: 600; }
.directory-actions button:first-child { background: var(--talk-peach); }
.directory-actions button:hover, .directory-more:hover { background: var(--talk-green); }
.directory-row { display: flex; align-items: center; gap: 4px; }
.directory-contact { flex: 1; border: 0; background: transparent; color: var(--talk-ink); text-align: start; cursor: pointer; }
.directory-more { display: grid; place-items: center; width: 31px; height: 31px; }
.directory-empty { padding: 6px 9px; color: var(--talk-muted); font-size: 12px; }

@media (max-width: 760px) {
  .directory-actions button, .directory-more { min-width: 44px; min-height: 44px; }
  .newcontact-list { max-width: 100%; }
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
  /*background-color:aqua;*/
}

.modal-body {
  height: 55%;
  width: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
}

.creatgroup-modal-body {
  height: 75%;
  width: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
}

.newcontact-modal-body {
  height: 70%;
  width: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
}

.newcontact-modal-footer {
  height: 10%;
  width: 100%;
  display: flex;
  justify-content: center;
  align-items: center;
}

.modal-footer {
  height: 25%;
  width: 100%;
  display: flex;
  justify-content: center;
  align-items: center;
}

.creategroup-modal-footer {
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

.newcontact-list {
  width: 280px;
  display: flex;
  flex-direction: column;
  align-items: center;
  font-family: var(--talk-body);
}

.newcontact-item {
  display: flex;
  flex-direction: row;
  justify-content: space-between;
  align-items: center;
  width: 100%;
  height: 40px;
}

.action-btn {
  background-color: var(--talk-peach);
  border: none;
  cursor: pointer;
  justify-content: center;
  align-items: center;
  font-family: var(--talk-body);
}

</style>
