const groupWindow = 5 * 60 * 1000;

export function groupMomentNotifications(rows) {
  const entries = [];
  const recentLikes = new Map();
  for (const row of rows) {
    const time = Date.parse(row.created_at);
    const key = JSON.stringify([row.moment_uuid, row.unread]);
    const last = recentLikes.get(key);
    if (!row.comment_uuid && last && time <= last.time && last.time - time <= groupWindow) {
      last.ids.push(row.id);
      last.names.push(row.nickname);
      continue;
    }
    const entry = { ...row, ids: [row.id], names: [row.nickname], time };
    entries.push(entry);
    if (!row.comment_uuid) recentLikes.set(key, entry);
  }
  return entries;
}

export function momentLikeNames(names) {
  const short = names.slice(0, 2).join("、");
  return names.length > 2 ? `${short}等 ${names.length} 人` : short;
}
