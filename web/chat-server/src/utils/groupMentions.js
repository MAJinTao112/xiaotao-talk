const asciiWord = /[\w.+-]/;

export const maxGroupMentions = 10;

export function mentionAtCursor(text, caret) {
  const start = text.slice(0, caret).lastIndexOf("@");
  if (start < 0 || (start > 0 && asciiWord.test(text[start - 1]))) return null;
  const query = text.slice(start + 1, caret);
  if (/\s|@/.test(query)) return null;
  return { start, end: caret, query };
}

export function mentionLabel(member, members) {
  const repeated = members.some((other) => other.user_id !== member.user_id && other.nickname === member.nickname);
  return repeated ? `${member.nickname}(${member.user_id.slice(-6)})` : member.nickname;
}

export function selectedMentionsIn(text, selected) {
  return selected.filter(({ label }) => {
    const token = "@" + label;
    for (let start = text.indexOf(token); start >= 0; start = text.indexOf(token, start + token.length)) {
      const tail = text[start + token.length];
      if ((start === 0 || !asciiWord.test(text[start - 1])) && (tail === undefined || /\s/.test(tail))) return true;
    }
    return false;
  });
}
