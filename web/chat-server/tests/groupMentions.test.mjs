import test from "node:test";
import assert from "node:assert/strict";
import { mentionAtCursor, mentionLabel, selectedMentionsIn } from "../src/utils/groupMentions.js";

test("mentions activate at the caret in text but not inside email addresses", () => {
  assert.deepEqual(mentionAtCursor("你好@小桃 晚点见", 5), { start: 2, end: 5, query: "小桃" });
  assert.deepEqual(mentionAtCursor("发给 @", 4), { start: 3, end: 4, query: "" });
  assert.equal(mentionAtCursor("one@example", 11), null);
  assert.equal(mentionAtCursor("@小桃 下一项", 7), null);
});

test("removed or partial mentions do not send an ID; duplicate names are distinct", () => {
  const first = { user_id: "U0000000000000000011", nickname: "小桃" };
  const second = { user_id: "U0000000000000000022", nickname: "小桃" };
  const members = [first, second];
  const label = mentionLabel(first, members);
  const entry = { id: first.user_id, label };
  assert.notEqual(label, mentionLabel(second, members));
  assert.deepEqual(selectedMentionsIn(`你好@${label} 看下`, [entry]), [entry]);
  assert.deepEqual(selectedMentionsIn(`hi@${label} 看下`, [entry]), []);
  assert.deepEqual(selectedMentionsIn(`@${label}改 看下`, [entry]), []);
  assert.deepEqual(selectedMentionsIn("这是一条普通消息", [entry]), []);
});
