import { readonly, shallowRef } from "vue";
import { ElMessage, ElNotification } from "element-plus";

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
  const panelOpen = shallowRef(false);
  const phase = shallowRef("idle");
  const localStream = shallowRef(null);
  const remoteStream = shallowRef(null);
  let active = null;

  function createAttempt(endpoint, role) {
    active = { endpoint, role, peer: null, candidates: [], sent: false };
    return active;
  }

  function finish({ notify = false, hide = false } = {}) {
    const attempt = active;
    active = null;
    phase.value = "idle";
    if (hide) panelOpen.value = false;
    if (attempt?.peer) {
      attempt.peer.ontrack = null;
      attempt.peer.onicecandidate = null;
      attempt.peer.onconnectionstatechange = null;
      attempt.peer.close();
    }
    stopTracks(localStream.value);
    localStream.value = null;
    remoteStream.value = null;
    if (notify && attempt?.sent) {
      sendSignal(attempt.endpoint, { messageId: "PEER_LEAVE" });
    } else if (notify && attempt?.role === "callee") {
      sendSignal(attempt.endpoint, proxy("reject_call"));
    }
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
        sendSignal(attempt.endpoint, proxy("candidate", { candidate }));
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
      if (peer.connectionState === "connected") phase.value = "connected";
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
      const stream = await navigator.mediaDevices.getUserMedia({ video: true, audio: true });
      if (active !== attempt) {
        // The permission prompt may resolve after leaving the chat.
        stopTracks(stream);
        return;
      }
      localStream.value = stream;
      createPeer(attempt, stream);
      const outgoing = attempt.role === "caller";
      phase.value = outgoing ? "outgoing" : "connecting";
      attempt.sent = sendSignal(attempt.endpoint, proxy(outgoing ? "start_call" : "receive_call"));
      if (!attempt.sent) fail(attempt, "信令服务器尚未连接，请重试");
    } catch (error) {
      const permissions = ["NotAllowedError", "NotFoundError", "NotReadableError"];
      fail(attempt, permissions.includes(error.name) ? "无法使用摄像头或麦克风，请检查权限和设备" : "无法启动音视频通话");
    }
  }

  function openPanel() {
    panelOpen.value = true;
  }

  function closePanel() {
    if (active && phase.value !== "incoming") {
      ElMessage.warning("请先结束通话");
      return;
    }
    panelOpen.value = false;
  }

  function startCall() {
    if (active) return;
    const endpoint = getEndpoint();
    if (!endpoint || endpoint.socket?.readyState !== WebSocket.OPEN) {
      ElMessage.warning("会话尚未连接，请稍后再试");
      return;
    }
    return prepareMedia(createAttempt(endpoint, "caller"));
  }

  function acceptCall() {
    if (phase.value === "incoming") return prepareMedia(active);
  }

  function rejectCall() {
    if (phase.value === "incoming") finish({ notify: true });
  }

  function hangUp() {
    if (active) finish({ notify: true });
  }

  function leave() {
    finish({ notify: true, hide: true });
  }

  async function sendDescription(attempt, description) {
    if (active !== attempt) return;
    const { peer } = attempt;
    await peer.setLocalDescription(description);
    if (active === attempt && !sendSignal(attempt.endpoint, proxy("sdp", { sdp: peer.localDescription }))) {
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
    if (signal?.messageId === "PEER_LEAVE" && active) {
      finish();
      ElMessage.warning("对方已挂断");
      return;
    }
    if (signal?.messageId !== "PROXY") return;
    if (signal.type === "start_call" && !active) {
      createAttempt(endpoint, "callee");
      phase.value = "incoming";
      ElNotification({ title: "音视频通话", message: `收到一条来自${message.send_name}的通话请求`, type: "warning" });
      openPanel();
      return;
    }
    const attempt = active;
    if (!attempt) return;
    if (signal.type === "reject_call" && attempt.role === "caller") {
      finish();
      ElMessage.warning("对方拒绝通话");
      return;
    }
    const { peer, role } = attempt;
    if (!peer) return;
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
    panelOpen: readonly(panelOpen),
    phase: readonly(phase),
    localStream: readonly(localStream),
    remoteStream: readonly(remoteStream),
    openPanel, closePanel, startCall, acceptCall, rejectCall, hangUp, leave, receiveSignal,
  };
}
