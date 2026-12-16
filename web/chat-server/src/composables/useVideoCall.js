import { readonly, shallowRef } from "vue";
import { ElMessage } from "element-plus";
import { acceptCallSignal, rememberClosedCall } from "../utils/callSignals.js";

const turnHost = process.env.VUE_APP_TURN_HOST;
const iceConfig = turnHost ? {
  iceServers: [
    { urls: `stun:${turnHost}:3478` },
    {
      urls: [`turn:${turnHost}:3478?transport=udp`, `turn:${turnHost}:3478?transport=tcp`],
      username: process.env.VUE_APP_TURN_USER,
      credential: process.env.VUE_APP_TURN_CREDENTIAL,
    },
  ],
  iceTransportPolicy: process.env.VUE_APP_ICE_TRANSPORT_POLICY || "all",
} : {};

function sendSignal(endpoint, signal) {
  const { socket, sessionId, user, contactId } = endpoint;
  if (socket?.readyState !== WebSocket.OPEN) return false;
  try {
    socket.send(JSON.stringify({
      session_id: sessionId,
      type: 3,
      content: "",
      url: "",
      send_id: user.uuid,
      send_name: user.nickname,
      send_avatar: user.avatar,
      receive_id: contactId,
      file_size: "",
      file_name: "",
      file_type: "",
      av_data: JSON.stringify(signal),
    }));
    return true;
  } catch {
    return false;
  }
}

const proxy = (type, messageData) => ({ messageId: "PROXY", type, messageData });
const stopTracks = (stream) => stream?.getTracks().forEach((track) => track.stop());

// One attempt owns its peer, queued ICE candidates and immutable chat endpoint.
export function useVideoCall(getEndpoint) {
  const phase = shallowRef("idle");
  const localStream = shallowRef(null);
  const remoteStream = shallowRef(null);
  const microphoneOff = shallowRef(false);
  const cameraOff = shallowRef(false);
  const remoteCameraOff = shallowRef(false);
  const reconnecting = shallowRef(false);
  const connectedAt = shallowRef(0);
  const flipping = shallowRef(false);
  const canFlip = shallowRef(false);
  const mirrored = shallowRef(true);
  let active = null;

  function createAttempt(endpoint, role, id) {
    const attempt = { endpoint, role, id, peer: null, candidates: [], sent: false, facing: "user" };
    attempt.timer = setTimeout(() => {
      if (active === attempt) {
        finish({ notify: true, toast: phase.value === "incoming" ? "来电已超时" : "通话未接通，请重试" });
      }
    }, 60000);
    active = attempt;
    return attempt;
  }

  function send(attempt, signal) {
    return sendSignal(attempt.endpoint, { ...signal, callId: attempt.id || undefined });
  }

  function finish({ notify = false, toast = "" } = {}) {
    const attempt = active;
    if (!attempt) return;
    clearTimeout(attempt.timer);
    rememberClosedCall(attempt.endpoint, attempt.id);
    active = null;
    phase.value = "idle";
    microphoneOff.value = false;
    cameraOff.value = false;
    remoteCameraOff.value = false;
    reconnecting.value = false;
    connectedAt.value = 0;
    flipping.value = false;
    canFlip.value = false;
    mirrored.value = true;
    if (attempt?.peer) {
      attempt.peer.ontrack = null;
      attempt.peer.onicecandidate = null;
      attempt.peer.onconnectionstatechange = null;
      attempt.peer.close();
    }
    stopTracks(localStream.value);
    localStream.value = null;
    remoteStream.value = null;
    if (notify && attempt.sent) {
      send(attempt, { messageId: "PEER_LEAVE" });
    } else if (notify && attempt.role === "callee") {
      send(attempt, proxy("reject_call"));
    }
    if (toast) ElMessage({ message: toast, type: "info", duration: 3000, grouping: true });
  }

  function fail(attempt, message) {
    if (active !== attempt) return;
    finish({ notify: true });
    ElMessage.error(message);
  }

  function createPeer(attempt, stream) {
    const peer = new RTCPeerConnection(iceConfig);
    attempt.peer = peer;
    peer.onicecandidate = ({ candidate }) => {
      if (active === attempt && candidate) {
        send(attempt, proxy("candidate", { candidate }));
      }
    };
    peer.ontrack = ({ track }) => {
      if (active !== attempt) return;
      const stream = remoteStream.value || new MediaStream();
      stream.addTrack(track);
      remoteStream.value = stream;
    };
    peer.onconnectionstatechange = () => {
      if (active !== attempt) return;
      reconnecting.value = peer.connectionState === "disconnected" && Boolean(connectedAt.value);
      if (peer.connectionState === "connected") {
        clearTimeout(attempt.timer);
        if (!connectedAt.value) connectedAt.value = Date.now();
        phase.value = "connected";
      }
      if (peer.connectionState === "failed") fail(attempt, "通话连接失败，请重试");
    };
    for (const track of stream.getTracks()) peer.addTrack(track, stream);
  }

  async function prepareMedia(attempt) {
    phase.value = "requesting";
    try {
      if (!navigator.mediaDevices?.getUserMedia) {
        fail(attempt, "当前页面不能访问摄像头或麦克风，请使用 HTTPS 或本机地址");
        return;
      }
      const stream = await navigator.mediaDevices.getUserMedia({ video: { facingMode: "user" }, audio: true });
      if (active !== attempt) {
        // The permission prompt may resolve after leaving the chat.
        stopTracks(stream);
        return;
      }
      localStream.value = stream;
      attempt.facing = stream.getVideoTracks()[0]?.getSettings?.().facingMode || "user";
      mirrored.value = attempt.facing === "user";
      createPeer(attempt, stream);
      const outgoing = attempt.role === "caller";
      phase.value = outgoing ? "outgoing" : "connecting";
      attempt.sent = send(attempt, proxy(outgoing ? "start_call" : "receive_call"));
      if (!attempt.sent) fail(attempt, "信令服务器尚未连接，请重试");
      navigator.mediaDevices.enumerateDevices?.().then((devices) => {
        if (active === attempt) canFlip.value = devices.filter((device) => device.kind === "videoinput").length > 1;
      }).catch(() => {});
    } catch (error) {
      const permissions = ["NotAllowedError", "NotFoundError", "NotReadableError"];
      fail(attempt, permissions.includes(error.name) ? "无法使用摄像头或麦克风，请检查权限和设备" : "无法启动音视频通话");
    }
  }

  function startCall() {
    if (active) return;
    const endpoint = getEndpoint();
    if (!endpoint || endpoint.socket?.readyState !== WebSocket.OPEN) {
      ElMessage.warning("会话尚未连接，请稍后再试");
      return;
    }
    return prepareMedia(createAttempt(endpoint, "caller", crypto.randomUUID()));
  }

  function acceptCall() {
    if (phase.value === "incoming") return prepareMedia(active);
  }

  function rejectCall() {
    if (phase.value === "incoming") finish({ notify: true, toast: "已拒绝来电" });
  }

  function hangUp() {
    if (active) finish({ notify: true, toast: connectedAt.value ? "通话已结束" : "已取消呼叫" });
  }

  function leave() {
    finish({ notify: true, toast: connectedAt.value ? "通话已结束" : "" });
  }

  function toggleMicrophone() {
    const track = localStream.value?.getAudioTracks()[0];
    if (!track || track.readyState !== "live") return;
    track.enabled = !track.enabled;
    microphoneOff.value = !track.enabled;
  }

  function toggleCamera() {
    const track = localStream.value?.getVideoTracks()[0];
    if (!active || !track || flipping.value) return;
    if (track.readyState === "ended") return flipCamera(active.facing);
    track.enabled = !track.enabled;
    cameraOff.value = !track.enabled;
    send(active, proxy("camera_state", { off: cameraOff.value }));
  }

  async function flipCamera(recoverFacing) {
    const attempt = active;
    const stream = localStream.value;
    const oldTrack = stream?.getVideoTracks()[0];
    const sender = attempt?.peer?.getSenders().find(({ track }) => track === oldTrack);
    if (!sender || !oldTrack || flipping.value || (cameraOff.value && !recoverFacing)) return;
    const facing = recoverFacing || (attempt.facing === "user" ? "environment" : "user");
    flipping.value = true;
    let replacement;
    try {
      const capture = (mode) => navigator.mediaDevices.getUserMedia({ video: { facingMode: { exact: mode } }, audio: false });
      let nextStream;
      let nextFacing = facing;
      try {
        nextStream = await capture(facing);
      } catch (error) {
        if (active !== attempt || !["NotReadableError", "AbortError"].includes(error?.name)) throw error;
        // Some phones allow only one physical camera to be active at once.
        oldTrack.stop();
        try {
          nextStream = await capture(facing);
        } catch (retryError) {
          if (active !== attempt) return;
          nextStream = await capture(attempt.facing);
          nextFacing = attempt.facing;
          ElMessage.warning("无法切换镜头，已恢复原镜头");
        }
      }
      replacement = nextStream.getVideoTracks()[0];
      if (!replacement || active !== attempt) return;
      await sender.replaceTrack(replacement);
      if (active !== attempt) return;
      stream.removeTrack(oldTrack);
      stream.addTrack(replacement);
      oldTrack.stop();
      replacement = null;
      attempt.facing = nextFacing;
      mirrored.value = nextFacing === "user";
      if (cameraOff.value) {
        cameraOff.value = false;
        send(attempt, proxy("camera_state", { off: false }));
      }
    } catch {
      if (active === attempt) {
        if (oldTrack.readyState === "ended") {
          cameraOff.value = true;
          send(attempt, proxy("camera_state", { off: true }));
        }
        ElMessage.warning("无法切换镜头");
      }
    } finally {
      replacement?.stop();
      if (active === attempt) flipping.value = false;
    }
  }

  async function sendDescription(attempt, description) {
    if (active !== attempt) return;
    const { peer } = attempt;
    await peer.setLocalDescription(description);
    if (active === attempt && !send(attempt, proxy("sdp", { sdp: peer.localDescription }))) {
      fail(attempt, "信令服务器已断开，通话已结束");
    }
  }

  async function addCandidate(attempt, candidate) {
    const { peer } = attempt;
    if (active !== attempt || !peer) return;
    if (!peer.remoteDescription) {
      attempt.candidates.push(candidate);
      return;
    }
    try {
      await peer.addIceCandidate(candidate);
    } catch (error) {
      if (active === attempt) console.warn("无法应用 ICE 候选地址", error.name);
    }
  }

  async function receiveSignal(message) {
    const endpoint = active?.endpoint || getEndpoint();
    if (!endpoint || message.send_id !== endpoint.contactId || message.receive_id !== endpoint.user.uuid) return;
    let signal;
    try {
      signal = JSON.parse(message.av_data);
    } catch {
      return;
    }
    if (!acceptCallSignal(endpoint, active, signal)) return;
    if (signal.messageId === "PEER_LEAVE") {
      rememberClosedCall(endpoint, signal.callId);
      if (active) finish({ toast: connectedAt.value ? "通话已结束" : "对方已取消呼叫" });
      return;
    }
    if (signal?.messageId !== "PROXY") return;
    if (signal.type === "start_call" && !active) {
      createAttempt(endpoint, "callee", signal.callId);
      phase.value = "incoming";
      return;
    }
    const attempt = active;
    if (!attempt) return;
    if (signal.type === "reject_call" && attempt.role === "caller") {
      finish({ toast: "对方已拒绝通话" });
      return;
    }
    const { peer, role } = attempt;
    if (!peer) return;
    if (signal.type === "camera_state" && typeof signal.messageData?.off === "boolean") {
      remoteCameraOff.value = signal.messageData.off;
      return;
    }
    try {
      if (signal.type === "receive_call" && role === "caller" && phase.value === "outgoing") {
        phase.value = "connecting";
        await sendDescription(attempt, await peer.createOffer());
      } else if (signal.type === "candidate" && signal.messageData?.candidate) {
        await addCandidate(attempt, signal.messageData.candidate);
      } else if (signal.type === "sdp" && phase.value === "connecting") {
        const description = signal.messageData?.sdp;
        if (description?.type !== (role === "caller" ? "answer" : "offer")) return;
        await peer.setRemoteDescription(description);
        for (const candidate of attempt.candidates.splice(0)) {
          await addCandidate(attempt, candidate);
        }
        if (active === attempt && role === "callee") {
          await sendDescription(attempt, await peer.createAnswer());
        }
      }
    } catch {
      fail(attempt, "通话协商失败，请重试");
    }
  }

  return {
    phase: readonly(phase),
    localStream: readonly(localStream),
    remoteStream: readonly(remoteStream),
    microphoneOff: readonly(microphoneOff),
    cameraOff: readonly(cameraOff),
    remoteCameraOff: readonly(remoteCameraOff),
    reconnecting: readonly(reconnecting),
    connectedAt: readonly(connectedAt),
    flipping: readonly(flipping),
    canFlip: readonly(canFlip),
    mirrored: readonly(mirrored),
    startCall, acceptCall, rejectCall, hangUp, leave, receiveSignal,
    toggleMicrophone, toggleCamera, flipCamera,
  };
}
