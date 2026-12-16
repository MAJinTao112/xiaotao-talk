// Keep a small, tab-wide set so queued signals cannot revive an ended call
// when the user leaves and later returns to the same conversation.
const closed = new Set();
const limit = 256;

const key = (endpoint, id) => JSON.stringify([endpoint.user.uuid, endpoint.contactId, id]);
const validID = (id) => typeof id === "string" && id.length > 0 && id.length <= 64;

export function rememberClosedCall(endpoint, id) {
  if (!validID(id)) return;
  const scope = key(endpoint, id);
  closed.delete(scope);
  closed.add(scope);
  if (closed.size > limit) closed.delete(closed.values().next().value);
}

export function acceptCallSignal(endpoint, active, signal) {
  if (!validID(signal?.callId) || closed.has(key(endpoint, signal.callId))) return false;
  if (active && signal.callId !== active.id) return false;
  if (signal.messageId === "PEER_LEAVE") return true;
  if (signal.messageId !== "PROXY") return false;
  return active ? signal.type !== "start_call" : signal.type === "start_call";
}
