export function conversationScopeKey(accountId, contactId) {
  if (!accountId || !contactId) return ''
  return `${accountId}::${contactId}`
}

export function resolveContactIdForMessage(viewerId, message) {
  if (!viewerId || !message) return ''
  const receiveId = String(message.receive_id || '')
  if (receiveId.startsWith('G')) return receiveId
  if (message.send_id === viewerId) return receiveId
  return String(message.send_id || '')
}

export const MESSAGE_STATUS_RECALLED = 2
export const MESSAGE_TYPE_IMAGE = 4

export function getMaxSeq(messages) {
  let maxSeq = 0
  if (!Array.isArray(messages)) return 0
  for (const item of messages) {
    const seq = Number(item?.seq || 0)
    if (seq > maxSeq) maxSeq = seq
  }
  return maxSeq
}

export function getMaxSyncWatermark(messages) {
  let maxMark = 0
  if (!Array.isArray(messages)) return 0
  for (const item of messages) {
    const mark = Math.max(Number(item?.updated_seq || 0), Number(item?.seq || 0))
    if (mark > maxMark) maxMark = mark
  }
  return maxMark
}

export function getMaxPeerSeq(messages, viewerId) {
  let maxSeq = 0
  if (!Array.isArray(messages) || !viewerId) return 0
  for (const item of messages) {
    if (item?.send_id === viewerId) continue
    const seq = Number(item?.seq || 0)
    if (seq > maxSeq) maxSeq = seq
  }
  return maxSeq
}

export function sanitizeRecalledMessage(msg) {
  if (!msg || Number(msg.status) !== MESSAGE_STATUS_RECALLED) return msg
  return {
    ...msg,
    status: MESSAGE_STATUS_RECALLED,
    content: '',
    url: '',
    imageSrc: '',
    file_name: '',
    file_type: '',
    file_size: '',
  }
}

export function sortMessagesBySeq(list) {
  return list.slice().sort((a, b) => {
    const seqA = Number(a?.seq || 0)
    const seqB = Number(b?.seq || 0)
    if (seqA > 0 && seqB > 0 && seqA !== seqB) return seqA - seqB
    if (seqA > 0 && seqB === 0) return -1
    if (seqA === 0 && seqB > 0) return 1
    return 0
  })
}

export function mergeConfirmedMessages(existing, incoming, normalize = (x) => x) {
  const merged = Array.isArray(existing) ? existing.slice() : []
  if (!Array.isArray(incoming)) return sortMessagesBySeq(merged)

  for (const raw of incoming) {
    if (!raw) continue
    const msg = sanitizeRecalledMessage(normalize(raw))
    let matchIndex = -1
    if (msg.uuid) {
      matchIndex = merged.findIndex((item) => item.uuid && item.uuid === msg.uuid)
    }
    if (matchIndex < 0 && msg.client_msg_id) {
      matchIndex = merged.findIndex(
        (item) =>
          item.client_msg_id &&
          item.client_msg_id === msg.client_msg_id &&
          item.send_id === msg.send_id
      )
    }
    if (matchIndex >= 0) {
      const prev = merged[matchIndex]
      if (msg.uuid && msg.uuid === prev.uuid &&
        Number(prev.status) === MESSAGE_STATUS_RECALLED && Number(msg.status) === MESSAGE_STATUS_RECALLED &&
        Number(prev.updated_seq || 0) >= Number(msg.updated_seq || 0)) {
        // At-least-once recall notifications are identified by message id and version.
        continue
      }
      // Once recalled (status === 2), late/out-of-order copies must never restore
      // the pre-recall body or image link.
      if (Number(prev.status) === MESSAGE_STATUS_RECALLED && Number(msg.status) !== MESSAGE_STATUS_RECALLED) {
        merged[matchIndex] = sanitizeRecalledMessage({
          ...msg,
          ...prev,
          seq: Number(prev.seq || msg.seq || 0),
          updated_seq: Math.max(Number(prev.updated_seq || 0), Number(msg.updated_seq || 0)),
        })
      } else {
        merged[matchIndex] = sanitizeRecalledMessage({ ...prev, ...msg })
      }
    } else {
      merged.push(msg)
    }
  }
  return sortMessagesBySeq(merged)
}

export function combineConfirmedAndPending(confirmedList, pendingEntries, normalize = (x) => x) {
  const confirmed = Array.isArray(confirmedList) ? confirmedList : []
  const pending = Array.isArray(pendingEntries) ? pendingEntries : []
  if (!pending.length) return confirmed

  const result = confirmed.slice()
  for (const entry of pending) {
    const preview = entry?.preview
    if (!preview) continue
    const alreadyConfirmed = confirmed.some(
      (item) =>
        Boolean(item.uuid) &&
        item.send_id === preview.send_id &&
        item.client_msg_id &&
        item.client_msg_id === entry.client_msg_id
    )
    if (!alreadyConfirmed) {
      result.push(normalize({ ...preview, uuid: '', seq: 0, status: 0 }))
    }
  }
  return sortMessagesBySeq(result)
}

export function enqueueOutboxEntry(outboxMap, accountId, contactId, entry) {
  const key = conversationScopeKey(accountId, contactId)
  if (!key || !entry?.client_msg_id || !entry?.payload) return outboxMap
  const current = Array.isArray(outboxMap[key]) ? outboxMap[key] : []
  if (current.some((item) => item.client_msg_id === entry.client_msg_id)) {
    return outboxMap
  }
  return {
    ...outboxMap,
    [key]: [...current, entry],
  }
}

export function acknowledgeOutboxEntries(outboxMap, accountId, contactId, confirmedMessages) {
  const key = conversationScopeKey(accountId, contactId)
  if (!key || !Array.isArray(outboxMap[key]) || !outboxMap[key].length) return outboxMap
  if (!Array.isArray(confirmedMessages) || !confirmedMessages.length) return outboxMap

  const confirmedIds = new Set()
  for (const msg of confirmedMessages) {
    // Only remove from outbox once the server confirms persistence (uuid assigned).
    if (msg?.uuid && msg.client_msg_id && msg.send_id === accountId) {
      confirmedIds.add(msg.client_msg_id)
    }
  }
  if (!confirmedIds.size) return outboxMap

  const remaining = outboxMap[key].filter((entry) => !confirmedIds.has(entry.client_msg_id))
  if (remaining.length === outboxMap[key].length) return outboxMap
  const next = { ...outboxMap }
  if (remaining.length) {
    next[key] = remaining
  } else {
    delete next[key]
  }
  return next
}

export function listAccountOutboxPayloads(outboxMap, accountId) {
  if (!accountId || !outboxMap) return []
  const prefix = `${accountId}::`
  const payloads = []
  for (const [key, entries] of Object.entries(outboxMap)) {
    if (!key.startsWith(prefix) || !Array.isArray(entries)) continue
    for (const entry of entries) {
      if (entry?.payload) payloads.push(entry.payload)
    }
  }
  return payloads
}

export function findOutboxEntry(outboxMap, accountId, contactId, clientMsgId) {
  const key = conversationScopeKey(accountId, contactId)
  if (!key || !clientMsgId || !Array.isArray(outboxMap?.[key])) return null
  return outboxMap[key].find((entry) => entry.client_msg_id === clientMsgId) || null
}

export function getSyncCursor(cursorMap, accountId, contactId) {
  const key = conversationScopeKey(accountId, contactId)
  if (!key || !cursorMap) return 0
  return Number(cursorMap[key] || 0)
}

export function advanceSyncCursorFromHistory(cursorMap, accountId, contactId, historyMessages) {
  const key = conversationScopeKey(accountId, contactId)
  if (!key) return cursorMap
  const current = Number(cursorMap?.[key] || 0)
  const pageMax = getMaxSyncWatermark(historyMessages)
  const nextSeq = Math.max(current, pageMax)
  if (cursorMap?.[key] === nextSeq) return cursorMap
  return {
    ...cursorMap,
    [key]: nextSeq,
  }
}

export function getConversationReadSeq(readSeqMap, accountId, contactId) {
  const key = conversationScopeKey(accountId, contactId)
  if (!key || !readSeqMap) return 0
  return Number(readSeqMap[key] || 0)
}

export function advanceConversationReadSeq(readSeqMap, accountId, contactId, readSeq) {
  const key = conversationScopeKey(accountId, contactId)
  if (!key) return readSeqMap
  const current = Number(readSeqMap?.[key] || 0)
  const target = Math.max(0, Number(readSeq || 0))
  const next = Math.max(current, target)
  if (readSeqMap?.[key] === next) return readSeqMap
  return {
    ...readSeqMap,
    [key]: next,
  }
}

export function setConversationUnread(unreadMap, accountId, contactId, hasUnread) {
  const key = conversationScopeKey(accountId, contactId)
  if (!key) return unreadMap
  const current = Boolean(unreadMap?.[key])
  const desired = Boolean(hasUnread)
  if (current === desired) return unreadMap
  const next = { ...unreadMap }
  if (desired) {
    next[key] = true
  } else {
    delete next[key]
  }
  return next
}

export function shouldLightUnreadDot({ viewerId, activeViewingContactId, currentReadSeq, message }) {
  if (!viewerId || !message) return false
  if (message.send_id === viewerId) return false
  if (Number(message.status) === MESSAGE_STATUS_RECALLED) return false
  const type = Number(message.type)
  if (type !== 0 && type !== 1 && type !== 2 && type !== MESSAGE_TYPE_IMAGE) return false
  const contactId = resolveContactIdForMessage(viewerId, message)
  if (!contactId || activeViewingContactId === contactId) return false
  const seq = Number(message.seq || 0)
  if (seq <= 0) return true
  return seq > Number(currentReadSeq || 0)
}

export function messageBelongsToConversation(viewerId, contactId, message) {
  if (!viewerId || !contactId || !message) return false
  if (String(contactId).startsWith('G')) {
    return message.receive_id === contactId
  }
  return (
    (message.send_id === viewerId && message.receive_id === contactId) ||
    (message.send_id === contactId && message.receive_id === viewerId)
  )
}

export function extractShortFileType(fileName = '', mimeType = '') {
  const dotIndex = String(fileName).lastIndexOf('.')
  if (dotIndex > -1 && dotIndex < fileName.length - 1) {
    const ext = fileName.slice(dotIndex + 1).trim().toLowerCase()
    if (ext && [...ext].length <= 10) {
      return ext
    }
  }
  const slashIndex = String(mimeType).lastIndexOf('/')
  const subType = slashIndex > -1 ? mimeType.slice(slashIndex + 1) : String(mimeType)
  const clean = subType.split(';')[0].trim().toLowerCase()
  return [...clean].slice(0, 10).join('')
}

// createConversationSyncController coordinates conversation initialization,
// WebSocket push buffering before session readiness, serialized catch-up passes
// with queued re-runs when reconnect fires mid-catch-up, and strict isolation
// across conversation switches.
export function createConversationSyncController({
  pageLimit = 200,
  maxPages = 20,
  normalize = (x) => x,
  fetchHistoryPage,
  getCursor,
  onAcknowledge,
  onAdvanceCursor,
  onMessagesChange,
  onCatchUpError,
  onCatchUpSuccess,
}) {
  let current = null
  let nextVersion = 0

  function beginConversation(userId, contactId) {
    const state = {
      version: ++nextVersion,
      userId,
      contactId,
      ready: false,
      running: false,
      rerunRequested: false,
      bufferedPushes: [],
      messages: [],
    }
    current = state
    onMessagesChange?.([], state)
    return state.version
  }

  function invalidate() {
    nextVersion += 1
    current = null
  }

  function receiveRealtimePush(message) {
    const state = current
    if (!state || !message) return false
    const type = Number(message.type)
    if (type !== 0 && type !== 2 && type !== MESSAGE_TYPE_IMAGE) return false
    if (!messageBelongsToConversation(state.userId, state.contactId, message)) {
      return false
    }
    if (!state.ready) {
      // Buffer pushes that arrive while loadConversation is in flight (including
      // after getMessageList returned on the server but before sessionId is set).
      state.bufferedPushes.push(message)
      return true
    }
    state.messages = mergeConfirmedMessages(state.messages, [message], normalize)
    onMessagesChange?.(state.messages, state)
    return true
  }

  function applyConfirmedUpdate(message) {
    const state = current
    if (!state || !state.ready || !message) return false
    if (!messageBelongsToConversation(state.userId, state.contactId, message)) {
      return false
    }
    state.messages = mergeConfirmedMessages(state.messages, [message], normalize)
    onMessagesChange?.(state.messages, state)
    return true
  }

  function completeInitialLoad(version, historyMessages) {
    const state = current
    if (!state || state.version !== version) return false
    const historyItems = Array.isArray(historyMessages) ? historyMessages : []
    const buffered = state.bufferedPushes.splice(0, state.bufferedPushes.length)

    onAcknowledge?.(state.userId, state.contactId, [...historyItems, ...buffered])
    // Only the contiguous HTTP history snapshot advances syncCursor; buffered
    // WebSocket pushes merge for display and deduplicate by uuid / client_msg_id.
    onAdvanceCursor?.(state.userId, state.contactId, historyItems)

    state.messages = mergeConfirmedMessages([], [...historyItems, ...buffered], normalize)
    state.ready = true
    onMessagesChange?.(state.messages, state)

    // Always run an incremental catch-up once ready to close any gap between
    // the initial history query and session readiness (plus any queued reconnect).
    void requestCatchUp(version)
    return true
  }

  async function requestCatchUp(targetVersion = current?.version) {
    const state = current
    if (!state || state.version !== targetVersion) return false
    if (!state.ready) {
      state.rerunRequested = true
      return false
    }
    if (state.running) {
      // Remember that a new reconnect/catch-up arrived while a request was in flight.
      state.rerunRequested = true
      return false
    }

    state.running = true
    try {
      while (current === state) {
        state.rerunRequested = false
        let cursor = Number(getCursor(state.userId, state.contactId) || 0)
        let receivedAny = false

        for (let page = 0; page < maxPages; page++) {
          const batch = await fetchHistoryPage({
            userId: state.userId,
            contactId: state.contactId,
            afterSeq: cursor,
            limit: pageLimit,
          })
          // Discard immediately if the user switched conversations or unmounted.
          if (current !== state) return false

          const items = Array.isArray(batch) ? batch : []
          if (!items.length) break
          receivedAny = true

          onAcknowledge?.(state.userId, state.contactId, items)
          state.messages = mergeConfirmedMessages(state.messages, items, normalize)
          onAdvanceCursor?.(state.userId, state.contactId, items)
          onMessagesChange?.(state.messages, state)

          const pageMax = getMaxSyncWatermark(items)
          const nextCursor = Number(getCursor(state.userId, state.contactId) || 0)
          if (items.length < pageLimit || pageMax <= cursor) break
          cursor = nextCursor
        }

        if (current !== state) return false
        onCatchUpSuccess?.({ receivedAny, state })

        if (!state.rerunRequested) {
          break
        }
      }
      return true
    } catch (error) {
      if (current === state) {
        onCatchUpError?.(error, state)
      }
      return false
    } finally {
      state.running = false
    }
  }

  return {
    beginConversation,
    completeInitialLoad,
    requestCatchUp,
    receiveRealtimePush,
    applyConfirmedUpdate,
    invalidate,
    getState: () => current,
  }
}
