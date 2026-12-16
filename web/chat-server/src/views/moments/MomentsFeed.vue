<script setup>
import axios from "axios";
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, shallowRef, watch } from "vue";
import { useStore } from "vuex";
import { ElMessage, ElMessageBox } from "element-plus";
import {
  Bell,
  ChatLineSquare,
  Close,
  Compass,
  Delete,
  Picture,
  Promotion,
  Refresh,
  Star,
  StarFilled,
} from "@element-plus/icons-vue";
import NavigationModal from "@/components/NavigationModal.vue";
import SessionSidebar from "@/components/SessionSidebar.vue";
import TalkBrand from "@/components/TalkBrand.vue";
import MomentInbox from "@/components/MomentInbox.vue";
import MomentInteractions from "@/components/MomentInteractions.vue";

const store = useStore();
const userInfo = computed(() => store.state.userInfo);
const baseUrl = computed(() => store.state.backendUrl);

const draftContent = ref("");
const draftImages = ref([]);
const uploadingImage = ref(false);
const publishing = ref(false);
const imageInputRef = ref(null);

const moments = ref([]);
const loading = ref(false);
const loadingMore = ref(false);
const hasMore = ref(false);
const nextBeforeId = ref(0);
const pageSize = 10;

const commentDrafts = reactive({});
const openCommentBoxes = reactive({});
const submittingLike = reactive({});
const submittingComment = reactive({});

const previewSrc = shallowRef("");
const previewTitle = shallowRef("");
const showInbox = shallowRef(false);
const openingNotice = shallowRef(false);
const focusedMoment = shallowRef("");
const focusedComment = shallowRef("");
const unreadNotices = computed(() => store.state.momentUnread);
let alive = true;
onBeforeUnmount(() => { alive = false; });
const activityFetches = new Map();

function resolveAssetUrl(path) {
  if (!path) return "";
  return path.startsWith("/") ? baseUrl.value + path : path;
}

function normalizeMoment(raw) {
  if (!raw) return raw;
  return {
    ...raw,
    avatarSrc: resolveAssetUrl(raw.avatar),
    imageSrcs: Array.isArray(raw.image_urls) ? raw.image_urls.map(resolveAssetUrl) : [],
    likes: Array.isArray(raw.likes) ? raw.likes : [],
    comments: Array.isArray(raw.comments)
      ? raw.comments.map((c) => ({
          ...c,
          avatarSrc: resolveAssetUrl(c.avatar),
        }))
      : [],
  };
}

const canPublish = computed(() => {
  return (
    !publishing.value &&
    !uploadingImage.value &&
    (draftContent.value.trim().length > 0 || draftImages.value.length > 0)
  );
});

async function loadMoments(reset = true) {
  const uid = userInfo.value.uuid;
  if (!uid) return;
  if (reset) {
    loading.value = true;
  } else {
    if (!hasMore.value || loadingMore.value) return;
    loadingMore.value = true;
  }

  try {
    const { data } = await axios.post(baseUrl.value + "/moment/list", {
      user_id: uid,
      before_id: reset ? 0 : nextBeforeId.value,
      limit: pageSize,
    });
    if (data.code !== 200) {
      throw new Error(data.message || "获取动态失败");
    }
    const payload = data.data || {};
    const incoming = (Array.isArray(payload.items) ? payload.items : []).map(normalizeMoment);
    if (reset) {
      moments.value = incoming;
    } else {
      const existingIds = new Set(moments.value.map((m) => m.uuid));
      for (const item of incoming) {
        if (!existingIds.has(item.uuid)) {
          moments.value.push(item);
          existingIds.add(item.uuid);
        }
      }
    }
    hasMore.value = Boolean(payload.has_more);
    nextBeforeId.value = Number(payload.next_before_id || 0);
  } catch (error) {
    ElMessage.error(error?.response?.data?.message || error.message || "加载好友动态失败");
  } finally {
    loading.value = false;
    loadingMore.value = false;
  }
}

function triggerSelectImages() {
  if (draftImages.value.length >= 9) {
    ElMessage.warning("单条动态最多上传 9 张图片");
    return;
  }
  imageInputRef.value?.click();
}

async function handleSelectImages(event) {
  const files = Array.from(event?.target?.files || []);
  if (event?.target) {
    event.target.value = "";
  }
  if (!files.length) return;

  const remaining = 9 - draftImages.value.length;
  if (files.length > remaining) {
    ElMessage.warning(`最多还能添加 ${remaining} 张图片`);
  }
  const batch = files.slice(0, remaining);
  const maxBytes = 10 * 1024 * 1024;

  uploadingImage.value = true;
  try {
    for (const file of batch) {
      if (file.size > maxBytes) {
        ElMessage.error(`图片「${file.name}」超过 10MB 限制`);
        continue;
      }
      const formData = new FormData();
      formData.append("file", file);
      const { data } = await axios.post(baseUrl.value + "/moment/uploadImage", formData);
      if (data?.code !== 200 || !data?.data?.media_key) {
        ElMessage.error(data?.message || "图片上传失败");
        continue;
      }
      draftImages.value.push({
        media_key: data.data.media_key,
        previewUrl: resolveAssetUrl(data.data.url),
        name: data.data.file_name || file.name,
      });
    }
  } catch (error) {
    ElMessage.error(error?.response?.data?.message || error.message || "图片上传失败");
  } finally {
    uploadingImage.value = false;
  }
}

function removeDraftImage(index) {
  draftImages.value.splice(index, 1);
}

async function publishMoment() {
  if (!canPublish.value) return;
  publishing.value = true;
  try {
    const { data } = await axios.post(baseUrl.value + "/moment/create", {
      user_id: userInfo.value.uuid,
      content: draftContent.value.trim(),
      media_keys: draftImages.value.map((img) => img.media_key),
    });
    if (data?.code !== 200 || !data?.data) {
      ElMessage.error(data?.message || "发布失败");
      return;
    }
    const created = normalizeMoment(data.data);
    moments.value = [created, ...moments.value.filter((m) => m.uuid !== created.uuid)];
    draftContent.value = "";
    draftImages.value = [];
    ElMessage.success("动态已发布");
  } catch (error) {
    ElMessage.error(error?.response?.data?.message || error.message || "发布失败");
  } finally {
    publishing.value = false;
  }
}

function replaceMomentInFeed(updatedRaw) {
  if (!updatedRaw?.uuid) return;
  const normalized = normalizeMoment(updatedRaw);
  const idx = moments.value.findIndex((m) => m.uuid === normalized.uuid);
  if (idx >= 0) {
    moments.value.splice(idx, 1, normalized);
  }
}

watch(() => store.state.momentActivityHint, async (hint) => {
  const uuid = hint?.uuid;
  const account = userInfo.value.uuid;
  if (!uuid || !moments.value.some((item) => item.uuid === uuid && item.user_id === account)) return;
  const previous = activityFetches.get(uuid);
  if (previous) {
    previous.again = true;
    return;
  }
  const pending = { again: false };
  activityFetches.set(uuid, pending);
  try {
    do {
      pending.again = false;
      const { data } = await axios.post(baseUrl.value + "/moment/detail", { moment_uuid: uuid });
      if (!alive || userInfo.value.uuid !== account) return;
      if (!pending.again && data?.code === 200 && !submittingLike[uuid] && !submittingComment[uuid]) {
        replaceMomentInFeed(data.data);
      }
    } while (pending.again);
  } catch {
    // The notification remains in the inbox; opening it retries the detail.
  } finally {
    activityFetches.delete(uuid);
  }
}, { flush: "sync" });

function toggleInbox() {
  showInbox.value = !showInbox.value;
  if (showInbox.value) void store.dispatch("refreshMomentBadge");
}

async function openNotice(item) {
  if (openingNotice.value) return;
  const account = userInfo.value.uuid;
  openingNotice.value = true;
  try {
    const { data } = await axios.post(baseUrl.value + "/moment/detail", { moment_uuid: item.moment_uuid });
    if (!alive || userInfo.value.uuid !== account) return;
    if (data?.code !== 200 || !data?.data?.uuid) {
      ElMessage.warning(data?.message || "这条动态无法查看");
      return;
    }
    const noticeMoment = normalizeMoment(data.data);
    if (moments.value.some((moment) => moment.uuid === noticeMoment.uuid)) {
      replaceMomentInFeed(data.data);
    } else {
      moments.value = [...moments.value, noticeMoment].sort((a, b) => b.id - a.id);
    }
    focusedMoment.value = noticeMoment.uuid;
    focusedComment.value = item.comment_uuid || "";
    showInbox.value = false;
    await nextTick();
    if (!alive || userInfo.value.uuid !== account) return;
    const comment = focusedComment.value && document.getElementById(`moment-comment-${focusedComment.value}`);
    const target = comment || document.getElementById(`moment-${focusedMoment.value}`);
    if (!target) return;
    target.scrollIntoView({ block: "nearest" });
    target.focus({ preventScroll: true });
    if (item.unread && !(await store.dispatch("readMomentNotifications", item.ids)) && alive) {
      ElMessage.warning("已打开动态，但提醒未能标为已读");
    }
  } catch (error) {
    if (alive) ElMessage.warning(error?.response?.data?.message || "无法打开这条动态");
  } finally {
    openingNotice.value = false;
  }
}

async function handleToggleLike(item) {
  if (!item?.uuid || submittingLike[item.uuid]) return;
  submittingLike[item.uuid] = true;
  const action = item.liked_by_me ? "unlike" : "like";
  try {
    const { data } = await axios.post(baseUrl.value + "/moment/like", {
      user_id: userInfo.value.uuid,
      moment_uuid: item.uuid,
      action,
    });
    if (data?.code === 200 && data?.data) {
      replaceMomentInFeed(data.data);
    } else {
      ElMessage.warning(data?.message || "操作失败");
    }
  } catch (error) {
    ElMessage.warning(error?.response?.data?.message || error.message || "无法操作该动态");
  } finally {
    submittingLike[item.uuid] = false;
  }
}

function toggleCommentBox(momentUuid) {
  openCommentBoxes[momentUuid] = !openCommentBoxes[momentUuid];
}

async function submitComment(item) {
  const uuid = item?.uuid;
  if (!uuid || submittingComment[uuid]) return;
  const text = (commentDrafts[uuid] || "").trim();
  if (!text) return;

  submittingComment[uuid] = true;
  try {
    const { data } = await axios.post(baseUrl.value + "/moment/comment", {
      user_id: userInfo.value.uuid,
      moment_uuid: uuid,
      content: text,
    });
    if (data?.code === 200 && data?.data) {
      replaceMomentInFeed(data.data);
      commentDrafts[uuid] = "";
      openCommentBoxes[uuid] = false;
    } else {
      ElMessage.warning(data?.message || "评论失败");
    }
  } catch (error) {
    ElMessage.warning(error?.response?.data?.message || error.message || "无法评论该动态");
  } finally {
    submittingComment[uuid] = false;
  }
}

async function confirmDeleteMoment(item) {
  if (!item?.uuid) return;
  try {
    await ElMessageBox.confirm("确认删除这条动态？删除后好友也将无法再查看。", "删除动态", {
      confirmButtonText: "删除",
      cancelButtonText: "取消",
      type: "warning",
    });
  } catch {
    return;
  }

  try {
    const { data } = await axios.post(baseUrl.value + "/moment/delete", {
      user_id: userInfo.value.uuid,
      moment_uuid: item.uuid,
    });
    if (data?.code === 200) {
      moments.value = moments.value.filter((m) => m.uuid !== item.uuid);
      store.commit("bumpMomentActivity");
      void store.dispatch("refreshMomentBadge");
      ElMessage.success("动态已删除");
    } else {
      ElMessage.error(data?.message || "删除失败");
    }
  } catch (error) {
    ElMessage.error(error?.response?.data?.message || error.message || "删除失败");
  }
}

function openPreview(src, title = "动态图片") {
  if (!src) return;
  previewSrc.value = src;
  previewTitle.value = title;
}

function closePreview() {
  previewSrc.value = "";
  previewTitle.value = "";
}

onMounted(() => {
  void loadMoments(true);
});
</script>

<template>
  <main class="chat-wrap workspace-profile">
    <div class="chat-window">
      <el-container class="chat-window-container">
        <el-aside class="aside-container">
          <NavigationModal />
          <SessionSidebar />
        </el-aside>
        <section class="chat-container moments-main">
          <header class="workspace-topline moments-topline">
            <TalkBrand />
            <el-button class="moments-refresh-btn" :loading="loading" @click="loadMoments(true)">
              <el-icon aria-hidden="true"><Refresh /></el-icon>
              <span>刷新动态</span>
            </el-button>
          </header>

          <div class="moments-scroll">
            <div class="moments-column">
              <div class="moments-heading">
                <div>
                  <p class="workspace-kicker">MOMENTS</p>
                  <h1>好友动态</h1>
                  <p class="moments-subtitle">仅本人与互为好友的联系人可见</p>
                </div>
                <button type="button" class="moments-inbox-button" :aria-expanded="showInbox" @click="toggleInbox">
                  <Bell aria-hidden="true" /> <span>提醒</span>
                  <span v-if="unreadNotices" class="moments-inbox-count">{{ unreadNotices > 99 ? "99+" : unreadNotices }}</span>
                </button>
              </div>

              <MomentInbox v-if="showInbox" :busy="openingNotice" @close="showInbox = false" @select="openNotice" />

              <section class="moment-composer-card" aria-label="发布新动态">
                <el-input
                  v-model="draftContent"
                  type="textarea"
                  :autosize="{ minRows: 3, maxRows: 6 }"
                  maxlength="1000"
                  show-word-limit
                  placeholder="分享这一刻的想法…"
                />

                <div v-if="draftImages.length" class="draft-image-list">
                  <div v-for="(img, idx) in draftImages" :key="img.media_key" class="draft-image-tile">
                    <img
                      :src="img.previewUrl"
                      :alt="img.name"
                      class="draft-image-thumb"
                      @click="openPreview(img.previewUrl, img.name)"
                    />
                    <button
                      type="button"
                      class="draft-image-remove"
                      :aria-label="`移除图片 ${img.name}`"
                      @click="removeDraftImage(idx)"
                    >
                      <el-icon aria-hidden="true"><Close /></el-icon>
                    </button>
                  </div>
                </div>

                <div class="moment-composer-bar">
                  <input
                    ref="imageInputRef"
                    type="file"
                    multiple
                    accept="image/jpeg,image/png,image/gif,image/webp"
                    class="sr-only-input"
                    @change="handleSelectImages"
                  />
                  <button
                    type="button"
                    class="moment-tool-btn"
                    :disabled="uploadingImage || draftImages.length >= 9"
                    @click="triggerSelectImages"
                  >
                    <el-icon aria-hidden="true"><Picture /></el-icon>
                    <span>{{ uploadingImage ? "上传中…" : `添加图片 (${draftImages.length}/9)` }}</span>
                  </button>

                  <el-button
                    type="primary"
                    :loading="publishing"
                    :disabled="!canPublish"
                    @click="publishMoment"
                  >
                    发布动态
                    <el-icon class="el-icon--right" aria-hidden="true"><Promotion /></el-icon>
                  </el-button>
                </div>
              </section>

              <div v-if="loading && !moments.length" class="moments-empty" role="status">
                正在加载好友动态…
              </div>
              <div v-else-if="!moments.length" class="moments-empty">
                <span class="moments-empty-icon"><el-icon aria-hidden="true"><Compass /></el-icon></span>
                <p>还没有动态，发第一条动态与好友分享吧。</p>
              </div>

              <ul v-else class="moment-feed-list">
                <li
                  v-for="item in moments" :id="`moment-${item.uuid}`" :key="item.uuid"
                  class="moment-card" :class="{ 'moment-card--focused': focusedMoment === item.uuid }" tabindex="-1"
                >
                  <div class="moment-card-header">
                    <el-avatar :size="42" :src="item.avatarSrc">
                      {{ (item.nickname || "友").slice(0, 1) }}
                    </el-avatar>
                    <div class="moment-author-meta">
                      <strong>{{ item.nickname }}</strong>
                      <time :datetime="item.created_at">{{ item.created_at }}</time>
                    </div>
                    <button
                      v-if="item.can_delete"
                      type="button"
                      class="moment-delete-btn"
                      aria-label="删除动态"
                      @click="confirmDeleteMoment(item)"
                    >
                      <el-icon aria-hidden="true"><Delete /></el-icon>
                      <span>删除</span>
                    </button>
                  </div>

                  <p v-if="item.content" class="moment-content">{{ item.content }}</p>

                  <div
                    v-if="item.imageSrcs.length"
                    class="moment-image-grid"
                    :class="{ 'moment-image-grid--single': item.imageSrcs.length === 1 }"
                  >
                    <button
                      v-for="(src, idx) in item.imageSrcs"
                      :key="`${item.uuid}_img_${idx}`"
                      type="button"
                      class="moment-image-cell"
                      aria-label="查看动态大图"
                      @click="openPreview(src, `${item.nickname} 的动态图片`)"
                    >
                      <img :src="src" alt="动态配图" loading="lazy" />
                    </button>
                  </div>

                  <div class="moment-actions">
                    <button
                      type="button"
                      class="moment-action-btn"
                      :class="{ 'is-liked': item.liked_by_me }"
                      :disabled="Boolean(submittingLike[item.uuid])"
                      @click="handleToggleLike(item)"
                    >
                      <el-icon aria-hidden="true">
                        <StarFilled v-if="item.liked_by_me" />
                        <Star v-else />
                      </el-icon>
                      <span>{{ item.liked_by_me ? "已赞" : "点赞" }}</span>
                      <span v-if="item.like_count > 0">({{ item.like_count }})</span>
                    </button>

                    <button
                      type="button"
                      class="moment-action-btn"
                      @click="toggleCommentBox(item.uuid)"
                    >
                      <el-icon aria-hidden="true"><ChatLineSquare /></el-icon>
                      <span>评论</span>
                      <span v-if="item.comments.length > 0">({{ item.comments.length }})</span>
                    </button>
                  </div>

                  <MomentInteractions
                    :likes="item.likes" :comments="item.comments"
                    :focus-comment="focusedMoment === item.uuid ? focusedComment : ''"
                  />

                  <form
                    v-if="openCommentBoxes[item.uuid]"
                    class="moment-comment-form"
                    @submit.prevent="submitComment(item)"
                  >
                    <el-input
                      v-model="commentDrafts[item.uuid]"
                      maxlength="500"
                      placeholder="写下你的评论…"
                      aria-label="评论内容"
                    />
                    <el-button
                      type="primary"
                      native-type="submit"
                      :loading="Boolean(submittingComment[item.uuid])"
                      :disabled="!(commentDrafts[item.uuid] || '').trim()"
                    >
                      发送
                    </el-button>
                  </form>
                </li>
              </ul>

              <div v-if="hasMore" class="moments-more">
                <el-button :loading="loadingMore" @click="loadMoments(false)">加载更多</el-button>
              </div>
            </div>
          </div>
        </section>
      </el-container>
    </div>

    <div
      v-if="previewSrc"
      class="moment-lightbox"
      role="dialog"
      aria-modal="true"
      :aria-label="previewTitle || '图片预览'"
      @click.self="closePreview"
    >
      <div class="moment-lightbox-panel">
        <div class="moment-lightbox-bar">
          <span>{{ previewTitle }}</span>
          <button type="button" class="moment-lightbox-close" aria-label="关闭大图" @click="closePreview">
            <el-icon aria-hidden="true"><Close /></el-icon>
          </button>
        </div>
        <img :src="previewSrc" :alt="previewTitle || '动态图片'" class="moment-lightbox-img" />
      </div>
    </div>
  </main>
</template>

<style scoped>
.moments-main {
  background: linear-gradient(180deg, #fafbfe, #fff 46%);
}
.moments-topline {
  justify-content: space-between;
}
.moments-refresh-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
}
.moments-scroll {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  padding: 24px clamp(16px, 3vw, 40px) calc(40px + var(--talk-mascot-shelf));
}
.moments-column {
  width: min(100%, 700px);
  margin: 0 auto;
  display: grid;
  gap: 18px;
}
.moments-heading { display: flex; align-items: end; justify-content: space-between; gap: 10px; }
.moments-inbox-button {
  display: inline-flex; align-items: center; gap: 6px; flex: none; min-height: 43px; padding: 0 10px;
  border: 1px solid #eed9c8; border-radius: 12px; background: #fff8ef; color: #613e2d;
  font: inherit; font-size: 13px; font-weight: 650; cursor: pointer;
}
.moments-inbox-button:hover, .moments-inbox-button[aria-expanded="true"] { background: #f9e6d5; }
.moments-inbox-button svg { width: 17px; height: 17px; }
.moments-inbox-count { border-radius: 12px; background: #a82e2c; color: #fff8f3; padding: 2px 6px; font-size: 11px; }
.moment-card--focused { outline: 2px solid #cb8a61; outline-offset: -1px; scroll-margin-top: 12px; }
.moments-heading h1 {
  font-family: var(--talk-display);
  font-size: clamp(24px, 2.8vw, 32px);
  letter-spacing: -0.04em;
  margin-top: 4px;
}
.moments-subtitle {
  margin-top: 4px;
  font-size: 13px;
  color: var(--talk-muted);
}

.moment-composer-card {
  background: var(--talk-paper);
  border: 1px solid var(--talk-line);
  border-radius: 16px;
  padding: 14px;
  display: grid;
  gap: 12px;
  box-shadow: 0 6px 20px rgba(25, 30, 45, 0.05);
}
.draft-image-list {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
.draft-image-tile {
  position: relative;
  width: 78px;
  height: 78px;
  border-radius: 10px;
  overflow: hidden;
  border: 1px solid var(--talk-line);
  background: var(--talk-wash);
}
.draft-image-thumb {
  width: 100%;
  height: 100%;
  object-fit: cover;
  cursor: zoom-in;
}
.draft-image-remove {
  position: absolute;
  top: 4px;
  right: 4px;
  width: 22px;
  height: 22px;
  border: 0;
  border-radius: 50%;
  background: rgba(20, 25, 35, 0.72);
  color: #fff;
  display: grid;
  place-items: center;
  cursor: pointer;
  font-size: 12px;
}
.moment-composer-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
}
.moment-tool-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 36px;
  padding: 0 12px;
  border-radius: 9px;
  border: 1px solid var(--talk-line);
  background: var(--talk-wash);
  color: var(--talk-ink);
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
}
.moment-tool-btn:hover:not(:disabled) {
  background: var(--talk-peach);
  color: var(--talk-accent-ink);
}
.moment-tool-btn:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}
.sr-only-input {
  position: absolute;
  width: 1px;
  height: 1px;
  padding: 0;
  margin: -1px;
  overflow: hidden;
  clip: rect(0, 0, 0, 0);
  white-space: nowrap;
  border: 0;
}

.moments-empty {
  display: grid;
  justify-items: center;
  gap: 12px;
  padding: 42px 18px;
  border-radius: 16px;
  border: 1px dashed var(--talk-line);
  color: var(--talk-muted);
  font-size: 14px;
  text-align: center;
}
.moments-empty-icon {
  width: 44px;
  height: 44px;
  border-radius: 14px;
  background: var(--talk-peach);
  color: var(--talk-accent-ink);
  display: grid;
  place-items: center;
  font-size: 22px;
}

.moment-feed-list {
  list-style: none;
  display: grid;
  gap: 16px;
}
.moment-card {
  background: var(--talk-paper);
  border: 1px solid var(--talk-line);
  border-radius: 16px;
  padding: 16px;
  display: grid;
  gap: 12px;
  box-shadow: 0 4px 16px rgba(25, 30, 45, 0.04);
}
.moment-card-header {
  display: flex;
  align-items: center;
  gap: 11px;
}
.moment-author-meta {
  flex: 1;
  min-width: 0;
  display: grid;
  gap: 2px;
}
.moment-author-meta strong {
  font-size: 15px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.moment-author-meta time {
  font-size: 12px;
  color: var(--talk-muted);
  font-variant-numeric: tabular-nums;
}
.moment-delete-btn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  border: 0;
  padding: 6px 10px;
  border-radius: 8px;
  background: transparent;
  color: var(--talk-muted);
  font-size: 12px;
  cursor: pointer;
}
.moment-delete-btn:hover {
  background: #fdecec;
  color: #c62828;
}
.moment-content {
  font-size: 14px;
  line-height: 1.65;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.moment-image-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 6px;
  max-width: 440px;
}
.moment-image-grid--single {
  grid-template-columns: minmax(0, 260px);
}
.moment-image-cell {
  border: 0;
  padding: 0;
  background: var(--talk-wash);
  border-radius: 10px;
  overflow: hidden;
  aspect-ratio: 1 / 1;
  cursor: zoom-in;
}
.moment-image-grid--single .moment-image-cell {
  aspect-ratio: auto;
  max-height: 280px;
}
.moment-image-cell img {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.moment-actions {
  display: flex;
  align-items: center;
  gap: 10px;
}
.moment-action-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 32px;
  padding: 0 11px;
  border-radius: 8px;
  border: 1px solid var(--talk-line);
  background: var(--talk-wash);
  color: var(--talk-ink);
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
}
.moment-action-btn:hover:not(:disabled),
.moment-action-btn.is-liked {
  background: var(--talk-peach);
  color: var(--talk-accent-ink);
  border-color: #efcbb8;
}


.moment-comment-form {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: 8px;
}

.moments-more {
  display: flex;
  justify-content: center;
  padding-top: 6px;
}

.moment-lightbox {
  position: fixed;
  inset: 0;
  z-index: 2600;
  background: rgba(18, 25, 30, 0.8);
  display: grid;
  place-items: center;
  padding: 20px;
}
.moment-lightbox-panel {
  max-width: min(92vw, 960px);
  max-height: 90dvh;
  display: grid;
  gap: 10px;
}
.moment-lightbox-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  color: #fff;
  font-size: 13px;
}
.moment-lightbox-close {
  width: 34px;
  height: 34px;
  border-radius: 50%;
  border: 0;
  background: rgba(255, 255, 255, 0.18);
  color: #fff;
  display: grid;
  place-items: center;
  cursor: pointer;
}
.moment-lightbox-img {
  display: block;
  max-width: min(92vw, 960px);
  max-height: calc(90dvh - 48px);
  width: auto;
  height: auto;
  object-fit: contain;
  border-radius: 12px;
  background: #111;
}

@media (max-width: 760px) {
  .moments-scroll {
    padding: 16px 12px 24px;
  }
  .moment-tool-btn,
  .moment-action-btn {
    min-height: 40px;
  }
}
</style>
