<template>
  <main class="chat-wrap workspace-chat">
    <div class="chat-window">
      <el-container class="chat-window-container">
        <el-aside class="aside-container">
          <NavigationModal />
          <SessionSidebar />
        </el-aside>
        <el-container class="chat-container">
          <el-header class="conversation-header">
            <RouterLink class="conversation-back" :to="{ name: 'SessionList' }" aria-label="返回会话">
              <el-icon aria-hidden="true"><ArrowLeft /></el-icon>
            </RouterLink>
            <div class="chat-title">
              <el-avatar :size="42" :src="contactInfo.contact_avatar">{{ (contactInfo.contact_name || "聊").slice(0, 1) }}</el-avatar>
              <div class="chat-heading">
                <h1 class="chat-name">{{ contactInfo.contact_name || "会话" }}</h1>
                <p class="chat-subtitle">{{ conversationSubtitle }}</p>
              </div>
            </div>
            <div class="chat-title-right">
              <button
                v-if="contactInfo.contact_id.startsWith('U')"
                type="button"
                class="call-trigger"
                aria-haspopup="dialog"
                aria-label="音视频通话"
                title="音视频通话"
                @click="openCallPanel"
              >
                <el-icon aria-hidden="true"><VideoCamera /></el-icon>
                <span>音视频通话</span>
              </button>
              <Modal :isVisible="isUserContactInfoModalVisible">
                <template v-slot:header>
                  <div class="userinfo-modal-quit-btn-container">
                    <button
                      class="userinfo-modal-quit-btn"
                      @click="quitUserContactInfoModal"
                    >
                      <el-icon><Close /></el-icon>
                    </button>
                  </div>
                  <div class="userinfo-modal-header-title">
                    <h3>个人主页</h3>
                  </div>
                </template>
                <template v-slot:body>
                  <el-descriptions
                    direction="vertical"
                    border
                    class="modal-list"
                    size="small"
                  >
                    <el-descriptions-item
                      :rowspan="2"
                      :width="120"
                      label="头像"
                      align="center"
                    >
                      <el-image
                        style="width: 100px; height: 100px"
                        :src="contactInfo.contact_avatar"
                      />
                    </el-descriptions-item>
                    <el-descriptions-item label="Id" :width="140">{{
                      contactInfo.contact_id
                    }}</el-descriptions-item>
                    <el-descriptions-item label="性别">{{
                      contactInfo.contact_gender == 0 ? "男" : "女"
                    }}</el-descriptions-item>
                    <el-descriptions-item label="电话号码">{{
                      contactInfo.contact_phone
                    }}</el-descriptions-item>
                    <el-descriptions-item label="昵称">{{
                      contactInfo.contact_name
                    }}</el-descriptions-item>

                    <el-descriptions-item label="邮箱" :span="2">
                      <div style="height: 30px">
                        {{ contactInfo.contact_email }}
                      </div></el-descriptions-item
                    >

                    <el-descriptions-item label="生日" :span="1" :width="140"
                      >{{ contactInfo.contact_birthday }}
                    </el-descriptions-item>
                    <el-descriptions-item label="个性签名">
                      <div style="height: 70px">
                        {{ contactInfo.contact_signature }}
                      </div>
                    </el-descriptions-item>
                  </el-descriptions>
                </template>
              </Modal>
              <Modal :isVisible="isGroupContactInfoModalVisible">
                <template v-slot:header>
                  <div class="groupcontactinfo-modal-quit-btn-container">
                    <button
                      class="groupcontactinfo-modal-quit-btn"
                      @click="quitGroupContactInfoModal"
                    >
                      <el-icon><Close /></el-icon>
                    </button>
                  </div>
                  <div class="groupcontactinfo-modal-header-title">
                    <h3>群聊主页</h3>
                  </div>
                </template>
                <template v-slot:body>
                  <el-descriptions
                    direction="vertical"
                    border
                    class="modal-list"
                    size="small"
                  >
                    <el-descriptions-item
                      :rowspan="2"
                      :width="120"
                      label="头像"
                      align="center"
                    >
                      <el-image
                        style="width: 100px; height: 100px"
                        :src="contactInfo.contact_avatar"
                      />
                    </el-descriptions-item>
                    <el-descriptions-item label="Id" :width="140">{{
                      contactInfo.contact_id
                    }}</el-descriptions-item>
                    <el-descriptions-item label="群人数">{{
                      contactInfo.contact_member_cnt
                    }}</el-descriptions-item>
                    <el-descriptions-item label="群主id">{{
                      contactInfo.contact_owner_id
                    }}</el-descriptions-item>
                    <el-descriptions-item label="入群方式" :width="140"
                      >{{
                        contactInfo.contact_add_mode == 0
                          ? "直接加入"
                          : "群主审核"
                      }}
                    </el-descriptions-item>
                    <el-descriptions-item label="群名称" :span="3">{{
                      contactInfo.contact_name
                    }}</el-descriptions-item>
                    <el-descriptions-item label="群公告" :span="3">
                      <div style="height: 70px">
                        {{ contactInfo.contact_notice }}
                      </div>
                    </el-descriptions-item>
                  </el-descriptions>
                </template>
              </Modal>
              <el-dropdown placement="bottom" trigger="click">
                <button type="button" class="setting-btn" aria-label="会话选项">
                  <el-icon><MoreFilled /></el-icon>
                </button>
                <template #dropdown>
                  <el-dropdown-menu v-if="contactInfo.contact_id[0] === 'U'">
                    <el-dropdown-item @click="showUserContactInfoModal">
                      个人信息
                    </el-dropdown-item>

                    <el-dropdown-item @click="preToDeleteSession"
                      >删除该会话</el-dropdown-item
                    >
                    <el-dropdown-item @click="preToDeleteContact"
                      >删除联系人</el-dropdown-item
                    >
                    <el-dropdown-item @click="preToBlackContact"
                      >拉黑联系人</el-dropdown-item
                    >
                  </el-dropdown-menu>
                  <el-dropdown-menu
                    v-else-if="contactInfo.contact_id[0] === 'G'"
                  >
                    <el-dropdown-item @click="showGroupContactInfoModal"
                      >群聊信息</el-dropdown-item
                    >
                    <el-dropdown-item
                      v-if="contactInfo.contact_owner_id == userInfo.uuid"
                      @click="showUpdateGroupInfoModal"
                    >
                      修改群聊信息
                    </el-dropdown-item>
                    <el-dropdown-item
                      v-if="contactInfo.contact_owner_id == userInfo.uuid"
                      @click="showRemoveGroupMemberModal"
                    >
                      移除群组人员
                    </el-dropdown-item>
                    <el-dropdown-item
                      v-if="contactInfo.contact_owner_id == userInfo.uuid"
                      @click="showAddGroupModal"
                      >加群申请</el-dropdown-item
                    >
                    <el-dropdown-item @click="preToDeleteSession"
                      >删除该会话</el-dropdown-item
                    >
                    <el-dropdown-item
                      v-if="contactInfo.contact_owner_id == userInfo.uuid"
                      @click="handleDismissGroup"
                      >解散群聊</el-dropdown-item
                    >
                    <el-dropdown-item
                      v-if="contactInfo.contact_owner_id != userInfo.uuid"
                      @click="handleLeaveGroup"
                      >退出群聊</el-dropdown-item
                    >
                  </el-dropdown-menu>
                </template>
              </el-dropdown>
              <Modal :isVisible="isUpdateGroupInfoModalVisible">
                <template v-slot:header>
                  <div class="updategroupinfo-modal-quit-btn-container">
                    <button
                      class="updategroupinfo-modal-quit-btn"
                      @click="quitUpdateGroupInfoModal"
                    >
                      <el-icon><Close /></el-icon>
                    </button>
                  </div>
                  <div class="updategroupinfo-modal-header-title">
                    <h3>修改群聊信息</h3>
                  </div>
                </template>
                <template v-slot:body>
                  <el-scrollbar
                    max-height="255px"
                    style="
                      width: 400px;
                      height: 255px;
                      display: flex;
                      align-items: center;
                      justify-content: center;
                      margin-top: 20px;
                    "
                  >
                    <div class="modal-body">
                      <el-form
                        ref="formRef"
                        :model="updateGroupInfo"
                        label-width="80px"
                      >
                        <el-form-item
                          prop="name"
                          label="群名称"
                          :rules="[
                            {
                              min: 3,
                              max: 10,
                              message: '群名称长度在 3 到 10 个字符',
                              trigger: 'blur',
                            },
                          ]"
                        >
                          <el-input
                            v-model="updateGroupInfo.name"
                            placeholder="选填"
                          />
                        </el-form-item>
                        <el-form-item prop="add_mode" label="入群方式">
                          <el-radio-group v-model="updateGroupInfo.add_mode">
                            <el-radio :value="0">直接加入</el-radio>
                            <el-radio :value="1">群主审核</el-radio>
                          </el-radio-group>
                        </el-form-item>
                        <el-form-item prop="notice" label="群公告">
                          <el-input
                            v-model="updateGroupInfo.notice"
                            type="textarea"
                            show-word-limit
                            maxlength="500"
                            :autosize="{ minRows: 3, maxRows: 3 }"
                            placeholder="选填"
                          />
                        </el-form-item>
                        <el-form-item prop="avatar" label="群头像">
                          <el-upload
                            v-model:file-list="avatarList"
                            ref="uploadAvatarRef"
                            :auto-upload="false"
                            :action="uploadAvatarPath"
                            :on-success="handleAvatarUploadSuccess"
                            :before-upload="beforeAvatarUpload"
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
                  <div class="updategroupinfo-modal-footer">
                    <el-button
                      style="background-color: var(--talk-peach)"
                      @click="closeUpdateGroupInfoModal"
                    >
                      完成
                    </el-button>
                  </div>
                </template>
              </Modal>
              <Modal :isVisible="isRemoveGroupMemberModalVisible">
                <template v-slot:header>
                  <div class="removegroupmember-modal-quit-btn-container">
                    <button
                      class="removegroupmember-modal-quit-btn"
                      @click="quitRemoveGroupMemberModal"
                    >
                      <el-icon><Close /></el-icon>
                    </button>
                  </div>
                  <div class="removegroupmember-modal-header-title">
                    <h3>移除群组人员</h3>
                  </div>
                </template>
                <template v-slot:body>
                  <span
                    style="
                      font-size: 14px;
                      font-weight: bold;
                      font-family: var(--talk-body);
                      color: rgb(57, 57, 57);
                      width: 270px;
                      display: flex;
                      justify-content: left;
                      margin-bottom: 5px;
                    "
                    >群组成员：</span
                  >
                  <el-scrollbar
                    max-height="400px"
                    style="height: 300px; width: 350px"
                  >
                    <div class="modal-body">
                      <ul
                        style="list-style-type: none"
                        class="removegroupmembers-list"
                      >
                        <li
                          v-for="groupMember in groupMemberList"
                          :key="groupMember.user_id"
                          class="removegroupmembers-item"
                        >
                          <div style="display: flex; align-items: center">
                            <el-image
                              :src="groupMember.avatar"
                              class="removegroupmembers-item-avatar"
                            />
                            <span class="removegroupmembers-item-name">{{
                              groupMember.nickname
                            }}</span>
                          </div>
                          <input
                            type="checkbox"
                            :value="groupMember.user_id"
                            v-model="selectedGroupMembers"
                            @change="handleCheckboxChange"
                          />
                        </li>
                      </ul>
                    </div>
                  </el-scrollbar>
                </template>
                <template v-slot:footer>
                  <div
                    style="
                      height: 50px;
                      width: 300px;
                      display: flex;
                      justify-content: right;
                    "
                  >
                    <el-button
                      class="removegroupmembers-button"
                      @click="handleRemoveGroupMembers"
                      >移除所选人员</el-button
                    >
                  </div>
                </template>
              </Modal>
              <SmallModal :isVisible="isAddGroupModalVisible">
                <template v-slot:header>
                  <div class="modal-header">
                    <div class="modal-quit-btn-container">
                      <button class="modal-quit-btn" @click="quitAddGroupModal">
                        <el-icon><Close /></el-icon>
                      </button>
                    </div>
                    <div class="modal-header-title">
                      <h3>加群申请</h3>
                    </div>
                  </div>
                </template>
                <template v-slot:body>
                  <div class="addGroup-modal-body">
                    <el-scrollbar max-height="400px">
                      <ul class="addGroup-list" style="list-style-type: none">
                        <li
                          v-for="addGroup in addGroupList"
                          :key="addGroup.contact_id"
                          class="addGroup-item"
                        >
                          <div
                            style="
                              display: flex;
                              align-items: center;
                              justify-content: center;
                            "
                          >
                            <img
                              :src="addGroup.contact_avatar"
                              style="
                                width: 30px;
                                height: 30px;
                                margin-right: 10px;
                              "
                            />

                            <el-tooltip
                              effect="customized"
                              :content="addGroup.message"
                              placement="top"
                              hide-after="0"
                              enterable="false"
                            >
                              <div style="color: black">
                                {{ addGroup.contact_name }}
                              </div>
                            </el-tooltip>
                          </div>
                          <el-dropdown placement="right" trigger="click">
                            <el-button class="action-btn"> 去处理 </el-button>
                            <template #dropdown>
                              <el-dropdown-menu>
                                <el-dropdown-item
                                  @click="handleAgree(addGroup.contact_id)"
                                  >同意</el-dropdown-item
                                >
                                <el-dropdown-item
                                  @click="handleReject(addGroup.contact_id)"
                                >
                                  拒绝
                                </el-dropdown-item>
                              </el-dropdown-menu>
                            </template>
                          </el-dropdown>
                        </li>
                      </ul>
                    </el-scrollbar>
                  </div>
                </template>
              </SmallModal>
            </div>
          </el-header>
          <el-main class="main-container">
            <el-scrollbar class="conversation-scroll" ref="scrollbarRef">
              <div ref="innerRef" class="conversation-history">
                <ConversationTimeline
                  :messages="displayedMessages"
                  :viewer-id="userInfo.uuid"
                  @download="downloadFile"
                  @retry="retryMessage"
                  @recall="handleRecallMessage"
                />
              </div>
            </el-scrollbar>
          </el-main>
          <el-footer class="conversation-footer">
            <ConversationComposer v-model="chatMessage" @send="sendMessage">
              <template #tools>
                <div class="composer-tool-group">
                  <input
                    ref="imageInputRef"
                    type="file"
                    accept="image/jpeg,image/png,image/gif,image/webp"
                    class="sr-only-file-input"
                    @change="handleImageSelect"
                  />
                  <button
                    type="button"
                    class="attachment-button"
                    :disabled="uploadingImage"
                    @click="triggerImageSelect"
                  >
                    <el-icon aria-hidden="true"><Picture /></el-icon>
                    <span>{{ uploadingImage ? "上传中…" : "发送图片" }}</span>
                  </button>
                  <el-upload
                    v-model:file-list="fileList"
                    ref="uploadRef"
                    :auto-upload="true"
                    :show-file-list="false"
                    :action="uploadPath"
                    :on-success="handleUploadSuccess"
                    :before-upload="beforeFileUpload"
                  >
                    <button type="button" class="attachment-button">
                      <el-icon aria-hidden="true"><Paperclip /></el-icon>
                      <span>发送文件</span>
                    </button>
                  </el-upload>
                </div>
              </template>
            </ConversationComposer>
          </el-footer>
          <div class="video-modal-overlay" v-show="callPanelOpen">
            <div class="video-modal-content" role="dialog" aria-labelledby="call-dialog-title">
              <header class="video-modal-header">
                <p class="workspace-kicker">与 {{ contactInfo.contact_name }} 的通话</p>
                <h2 id="call-dialog-title">音视频通话</h2>
              </header>
              <div class="video-modal-body">
                <div class="video-tile">
                  <span>我</span>
                  <video :srcObject.prop="localCallStream" autoplay muted playsinline class="local-video"></video>
                </div>
                <div class="video-tile">
                  <span>对方</span>
                  <video :srcObject.prop="remoteCallStream" autoplay playsinline class="remote-video"></video>
                </div>
              </div>
              <footer class="video-modal-footer">
                <el-button type="primary" class="video-modal-footer-btn" :disabled="callPhase !== 'idle'" @click="startCall">发起通话</el-button>
                <el-button class="video-modal-footer-btn" :disabled="callPhase !== 'incoming'" @click="acceptCall">接收通话</el-button>
                <el-button class="video-modal-footer-btn" :disabled="callPhase !== 'incoming'" @click="rejectCall">拒绝通话</el-button>
                <el-button class="video-modal-footer-btn" :disabled="callPhase === 'idle' || callPhase === 'incoming'" @click="hangUp">挂断通话</el-button>
                <el-button class="video-modal-footer-btn" @click="closeCallPanel">关闭面板</el-button>
              </footer>
            </div>
          </div>
        </el-container>
      </el-container>
    </div>
  </main>
</template>

<script>
import { computed, reactive, toRefs, onMounted, onBeforeUnmount, watch, nextTick } from "vue";
import { useRouter, onBeforeRouteLeave, onBeforeRouteUpdate } from "vue-router";
import { useStore } from "vuex";
import axios from "axios";
import Modal from "@/components/Modal.vue";
import SmallModal from "@/components/SmallModal.vue";
import NavigationModal from "@/components/NavigationModal.vue";
import SessionSidebar from "@/components/SessionSidebar.vue";
import ConversationComposer from "@/components/ConversationComposer.vue";
import ConversationTimeline from "@/components/ConversationTimeline.vue";
import { useVideoCall } from "@/composables/useVideoCall";
import {
  MESSAGE_STATUS_RECALLED,
  MESSAGE_TYPE_IMAGE,
  combineConfirmedAndPending,
  createConversationSyncController,
  extractShortFileType,
  getMaxPeerSeq,
  getMaxSeq,
} from "@/utils/chatSync";
import { ElMessage, ElMessageBox } from "element-plus";
export default {
  name: "ContactChat",
  components: {
    Modal,
    SmallModal,
    NavigationModal,
    SessionSidebar,
    ConversationComposer,
    ConversationTimeline,
  },

  setup() {
    const router = useRouter();
    const store = useStore();
    const data = reactive({
      chatMessage: "",
      userInfo: store.state.userInfo,
      isUserContactInfoModalVisible: false,
      isGroupContactInfoModalVisible: false,
      isAddGroupModalVisible: false,
      isUpdateGroupInfoModalVisible: false,
      isRemoveGroupMemberModalVisible: false,
      contactInfo: {
        contact_id: "",
        contact_name: "",
        contact_avatar: "",
        contact_phone: "",
        contact_email: "",
        contact_gender: null,
        contact_signature: "",
        contact_birthday: "",
        contact_notice: "",
        contact_members: [],
        contact_member_cnt: 0,
        contact_owner_id: "",
        contact_add_mode: null,
      },
      sessionId: "",
      messageList: [],
      innerRef: null,
      scrollbarRef: null,
      addGroupList: [],
      uploadRef: null,
      uploadPath: store.state.backendUrl + "/message/uploadFile",
      fileList: [],
      imageInputRef: null,
      uploadingImage: false,
      uploadAvatarRef: null,
      uploadAvatarPath: store.state.backendUrl + "/message/uploadAvatar",
      avatarList: [],
      updateGroupInfo: {
        uuid: "",
        avatar: "",
        add_mode: -1,
        name: "",
        notice: "",
      },
      groupMemberList: [],
      selectedGroupMembers: [],
      removeGroupMembersList: [],
    });
    const conversationSubtitle = computed(() => {
      if (!data.contactInfo.contact_id) return "";
      if (!data.contactInfo.contact_id.startsWith("G")) return "私聊";
      const members = data.contactInfo.contact_member_cnt;
      return members ? `群聊 · ${members} 位成员` : "群聊";
    });
    const displayedMessages = computed(() => {
      const pending = store.getters.pendingMessages(
        data.userInfo.uuid,
        data.contactInfo.contact_id
      );
      return combineConfirmedAndPending(data.messageList, pending, normalizeMessage);
    });
    let catchUpRetryTimer = null;
    let catchUpRetryDelayMs = 2000;
    let readRetryTimer = null;
    let readRequest = null;
    const catchUpPageLimit = 200;
    const videoCall = useVideoCall(() => {
      const contactId = data.contactInfo.contact_id;
      if (!data.sessionId || !contactId.startsWith("U")) return null;
      return {
        contactId,
        sessionId: data.sessionId,
        user: data.userInfo,
        socket: store.state.socket,
      };
    });

    function clearCatchUpRetry() {
      if (catchUpRetryTimer) {
        clearTimeout(catchUpRetryTimer);
        catchUpRetryTimer = null;
      }
    }

    function scheduleCatchUpRetry(expectedVersion) {
      clearCatchUpRetry();
      const delay = catchUpRetryDelayMs;
      catchUpRetryDelayMs = Math.min(catchUpRetryDelayMs * 2, 10000);
      catchUpRetryTimer = setTimeout(() => {
        catchUpRetryTimer = null;
        if (syncController.getState()?.version !== expectedVersion) return;
        void syncController.requestCatchUp(expectedVersion);
      }, delay);
    }

    function createClientMsgId() {
      if (typeof crypto !== "undefined" && typeof crypto.randomUUID === "function") {
        return crypto.randomUUID();
      }
      return `c_${Date.now()}_${Math.random().toString(36).slice(2, 10)}`;
    }

    function formatLocalTimestamp(date = new Date()) {
      const pad = (n) => String(n).padStart(2, "0");
      return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}:${pad(date.getSeconds())}`;
    }

    function clearReadRetry() {
      clearTimeout(readRetryTimer);
      readRetryTimer = null;
      readRequest = null;
    }

    async function reportDisplayedRead(contactId, messages) {
      if (!contactId || !data.userInfo.uuid) return;
      if (store.state.activeViewingContactId !== contactId || !data.sessionId) return;
      if (readRequest || readRetryTimer !== null) return;
      const readSeq = getMaxSeq(messages);
      const latestPeerSeq = getMaxPeerSeq(messages, data.userInfo.uuid);
      const request = { version: syncController.getState()?.version };
      readRequest = request;
      const saved = await store.dispatch("markConversationRead", {
        contactId,
        readSeq,
        latestPeerSeq,
      });
      if (readRequest !== request) return;
      readRequest = null;
      if (syncController.getState()?.version !== request.version || store.state.activeViewingContactId !== contactId) return;
      if (!saved) {
        readRetryTimer = setTimeout(() => {
          readRetryTimer = null;
          void reportDisplayedRead(contactId, data.messageList);
        }, 2000);
      } else if (getMaxSeq(data.messageList) > readSeq) {
        void reportDisplayedRead(contactId, data.messageList);
      }
    }

    const syncController = createConversationSyncController({
      pageLimit: catchUpPageLimit,
      normalize: normalizeMessage,
      fetchHistoryPage: ({ userId, contactId, afterSeq, limit }) => {
        return contactId.startsWith("G")
          ? requestChat("/message/getGroupMessageList", {
              group_id: contactId,
              after_seq: afterSeq,
              limit,
            })
          : requestChat("/message/getMessageList", {
              user_one_id: userId,
              user_two_id: contactId,
              after_seq: afterSeq,
              limit,
            });
      },
      getCursor: (userId, contactId) => store.getters.syncCursor(userId, contactId),
      onAcknowledge: (accountId, contactId, messages) => {
        store.commit("acknowledgeMessages", { accountId, contactId, messages });
      },
      onAdvanceCursor: (accountId, contactId, messages) => {
        store.commit("advanceSyncCursor", { accountId, contactId, messages });
      },
      onMessagesChange: (messages, state) => {
        data.messageList = messages;
        if (state?.ready && data.sessionId && store.state.activeViewingContactId === state.contactId) {
          const targetContactId = state.contactId;
          const targetVersion = state.version;
          void nextTick().then(() => {
            if (
              syncController.getState()?.version === targetVersion &&
              store.state.activeViewingContactId === targetContactId
            ) {
              reportDisplayedRead(targetContactId, data.messageList);
            }
          });
        }
      },
      onCatchUpSuccess: ({ receivedAny }) => {
        clearCatchUpRetry();
        catchUpRetryDelayMs = 2000;
        if (receivedAny) scrollToBottom();
      },
      onCatchUpError: (error, state) => {
        console.error("catchUpConversation failed:", error);
        scheduleCatchUpRetry(state.version);
      },
    });

    function handleSocketMessage(event) {
      let message;
      try {
        message = JSON.parse(event.data);
      } catch {
        // The gateway also sends a plain-text greeting on connection.
        return;
      }
      if (!message) return;
      if (message.type === 3) {
        if (data.sessionId) {
          void videoCall.receiveSignal(message);
        }
        return;
      }
      if (syncController.receiveRealtimePush(message) && data.sessionId) {
        scrollToBottom();
      }
    }

    watch(() => store.state.socket, (socket, previous, onCleanup) => {
      if (previous) videoCall.leave();
      if (!socket) return;
      socket.addEventListener("message", handleSocketMessage);
      socket.addEventListener("close", videoCall.leave);
      onCleanup(() => {
        socket.removeEventListener("message", handleSocketMessage);
        socket.removeEventListener("close", videoCall.leave);
      });
    }, { immediate: true });

    watch(() => store.state.socketOpenCount, (count, previous) => {
      if (count > 0 && previous !== undefined && count !== previous) {
        clearCatchUpRetry();
        void syncController.requestCatchUp();
      }
    });

    onMounted(() => loadConversation(router.currentRoute.value.params.id));
    onBeforeRouteUpdate(async (to, from) => {
      if (to.params.id === from.params.id) return;
      videoCall.leave();
      await loadConversation(to.params.id);
    });
    onBeforeRouteLeave(() => {
      clearReadRetry();
      store.commit("setActiveViewingContact", "");
      videoCall.leave();
    });
    onBeforeUnmount(() => {
      clearReadRetry();
      store.commit("setActiveViewingContact", "");
      syncController.invalidate();
      clearCatchUpRetry();
      videoCall.leave();
      window.removeEventListener("pagehide", videoCall.leave);
    });
    onMounted(() => window.addEventListener("pagehide", videoCall.leave));

    async function requestChat(path, payload) {
      const { data: response } = await axios.post(store.state.backendUrl + path, payload);
      if (response.code !== 200) throw new Error(response.message || "会话请求失败");
      return response.data;
    }

    function avatarUrl(avatar) {
      return avatar?.startsWith("/") ? store.state.backendUrl + avatar : avatar || "";
    }

    function mediaUrl(url) {
      return url?.startsWith("/") ? store.state.backendUrl + url : url || "";
    }

    function normalizeMessage(message) {
      const recalled = Number(message?.status) === MESSAGE_STATUS_RECALLED;
      return {
        ...message,
        send_avatar: avatarUrl(message.send_avatar),
        content: recalled ? "" : message.content,
        url: recalled ? "" : message.url,
        imageSrc:
          !recalled && Number(message?.type) === MESSAGE_TYPE_IMAGE
            ? mediaUrl(message.url)
            : "",
      };
    }

    async function getChatContactInfo(contactId) {
      const contact = await requestChat("/contact/getContactInfo", { contact_id: contactId });
      return { ...contact, contact_avatar: avatarUrl(contact.contact_avatar) };
    }

    async function loadConversation(contactId) {
      clearReadRetry();
      clearCatchUpRetry();
      catchUpRetryDelayMs = 2000;
      store.commit("setActiveViewingContact", "");
      const userId = data.userInfo.uuid;
      data.contactInfo.contact_id = contactId;
      data.sessionId = "";
      const version = syncController.beginConversation(userId, contactId);
      const group = contactId.startsWith("G");
      try {
        const [contact, sessionId, messages] = await Promise.all([
          getChatContactInfo(contactId),
          requestChat("/session/openSession", { send_id: userId, receive_id: contactId }),
          group ? requestChat("/message/getGroupMessageList", { group_id: contactId })
            : requestChat("/message/getMessageList", { user_one_id: userId, user_two_id: contactId }),
        ]);
        if (syncController.getState()?.version !== version) return;
        data.contactInfo = contact;
        data.sessionId = sessionId;
        syncController.completeInitialLoad(version, messages);
        await nextTick();
        if (syncController.getState()?.version !== version) return;
        store.commit("setActiveViewingContact", contactId);
        reportDisplayedRead(contactId, data.messageList);
        scrollToBottom();
      } catch (error) {
        if (syncController.getState()?.version === version) {
          store.commit("setActiveViewingContact", "");
          ElMessage.error(error.message || "无法打开会话");
        }
      }
    }
    const showUserContactInfoModal = () => {
      data.isUserContactInfoModalVisible = true;
    };
    const quitUserContactInfoModal = () => {
      data.isUserContactInfoModalVisible = false;
    };
    const showGroupContactInfoModal = () => {
      data.isGroupContactInfoModalVisible = true;
    };
    const showUpdateGroupInfoModal = () => {
      data.isUpdateGroupInfoModalVisible = true;
    };
    const quitUpdateGroupInfoModal = () => {
      data.isUpdateGroupInfoModalVisible = false;
    };
    const quitGroupContactInfoModal = () => {
      data.isGroupContactInfoModalVisible = false;
    };
    const showAddGroupModal = () => {
      handleAddGroupList();
    };
    const quitAddGroupModal = () => {
      data.isAddGroupModalVisible = false;
    };
    const handleAddGroupList = async () => {
      try {
        const req = {
          group_id: data.contactInfo.contact_id,
        };
        const rsp = await axios.post(
          store.state.backendUrl + "/contact/getAddGroupList",
          req
        );
        if (rsp.data.code == 200) {
          data.addGroupList = rsp.data.data;
          console.log(rsp.data.data);
          if (data.addGroupList == null) {
            ElMessage.warning("没有新的加群申请");
            return;
          } else {
            for (let i = 0; i < data.addGroupList.length; i++) {
              if (!data.addGroupList[i].contact_avatar.startsWith("http")) {
                data.addGroupList[i].contact_avatar =
                  store.state.backendUrl + data.addGroupList[i].contact_avatar;
              }
            }
            data.isAddGroupModalVisible = true;
            console.log(rsp);
          }
        }
      } catch (error) {
        console.log(error);
      }
    };

    

    const preToDeleteSession = () => {
      try {
        ElMessageBox.confirm("确认删除该会话以及其聊天记录？", "Warning", {
          confirmButtonText: "确认",
          cancelButtonText: "取消",
          type: "warning",
        })
          .then(() => {
            deleteSession();
            ElMessage({
              type: "success",
              message: "成功删除",
            });
          })
          .catch(() => {
            ElMessage({
              type: "info",
              message: "取消删除",
            });
          });
      } catch (error) {
        console.error(error);
      }
    };
    const deleteSession = async () => {
      const contactId = data.contactInfo.contact_id;
      try {
        const req = {
          owner_id: data.userInfo.uuid,
          session_id: data.sessionId,
        };
        const rsp = await axios.post(
          store.state.backendUrl + "/session/deleteSession",
          req
        );
        console.log(rsp.data);
      } catch (error) {
        console.error(error);
      }
      store.commit("clearConversationSyncState", {
        accountId: data.userInfo.uuid,
        contactId,
      });
      router.push("/chat/sessionlist");
    };
    const preToDeleteContact = () => {
      try {
        ElMessageBox.confirm("确认删除该联系人？", "Warning", {
          confirmButtonText: "确认",
          cancelButtonText: "取消",
          type: "warning",
        })
          .then(() => {
            deleteContact();
            ElMessage({
              type: "success",
              message: "成功删除",
            });
          })
          .catch(() => {
            ElMessage({
              type: "info",
              message: "取消删除",
            });
          });
      } catch (error) {
        console.error(error);
      }
    };
    const deleteContact = async () => {
      const contactId = data.contactInfo.contact_id;
      try {
        const req = {
          owner_id: data.userInfo.uuid,
          contact_id: contactId,
        };
        const rsp = await axios.post(
          store.state.backendUrl + "/contact/deleteContact",
          req
        );
        console.log(rsp.data);
      } catch (error) {
        console.error(error);
      }
      store.commit("clearConversationSyncState", {
        accountId: data.userInfo.uuid,
        contactId,
      });
      router.push("/chat/sessionlist");
    };
    const preToBlackContact = () => {
      try {
        ElMessageBox.confirm("确认拉黑该联系人？", "Warning", {
          confirmButtonText: "确认",
          cancelButtonText: "取消",
          type: "warning",
        })
          .then(() => {
            blackContact();
            ElMessage({
              type: "success",
              message: "成功拉黑",
            });
          })
          .catch(() => {
            ElMessage({
              type: "info",
              message: "取消拉黑",
            });
          });
      } catch (error) {
        console.error(error);
      }
    };
    const blackContact = async () => {
      const contactId = data.contactInfo.contact_id;
      try {
        const req = {
          owner_id: data.userInfo.uuid,
          contact_id: contactId,
        };
        const rsp = await axios.post(
          store.state.backendUrl + "/contact/blackContact",
          req
        );
        console.log(rsp.data);
      } catch (error) {
        console.error(error);
      }
      store.commit("clearConversationSyncState", {
        accountId: data.userInfo.uuid,
        contactId,
      });
      router.push("/chat/sessionlist");
    };
    const dispatchOutboundMessage = (payload) => {
      const accountId = data.userInfo.uuid;
      const contactId = data.contactInfo.contact_id;
      const entry = {
        client_msg_id: payload.client_msg_id,
        payload,
        preview: {
          ...payload,
          uuid: "",
          seq: 0,
          status: 0,
          created_at: formatLocalTimestamp(),
        },
      };
      store.commit("enqueuePendingMessage", { accountId, contactId, entry });
      scrollToBottom();
      const socket = store.state.socket;
      if (socket?.readyState === WebSocket.OPEN) {
        socket.send(JSON.stringify(payload));
      } else {
        ElMessage.warning("连接已断开，重连后将自动使用原消息ID重试发送");
      }
    };

    const retryMessage = async (clientMsgId) => {
      if (!clientMsgId) return;
      const sent = await store.dispatch("retryOutboxMessage", {
        accountId: data.userInfo.uuid,
        contactId: data.contactInfo.contact_id,
        clientMsgId,
      });
      if (!sent) {
        ElMessage.warning("会话尚未连接，请稍后重试");
      }
    };

    const sendMessage = () => {
      if (!data.chatMessage.trim()) return;
      if (!data.sessionId) {
        ElMessage.warning("会话尚未就绪，消息已保留在输入框");
        return;
      }
      const chatMessageRequest = {
        session_id: data.sessionId,
        client_msg_id: createClientMsgId(),
        type: 0,
        content: data.chatMessage,
        url: "",
        send_id: data.userInfo.uuid,
        send_name: data.userInfo.nickname,
        send_avatar: data.userInfo.avatar,
        receive_id: data.contactInfo.contact_id,
        file_size: getFileSize(0),
        file_name: "",
        file_type: "",
      };
      data.chatMessage = "";
      dispatchOutboundMessage(chatMessageRequest);
    };

    const sendFileMessage = async (fileUrl) => {
      const chatFileMessageRequest = {
        session_id: data.sessionId,
        client_msg_id: createClientMsgId(),
        type: 2,
        content: "",
        url: fileUrl,
        send_id: data.userInfo.uuid,
        send_name: data.userInfo.nickname,
        send_avatar: data.userInfo.avatar,
        receive_id: data.contactInfo.contact_id,
        file_size: getFileSize(data.fileList[0].size),
        file_name: [...data.fileList[0].name].slice(0, 50).join(""),
        file_type: extractShortFileType(data.fileList[0].name, data.fileList[0].type),
      };
      dispatchOutboundMessage(chatFileMessageRequest);
    };

    const triggerImageSelect = () => {
      if (!data.sessionId) {
        ElMessage.warning("会话尚未就绪，请稍后再试");
        return;
      }
      data.imageInputRef?.click();
    };

    const handleImageSelect = async (event) => {
      const file = event?.target?.files?.[0];
      if (event?.target) {
        event.target.value = "";
      }
      if (!file) return;
      if (!data.sessionId || !data.contactInfo.contact_id) {
        ElMessage.warning("会话尚未就绪，请稍后再试");
        return;
      }
      const maxBytes = 10 * 1024 * 1024;
      if (file.size > maxBytes) {
        ElMessage.error("图片大小不能超过 10MB");
        return;
      }
      const targetContactId = data.contactInfo.contact_id;
      const targetSessionId = data.sessionId;
      const formData = new FormData();
      formData.append("file", file);
      formData.append("receive_id", targetContactId);
      data.uploadingImage = true;
      try {
        const rsp = await axios.post(
          store.state.backendUrl + "/message/uploadImage",
          formData
        );
        if (rsp.data?.code !== 200 || !rsp.data?.data?.url) {
          ElMessage.error(rsp.data?.message || "图片上传失败");
          return;
        }
        const uploaded = rsp.data.data;
        const imagePayload = {
          session_id: targetSessionId,
          client_msg_id: createClientMsgId(),
          type: MESSAGE_TYPE_IMAGE,
          content: "",
          url: uploaded.url,
          send_id: data.userInfo.uuid,
          send_name: data.userInfo.nickname,
          send_avatar: data.userInfo.avatar,
          receive_id: targetContactId,
          file_size: uploaded.file_size || getFileSize(file.size),
          file_name: [...(uploaded.file_name || file.name)].slice(0, 50).join(""),
          file_type: extractShortFileType(
            uploaded.file_name || file.name,
            uploaded.file_type || file.type
          ),
        };
        if (data.contactInfo.contact_id === targetContactId) {
          dispatchOutboundMessage(imagePayload);
        } else {
          store.commit("enqueuePendingMessage", {
            accountId: data.userInfo.uuid,
            contactId: targetContactId,
            entry: {
              client_msg_id: imagePayload.client_msg_id,
              payload: imagePayload,
              preview: {
                ...imagePayload,
                uuid: "",
                seq: 0,
                status: 0,
                created_at: formatLocalTimestamp(),
              },
            },
          });
          void store.dispatch("flushOutbox");
        }
      } catch (error) {
        ElMessage.error(error?.response?.data?.message || error.message || "图片上传失败");
      } finally {
        data.uploadingImage = false;
      }
    };

    const handleRecallMessage = async (messageUuid) => {
      if (!messageUuid) return;
      try {
        const rsp = await axios.post(store.state.backendUrl + "/message/recall", {
          message_uuid: messageUuid,
        });
        if (rsp.data?.code === 200 && rsp.data?.data) {
          syncController.applyConfirmedUpdate(rsp.data.data);
          ElMessage.success("消息已撤回");
        } else {
          ElMessage.warning(rsp.data?.message || "无法撤回该消息");
        }
      } catch (error) {
        ElMessage.warning(error?.response?.data?.message || error.message || "无法撤回该消息");
      }
    };


    const scrollToBottom = () => {
      nextTick(() => {
        if (data.innerRef && data.scrollbarRef) {
          data.scrollbarRef.setScrollTop(data.innerRef.scrollHeight);
        }
      });
    };

    const handleAgree = async (contactId) => {
      try {
        const req = {
          owner_id: data.contactInfo.contact_id,
          contact_id: contactId,
        };
        const rsp = await axios.post(
          store.state.backendUrl + "/contact/passContactApply",
          req
        );
        console.log(rsp);
        if (rsp.data.code == 200) {
          ElMessage.success(rsp.data.message);
          data.addGroupList = data.addGroupList.filter(
            (c) => c.contact_id !== contactId
          );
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
          owner_id: data.contactInfo.contact_id,
          contact_id: contactId,
        };
        const rsp = await axios.post(
          store.state.backendUrl + "/contact/refuseContactApply",
          req
        );
        console.log(rsp);
        if (rsp.data.code == 200) {
          ElMessage.success(rsp.data.message);
          data.addGroupList = data.addGroupList.filter(
            (c) => c.contact_id !== contactId
          );
        } else {
          ElMessage.error(rsp.data.message);
        }
      } catch (error) {
        console.error(error);
      }
    };

    const handleLeaveGroup = async () => {
      try {
        const req = {
          user_id: data.userInfo.uuid,
          group_id: data.contactInfo.contact_id,
        };
        const rsp = await axios.post(
          store.state.backendUrl + "/group/leaveGroup",
          req
        );
        if (rsp.data.code == 200) {
          ElMessage.success(rsp.data.message);
          console.log(rsp.data.message);
          router.push("/chat/sessionlist");
        } else if (rsp.data.code == 400) {
          ElMessage.warning(rsp.data.message);
          console.log(rsp.data.message);
        } else {
          ElMessage.error(rsp.data.message);
          console.error(rsp.data.message);
        }
      } catch (error) {
        console.error(error);
      }
    };

    const handleDismissGroup = async () => {
      try {
        const req = {
          owner_id: data.userInfo.uuid,
          group_id: data.contactInfo.contact_id,
        };
        const rsp = await axios.post(
          store.state.backendUrl + "/group/dismissGroup",
          req
        );
        if (rsp.data.code == 200) {
          ElMessage.success(rsp.data.message);
          console.log(rsp.data.message);
          router.push("/chat/sessionlist");
        } else if (rsp.data.code == 400) {
          ElMessage.warning(rsp.data.message);
          console.log(rsp.data.message);
        } else {
          ElMessage.error(rsp.data.message);
          console.error(rsp.data.message);
        }
      } catch (error) {
        console.error(error);
      }
    };

    const handleUploadSuccess = () => {
      ElMessage.success("文件上传成功");
      sendFileMessage(
        store.state.backendUrl + "/static/files/" + data.fileList[0].name
      );
      data.fileList = [];
    };

    const handleAvatarUploadSuccess = () => {
      ElMessage.success("头像上传成功");
      data.avatarList = [];
    };

    const beforeAvatarUpload = (avatar) => {
      console.log("上传前avatar====>", avatar);
      console.log(data.avatarList);
      console.log(avatar);
      if (data.avatarList.length > 1) {
        ElMessage.error("只能上传一张头像");
        return false;
      }
      const isLt50M = avatar.size / 1024 / 1024 < 50;
      if (!isLt50M) {
        ElMessage.error("上传头像图片大小不能超过 50MB!");
        return false;
      }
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
    const downloadFile = async (fileName) => {
      try {
        const rsp = await axios.get(
          store.state.backendUrl + "/static/files/" + fileName,
          {
            responseType: "blob",
          }
        );
        console.log(rsp);
        const blob = new Blob([rsp.data], {
          type: rsp.headers["content-type"] || "application/octet-stream",
        });
        const link = document.createElement("a");
        link.href = window.URL.createObjectURL(blob);
        link.download = fileName;
        document.body.appendChild(link);
        link.click();
        document.body.removeChild(link);
      } catch (error) {
        console.error(error);
      }
    };
    const getFileSize = (size) => {
      if (size < 1024) {
        return size + "B";
      } else if (size < 1024 * 1024) {
        return (size / 1024).toFixed(2) + "KB";
      } else if (size < 1024 * 1024 * 1024) {
        return (size / 1024 / 1024).toFixed(2) + "MB";
      } else {
        return (size / 1024 / 1024 / 1024).toFixed(2) + "GB";
      }
    };

    const handleUpdateGroupInfo = async () => {
      try {
        if (
          data.updateGroupInfo.name == "" &&
          data.updateGroupInfo.notice == "" &&
          data.updateGroupInfo.add_mode == -1 &&
          data.avatarList.length == 0
        ) {
          ElMessage.error("请至少修改一项");
          return;
        }
        if (data.avatarList.length > 0) {
          data.updateGroupInfo.avatar =
            "/static/avatars/" + data.avatarList[0].name;
          data.uploadAvatarRef.submit();
        }
        data.updateGroupInfo.uuid = data.contactInfo.contact_id;
        const rsp = await axios.post(
          store.state.backendUrl + "/group/updateGroupInfo",
          data.updateGroupInfo
        );
        if (rsp.data.code == 200) {
          ElMessage.success(rsp.data.message);
          data.isUpdateGroupInfoModalVisible = false;
          data.contactInfo = await getChatContactInfo(router.currentRoute.value.params.id);
        } else {
          ElMessage.error(rsp.data.message);
          console.log(rsp.data.message);
        }
      } catch (error) {
        console.error(error);
      }
    };

    const closeUpdateGroupInfoModal = () => {
      handleUpdateGroupInfo();
    };
    const getGroupMemberList = async () => {
      const req = {
        group_id: data.contactInfo.contact_id,
      };
      try {
        const rsp = await axios.post(
          store.state.backendUrl + "/group/getGroupMemberList",
          req
        );
        console.log(rsp);
        if (rsp.data.code == 200) {
          for (let i = 0; i < rsp.data.data.length; i++) {
            if (!rsp.data.data[i].avatar.startsWith("http")) {
              rsp.data.data[i].avatar =
                store.state.backendUrl + rsp.data.data[i].avatar;
            }
          }
          data.groupMemberList = rsp.data.data;
          console.log(data.groupMemberList);
        } else {
          ElMessage.error(rsp.data.message);
          console.log(rsp.data.message);
        }
      } catch (error) {
        console.error(error);
      }
    };
    const showRemoveGroupMemberModal = async () => {
      await getGroupMemberList();
      data.isRemoveGroupMemberModalVisible = true;
    };

    const quitRemoveGroupMemberModal = () => {
      data.isRemoveGroupMemberModalVisible = false;
    };

    const closeRemoveGroupMemberModal = () => {};

    const handleCheckboxChange = () => {
      data.removeGroupMembersList = data.selectedGroupMembers;
      console.log(data.removeGroupMembersList);
    };

    const handleRemoveGroupMembers = async () => {
      const req = {
        group_id: data.contactInfo.contact_id,
        owner_id: data.contactInfo.contact_owner_id,
        uuid_list: data.removeGroupMembersList,
      };
      console.log(data.contactInfo);
      try {
        const rsp = await axios.post(
          store.state.backendUrl + "/group/removeGroupMembers",
          req
        );
        console.log(rsp);
        if (rsp.data.code == 200) {
          ElMessage.success(rsp.data.message);
          getGroupMemberList();
        } else if (rsp.data.code == 400) {
          ElMessage.warning(rsp.data.message);
        } else {
          ElMessage.error(rsp.data.message);
        }
      } catch (error) {
        console.error(error);
      }
    };

    return {
      ...toRefs(data),
      displayedMessages,
      conversationSubtitle,
      router,
      showUserContactInfoModal,
      quitUserContactInfoModal,
      showGroupContactInfoModal,
      quitGroupContactInfoModal,
      showAddGroupModal,
      quitAddGroupModal,
      deleteSession,
      preToDeleteSession,
      preToDeleteContact,
      preToBlackContact,
      sendMessage,
      retryMessage,
      triggerImageSelect,
      handleImageSelect,
      handleRecallMessage,
      handleAgree,
      handleReject,
      handleAddGroupList,
      handleLeaveGroup,
      handleDismissGroup,
      handleUploadSuccess,
      beforeFileUpload,
      downloadFile,
      getFileSize,
      showUpdateGroupInfoModal,
      quitUpdateGroupInfoModal,
      beforeAvatarUpload,
      handleAvatarUploadSuccess,
      handleUpdateGroupInfo,
      closeUpdateGroupInfoModal,
      showRemoveGroupMemberModal,
      quitRemoveGroupMemberModal,
      closeRemoveGroupMemberModal,
      getGroupMemberList,
      handleCheckboxChange,
      handleRemoveGroupMembers,
      callPanelOpen: videoCall.panelOpen,
      callPhase: videoCall.phase,
      localCallStream: videoCall.localStream,
      remoteCallStream: videoCall.remoteStream,
      openCallPanel: videoCall.openPanel,
      closeCallPanel: videoCall.closePanel,
      startCall: videoCall.startCall,
      acceptCall: videoCall.acceptCall,
      rejectCall: videoCall.rejectCall,
      hangUp: videoCall.hangUp,
    };
  },
};
</script>

<style scoped>

h3 {
  font-family: var(--talk-body);
  color: rgb(69, 69, 68);
}

.groupcontactinfo-modal-quit-btn-container,
.userinfo-modal-quit-btn-container,
.updategroupinfo-modal-quit-btn-container,
.removegroupmember-modal-quit-btn-container {
  height: 25px;
  width: 100%;
  display: flex;
  flex-direction: row-reverse;
}

.groupcontactinfo-modal-quit-btn,
.userinfo-modal-quit-btn,
.updategroupinfo-modal-quit-btn,
.removegroupmember-modal-quit-btn {
  background-color: rgba(255, 255, 255, 0);
  color: rgb(229, 25, 25);
  padding: 15px;
  border: none;
  cursor: pointer;
  position: fixed;
  justify-content: center;
  align-items: center;
}

.groupcontactinfo-modal-header-title,
.userinfo-modal-header-title,
.removegroupmember-modal-header-title {
  height: 30px;
  width: 100%;
  display: flex;
  justify-content: center;
  align-items: center;
}

.updategroupinfo-modal-header-title {
  margin-top: 10px;
  height: 30px;
  width: 100%;
  display: flex;
  justify-content: center;
  align-items: center;
}

.chat-title, .chat-title-right { display: flex; align-items: center; }
.setting-btn { cursor: pointer; }
.call-trigger, .attachment-button {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  border: 1px solid transparent;
  border-radius: 8px;
  cursor: pointer;
  font-weight: 600;
  white-space: nowrap;
}
.call-trigger { height: 36px; padding: 0 10px; border-color: #efcbb8; background: var(--talk-paper); color: var(--talk-accent-ink); }
.call-trigger:hover { background: var(--talk-peach); }
.attachment-button { height: 34px; padding: 0 9px; background: var(--talk-wash); color: var(--talk-muted); font-size: 12px; }
.attachment-button:hover:not(:disabled) { background: var(--talk-peach); color: var(--talk-accent-ink); }
.attachment-button:disabled { opacity: 0.6; cursor: not-allowed; }
.composer-tool-group { display: inline-flex; align-items: center; gap: 6px; flex-wrap: wrap; }
.sr-only-file-input { position: absolute; width: 1px; height: 1px; padding: 0; margin: -1px; overflow: hidden; clip: rect(0, 0, 0, 0); white-space: nowrap; border: 0; }
.modal-list { height: 270px; width: 90%; margin-top: 5px; }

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

.addGroup-modal-body {
  height: 70%;
  width: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
}

.newcontact-modal-footer,
.updategroupinfo-modal-footer {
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

.modal-header-title {
  height: 70%;
  width: 100%;
  display: flex;
  justify-content: center;
  align-items: center;
}

.contactlist-avatar {
  width: 30px;
  height: 30px;
  margin-right: 20px;
}

.addGroup-list {
  width: 280px;
  display: flex;
  flex-direction: column;
  align-items: center;
  font-family: var(--talk-body);
}

.addGroup-item {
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

.removegroupmembers-list {
  width: 280px;
  display: flex;
  flex-direction: column;
  align-items: center;
  font-family: var(--talk-body);
}

.removegroupmembers-item {
  display: flex;
  flex-direction: row;
  justify-content: space-between;
  align-items: center;
  width: 100%;
  height: 40px;
}

.removegroupmembers-item-avatar {
  height: 30px;
  width: 30px;
  margin-right: 20px;
}
.removegroupmembers-item-name {
  font-size: 14px;
  font-weight: bold;
  font-family: var(--talk-body);
  color: rgb(57, 57, 57);
}
.removegroupmembers-button {
  background-color: var(--talk-peach);
}

.video-modal-overlay {
  position: fixed;
  inset: 0;
  background: rgba(25, 38, 43, .58);
  display: grid;
  place-items: center;
  z-index: 2000;
  padding: 20px;
}
.video-modal-content {
  width: min(100%, 860px);
  border-radius: 20px;
  padding: 22px;
  background: var(--talk-paper);
  box-shadow: var(--talk-shadow);
}
.video-modal-header { margin-bottom: 16px; }
.video-modal-header h2 { font-size: 22px; margin-top: 3px; }
.video-modal-body {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 2px;
  border-radius: 12px;
  overflow: hidden;
  background: #202e35;
  min-height: clamp(180px, 38vh, 350px);
}
.video-tile { position: relative; min-width: 0; display: grid; background: #25363b; }
.video-tile > span { position: absolute; top: 9px; left: 9px; padding: 4px 8px; border-radius: 6px; background: var(--talk-ink); color: var(--talk-paper); font-size: 12px; }
.local-video, .remote-video { display: block; width: 100%; height: 100%; max-height: 50vh; object-fit: contain; }
.video-modal-footer { display: flex; justify-content: center; flex-wrap: wrap; gap: 8px; margin-top: 16px; }
.video-modal-footer-btn { margin-left: 0; }

@media (max-width: 760px) {
  .call-trigger { display: grid; place-items: center; width: 44px; height: 44px; padding: 0; font-size: 18px; border: 0; }
  .call-trigger span { display: none; }
  .attachment-button { min-height: 44px; }
  .video-modal-overlay { padding: 12px; }
  .video-modal-content { padding: 14px; max-height: calc(100dvh - 24px); overflow-y: auto; }
  .video-modal-body { min-height: 0; }
  .video-tile { aspect-ratio: 5 / 4; }
  .video-modal-footer { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .video-modal-footer-btn { min-height: 44px; }
  .video-modal-footer-btn:last-child { grid-column: span 2; }
}
</style>
