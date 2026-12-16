<script setup>
import { computed, onBeforeUnmount, onMounted, shallowRef, watch } from "vue";
import { Microphone, Mute, Refresh, VideoCamera, VideoCameraFilled } from "@element-plus/icons-vue";
import TalkBrand from "./TalkBrand.vue";

const props = defineProps({
  name: { type: String, default: "联系人" },
  avatar: { type: String, default: "" },
  phase: { type: String, required: true },
  localStream: { type: Object, default: null },
  remoteStream: { type: Object, default: null },
  connectedAt: { type: Number, default: 0 },
  reconnecting: Boolean,
  microphoneOff: Boolean,
  cameraOff: Boolean,
  remoteCameraOff: Boolean,
  canFlip: Boolean,
  flipping: Boolean,
  mirrored: Boolean,
});
const emit = defineEmits(["accept", "reject", "hang-up", "toggle-microphone", "toggle-camera", "flip-camera"]);

const dialog = shallowRef(null);
const remoteVideo = shallowRef(null);
const remoteHasFrame = shallowRef(false);
const needsPlayback = shallowRef(false);
const now = shallowRef(Date.now());

const inCall = computed(() => ["connecting", "connected"].includes(props.phase));
const incoming = computed(() => props.phase === "incoming");
const identity = computed(() => props.name?.trim() || "联系人");
const duration = computed(() => {
  const seconds = Math.max(0, Math.floor((now.value - props.connectedAt) / 1000));
  return [Math.floor(seconds / 60), seconds % 60].map((part) => String(part).padStart(2, "0")).join(":");
});
const status = computed(() => {
  if (props.reconnecting) return "连接不稳定，正在恢复…";
  if (props.connectedAt) return duration.value;
  if (incoming.value) return "邀请你视频通话";
  if (props.phase === "requesting") return "等待摄像头和麦克风权限…";
  if (props.phase === "outgoing") return "正在等待对方接听…";
  return "正在连接…";
});
const showRemote = computed(() => remoteHasFrame.value && !props.remoteCameraOff);
const noVideo = computed(() => {
  if (props.remoteCameraOff) return "对方已关闭摄像头";
  if (props.reconnecting) return "正在恢复画面…";
  return props.connectedAt ? "暂未收到对方画面" : "正在建立视频连接…";
});

function inspectFrame() {
  const el = remoteVideo.value;
  remoteHasFrame.value = Boolean(el && el.videoWidth > 0 && el.readyState >= 2);
}

async function playRemote() {
  const el = remoteVideo.value;
  if (!el || !props.remoteStream) return;
  try {
    await el.play();
    if (remoteVideo.value === el) needsPlayback.value = false;
  } catch (error) {
    if (remoteVideo.value === el && error.name === "NotAllowedError") needsPlayback.value = true;
  }
}

watch([remoteVideo, () => props.remoteStream], ([el, stream]) => {
  if (!el) return;
  remoteHasFrame.value = false;
  needsPlayback.value = false;
  el.srcObject = stream;
  if (stream) void playRemote();
}, { flush: "post" });

watch(() => props.connectedAt, (startedAt, _, onCleanup) => {
  if (!startedAt) return;
  now.value = Date.now();
  const timer = setInterval(() => { now.value = Date.now(); }, 500);
  onCleanup(() => clearInterval(timer));
}, { immediate: true });

let restoreFocus = null;
onMounted(() => {
  restoreFocus = document.activeElement;
  dialog.value?.showModal();
});
onBeforeUnmount(() => {
  dialog.value?.close();
  if (restoreFocus?.isConnected) restoreFocus.focus({ preventScroll: true });
});

function closeCall() {
  if (incoming.value) emit("reject");
  else emit("hang-up");
}
</script>

<template>
  <Teleport to="body">
    <dialog
      ref="dialog" class="night-call" :class="{ 'night-call--live': inCall }"
      aria-labelledby="night-call-title" @cancel.prevent="closeCall"
    >
      <template v-if="!inCall">
        <div class="night-invite">
          <div class="night-invite-top">
            <span class="night-kicker"><i class="night-dot" aria-hidden="true"></i> 小桃夜谈</span>
            <TalkBrand class="night-mark" compact decorative />
          </div>
          <div class="night-invite-person">
            <el-avatar :size="70" :src="avatar">{{ identity.slice(0, 1) }}</el-avatar>
            <div class="night-person-text">
              <h2 id="night-call-title" class="night-name">{{ identity }}</h2>
              <p class="night-invite-status" role="status">{{ status }}</p>
            </div>
          </div>
          <div class="night-invite-actions">
            <button type="button" class="night-button night-button--plain" @click="closeCall">
              {{ incoming ? "拒绝" : "取消呼叫" }}
            </button>
            <button v-if="incoming" type="button" autofocus class="night-button night-button--peach" @click="emit('accept')">
              <VideoCamera aria-hidden="true" /> 接听
            </button>
          </div>
        </div>
      </template>

      <template v-else>
        <header class="night-call-header">
          <span class="night-kicker"><i class="night-dot" aria-hidden="true"></i> 小桃夜谈</span>
          <span class="night-private">一对一视频</span>
        </header>
        <div class="night-stage">
          <video
            ref="remoteVideo" autoplay playsinline class="night-remote"
            :class="{ 'night-remote--hidden': !showRemote }"
            @loadeddata="inspectFrame" @resize="inspectFrame" @playing="inspectFrame"
          ></video>
          <div v-if="!showRemote" class="night-fallback" role="status">
            <el-avatar :size="72" :src="avatar">{{ identity.slice(0, 1) }}</el-avatar>
            <p>{{ noVideo }}</p>
          </div>
          <div class="night-stage-meta">
            <h2 id="night-call-title">{{ identity }}</h2>
            <span class="night-call-status">{{ status }}</span>
          </div>
          <div v-if="localStream" class="night-local">
            <video
              v-show="!cameraOff" :srcObject.prop="localStream" autoplay muted playsinline
              :class="{ 'night-local--mirrored': mirrored }"
            ></video>
            <div v-if="cameraOff" class="night-local-off">镜头已关闭</div>
            <span class="night-local-label">你</span>
          </div>
          <button v-if="needsPlayback" type="button" class="night-play" @click="playRemote">
            点按播放音视频
          </button>
        </div>
        <footer class="night-controls" aria-label="通话控制">
          <button
            type="button" class="night-control" :disabled="!localStream"
            :aria-pressed="microphoneOff" :class="{ 'night-control--off': microphoneOff }"
            @click="emit('toggle-microphone')"
          >
            <Mute v-if="microphoneOff" aria-hidden="true" /><Microphone v-else aria-hidden="true" />
            <span>{{ microphoneOff ? "已静音" : "麦克风" }}</span>
          </button>
          <button
            type="button" class="night-control" :disabled="!localStream || flipping"
            :aria-pressed="cameraOff" :class="{ 'night-control--off': cameraOff }"
            @click="emit('toggle-camera')"
          >
            <VideoCamera v-if="cameraOff" aria-hidden="true" /><VideoCameraFilled v-else aria-hidden="true" />
            <span>{{ cameraOff ? "镜头已关" : "摄像头" }}</span>
          </button>
          <button
            v-if="canFlip" type="button" class="night-control night-control--flip"
            :disabled="cameraOff || flipping" @click="emit('flip-camera')"
          >
            <Refresh aria-hidden="true" /><span>{{ flipping ? "切换中" : "翻转镜头" }}</span>
          </button>
          <span class="night-control-divider" aria-hidden="true"></span>
          <button type="button" class="night-button night-button--hang" @click="closeCall">
            {{ connectedAt ? "挂断" : "取消呼叫" }}
          </button>
        </footer>
      </template>
    </dialog>
  </Teleport>
</template>

<style scoped>
.night-call {
  --cream: #fff7eb;
  --ink: #271e19;
  --peach: #f5bb91;
  --copper: #9a512e;
  --night: #17120f;
  position: fixed;
  inset: 0;
  margin: auto;
  width: min(440px, calc(100% - 28px));
  max-width: none;
  max-height: calc(100dvh - 28px);
  border: 1px solid #f1d7c6;
  border-radius: 25px;
  overflow: auto;
  background: var(--cream);
  color: var(--ink);
  box-shadow: 0 28px 110px #1e0e0c65;
  font-family: var(--talk-body, sans-serif);
}
.night-call::backdrop { background: #21161491; backdrop-filter: blur(5px); }
.night-invite { padding: 22px 25px 25px; background: radial-gradient(ellipse at right top, #f7dac4, transparent 54%); }
.night-invite-top, .night-call-header, .night-stage-meta, .night-invite-person, .night-invite-actions, .night-controls {
  display: flex; align-items: center;
}
.night-invite-top, .night-call-header, .night-stage-meta { justify-content: space-between; gap: 16px; }
.night-kicker { display: inline-flex; align-items: center; gap: 8px; color: var(--copper); font-size: 12px; font-weight: 700; letter-spacing: .17em; }
.night-dot { display: block; width: 7px; height: 7px; border-radius: 50%; background: #ca794e; }
.night-mark { --talk-mark-width: 32px; border-radius: 7px; mix-blend-mode: multiply; }
.night-invite-person { gap: 17px; padding: 22px 0 26px; }
.night-person-text { min-width: 0; }
.night-name { margin: 0 0 6px; font: 700 31px/1.2 "Songti SC", "Noto Serif CJK SC", serif; overflow-wrap: anywhere; }
.night-invite-status { color: #695247; font-size: 14px; }
.night-invite-actions { gap: 10px; justify-content: flex-end; }
.night-button {
  display: inline-flex; justify-content: center; align-items: center; gap: 7px;
  min-height: 45px; min-width: 91px; padding: 8px 16px;
  border-radius: 12px; border: 1px solid transparent; cursor: pointer;
  font: inherit; font-size: 14px; font-weight: 650;
}
.night-button svg, .night-control svg { width: 18px; height: 18px; }
.night-button--plain { background: #fffaf4; border-color: #dbc8ba; color: var(--ink); }
.night-button--plain:hover { background: #f3e3d7; }
.night-button--peach { background: var(--peach); color: #302016; }
.night-button--peach:hover { background: #f3a776; }
.night-button--hang { background: #ac282d; color: #fff7ef; }
.night-button--hang:hover { background: #932226; }
.night-button:focus-visible, .night-control:focus-visible, .night-play:focus-visible { outline: 2px solid #c46b39; outline-offset: 3px; }
.night-call--live { width: min(940px, calc(100% - 36px)); padding: 14px; }
.night-call-header { padding: 1px 5px 12px; }
.night-private { color: #745f52; font-size: 12px; }
.night-stage {
  position: relative; isolation: isolate; overflow: hidden; border-radius: 14px;
  height: min(62dvh, 480px); min-height: 235px; background: var(--night);
  color: #fff7ec;
  background-image: radial-gradient(ellipse at 22% 78%, #39271d 0%, #17120f 60%);
}
.night-remote { position: absolute; inset: 0; display: block; width: 100%; height: 100%; object-fit: contain; background: #17120f; }
.night-remote--hidden { opacity: 0; }
.night-stage-meta {
  position: absolute; top: 12px; left: 12px; right: 12px;
  min-width: 0; pointer-events: none; align-items: flex-start;
}
.night-stage-meta h2, .night-call-status { padding: 6px 10px; border-radius: 8px; background: #17120fdd; }
.night-stage-meta h2 { font-size: 14px; font-weight: 650; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.night-call-status { flex: none; font-size: 12px; color: #ffddc5; font-variant-numeric: tabular-nums; }
.night-fallback { position: absolute; inset: 0; display: grid; place-content: center; justify-items: center; gap: 12px; text-align: center; }
.night-fallback p { color: #e9ccbb; font-size: 14px; }
.night-local {
  position: absolute; right: 13px; bottom: 13px;
  width: clamp(92px, 22%, 168px); aspect-ratio: 4 / 3;
  overflow: hidden; border: 2px solid #fae4d3; border-radius: 10px;
  background: #241913; box-shadow: 0 10px 24px #0006;
}
.night-local video { display: block; width: 100%; height: 100%; object-fit: cover; }
.night-local--mirrored { transform: scaleX(-1); }
.night-local-label { position: absolute; bottom: 4px; left: 4px; padding: 2px 5px; border-radius: 4px; background: #1a120edb; font-size: 11px; }
.night-local-off { display: grid; place-items: center; height: 100%; color: #ead5c8; font-size: 11px; }
.night-play {
  position: absolute; left: 50%; bottom: 24px; transform: translateX(-50%);
  min-height: 42px; padding: 5px 12px; border: 1px solid #e8bc9f;
  border-radius: 10px; background: var(--cream); color: var(--ink); cursor: pointer; white-space: nowrap; font: inherit;
}
.night-controls { justify-content: center; gap: clamp(7px, 2vw, 15px); padding: 13px 0 1px; }
.night-control {
  display: grid; justify-items: center; align-content: center; gap: 4px;
  min-width: 64px; min-height: 49px; padding: 4px;
  border: 1px solid #ead7c8; border-radius: 11px; background: #fffaf4; color: #4f3528;
  font: inherit; font-size: 11px; white-space: nowrap; cursor: pointer;
}
.night-control:not(:disabled):hover, .night-control--off { background: #f7dcca; }
.night-control:disabled { opacity: .55; cursor: default; }
.night-control--flip { display: none; }
.night-control-divider { width: 1px; height: 28px; background: #e7cfc0; }
@media (max-width: 680px) {
  .night-invite { padding: 18px 19px 22px; }
  .night-invite-actions .night-button { flex: 1; }
  .night-call--live[open] {
    display: grid; grid-template-rows: auto minmax(0, 1fr) auto;
    width: 100%; height: 100dvh; max-height: none; margin: 0; padding: 0; border: 0; border-radius: 0;
    overflow: hidden; background: var(--night);
  }
  .night-call-header { padding: calc(11px + env(safe-area-inset-top)) 15px 10px; }
  .night-kicker { letter-spacing: .12em; }
  .night-call--live .night-kicker { color: #f1b893; }
  .night-private { color: #d4baab; }
  .night-stage { height: auto; min-height: 0; border-radius: 0; }
  .night-stage-meta { right: auto; max-width: calc(100% - 119px); flex-direction: column; gap: 3px; }
  .night-stage-meta h2 { max-width: 100%; }
  .night-local { top: 11px; right: 11px; bottom: auto; width: clamp(75px, 24%, 115px); }
  .night-controls {
    padding: 11px 8px calc(10px + env(safe-area-inset-bottom)); background: #231814;
    border-top: 1px solid #493225;
  }
  .night-control { min-width: 54px; background: #382821; border-color: #644638; color: #f4dfcf; }
  .night-control:not(:disabled):hover, .night-control--off { background: #694432; color: #fff3e8; }
  .night-control--flip { display: grid; }
  .night-control-divider { display: none; }
  .night-button--hang { min-width: 64px; padding-inline: 9px; }
}
</style>
