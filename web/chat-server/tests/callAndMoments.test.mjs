import assert from "node:assert/strict";
import { test } from "node:test";
import { acceptCallSignal, rememberClosedCall } from "../src/utils/callSignals.js";
import { groupMomentNotifications, momentLikeNames } from "../src/utils/momentNotifications.js";

const endpoint = { user: { uuid: "me" }, contactId: "peer" };
const signal = (callId, type) => ({ messageId: "PROXY", callId, type });

test("late invitations and media cannot reopen an ended one-to-one call", () => {
  assert.equal(acceptCallSignal(endpoint, null, signal("call-1", "start_call")), true);
  rememberClosedCall(endpoint, "call-1");
  for (const type of ["start_call", "candidate", "sdp", "camera_state"]) {
    assert.equal(acceptCallSignal(endpoint, null, signal("call-1", type)), false);
  }
  assert.equal(acceptCallSignal(endpoint, null, signal("call-2", "start_call")), true);
  assert.equal(acceptCallSignal(endpoint, { id: "call-2" }, { messageId: "PEER_LEAVE", callId: "old-id" }), false);
  assert.equal(acceptCallSignal(endpoint, { id: "call-2" }, signal("call-2", "camera_state")), true);
});

test("an out-of-order hangup retires the invitation before it appears", () => {
  const endpoint = { user: { uuid: "me2" }, contactId: "peer" };
  assert.equal(acceptCallSignal(endpoint, null, { messageId: "PEER_LEAVE", callId: "call-3" }), true);
  rememberClosedCall(endpoint, "call-3");
  assert.equal(acceptCallSignal(endpoint, null, signal("call-3", "start_call")), false);
});

test("likes group by post, read status and five-minute window; comments stay separate", () => {
  const notice = (id, minute, other = {}) => ({
    id, moment_uuid: "m1", nickname: `好友 ${id}`, unread: true,
    created_at: `2026-12-16T12:${String(minute).padStart(2, "0")}:00Z`, ...other,
  });
  const grouped = groupMomentNotifications([
    notice(6, 20), notice(5, 19, { comment_uuid: "c1" }), notice(4, 18),
    notice(3, 17, { unread: false }), notice(2, 15, { moment_uuid: "m2" }), notice(1, 9),
  ]);
  assert.deepEqual(grouped.map((item) => item.ids), [[6, 4], [5], [3], [2], [1]]);
  assert.equal(grouped[1].comment_uuid, "c1");
  assert.equal(momentLikeNames(["甲", "乙", "丙"]), "甲、乙等 3 人");
});
