import assert from 'node:assert/strict'
import test from 'node:test'
import {
  MESSAGE_STATUS_RECALLED,
  MESSAGE_TYPE_IMAGE,
  acknowledgeOutboxEntries,
  advanceConversationReadSeq,
  advanceSyncCursorFromHistory,
  combineConfirmedAndPending,
  createConversationSyncController,
  enqueueOutboxEntry,
  extractShortFileType,
  getConversationReadSeq,
  getMaxPeerSeq,
  getMaxSyncWatermark,
  getSyncCursor,
  listAccountOutboxPayloads,
  mergeConfirmedMessages,
  setConversationUnread,
  shouldLightUnreadDot,
} from '../src/utils/chatSync.js'

test('outbox survives switching conversations and only deletes after server confirmation', () => {
  const accountA = 'U_ALICE'
  const accountB = 'U_OTHER_ACCOUNT'
  const chat1 = 'U_BOB'
  const chat2 = 'U_CAROL'

  let outbox = {}
  const payload = {
    session_id: 'S_AB',
    client_msg_id: 'cid-offline-1',
    type: 0,
    content: 'sent while offline',
    send_id: accountA,
    receive_id: chat1,
  }
  outbox = enqueueOutboxEntry(outbox, accountA, chat1, {
    client_msg_id: payload.client_msg_id,
    payload,
    preview: { ...payload, created_at: '2026-12-10 16:00:00' },
  })
  outbox = enqueueOutboxEntry(outbox, accountB, chat1, {
    client_msg_id: 'cid-other-account',
    payload: { ...payload, send_id: accountB, client_msg_id: 'cid-other-account' },
    preview: { ...payload, send_id: accountB, client_msg_id: 'cid-other-account' },
  })

  // Switching away from chat1 to chat2 clears chat1's view messageList = [],
  // then returning to chat1 reloads confirmed history from DB (still without the offline msg).
  const chat1ReloadedConfirmed = [
    { uuid: 'M1', seq: 1, status: 1, send_id: chat1, receive_id: accountA, content: 'earlier' },
  ]
  const displayedInChat1 = combineConfirmedAndPending(
    chat1ReloadedConfirmed,
    outbox[`${accountA}::${chat1}`]
  )
  assert.equal(displayedInChat1.length, 2)
  assert.equal(displayedInChat1[1].client_msg_id, 'cid-offline-1')
  assert.equal(displayedInChat1[1].status, 0)

  // Reconnect flushes only accountA's pending payloads with original client_msg_id,
  // and sending over WebSocket does NOT remove the entry from outbox yet.
  const flushed = listAccountOutboxPayloads(outbox, accountA)
  assert.equal(flushed.length, 1)
  assert.equal(flushed[0].client_msg_id, 'cid-offline-1')
  assert.equal(outbox[`${accountA}::${chat1}`].length, 1)
  assert.equal(outbox[`${accountA}::${chat2}`], undefined)

  // Server persistence confirmation (uuid assigned) finally removes it from accountA's outbox.
  const serverSavedEcho = {
    uuid: 'M2',
    seq: 2,
    status: 1,
    client_msg_id: 'cid-offline-1',
    send_id: accountA,
    receive_id: chat1,
    content: 'sent while offline',
  }
  outbox = acknowledgeOutboxEntries(outbox, accountA, chat1, [serverSavedEcho])
  assert.equal(outbox[`${accountA}::${chat1}`], undefined)
  // Other account's outbox entry is untouched.
  assert.equal(outbox[`${accountB}::${chat1}`].length, 1)
})

test('independent sync cursor recovers missed message #2 even after real-time push delivers #3', () => {
  const accountA = 'U_BOB'
  const peer = 'U_ALICE'

  let cursors = {}
  // Initial load succeeds up to seq = 1.
  const initialHistory = [
    { uuid: 'M1', seq: 1, status: 1, send_id: peer, receive_id: accountA, content: 'msg 1' },
  ]
  let messageList = mergeConfirmedMessages([], initialHistory)
  cursors = advanceSyncCursorFromHistory(cursors, accountA, peer, initialHistory)
  assert.equal(getSyncCursor(cursors, accountA, peer), 1)

  // Catch-up attempt #1 after reconnect fails (e.g. HTTP error) -> cursor MUST stay at 1!
  assert.equal(getSyncCursor(cursors, accountA, peer), 1)

  // Real-time WebSocket push delivers message #3 while #2 is still missing.
  // Display merges #3, but syncCursor MUST NOT advance to 3!
  const pushedMsg3 = {
    uuid: 'M3',
    seq: 3,
    status: 1,
    send_id: peer,
    receive_id: accountA,
    content: 'msg 3',
  }
  messageList = mergeConfirmedMessages(messageList, [pushedMsg3])
  assert.deepEqual(messageList.map((m) => m.seq), [1, 3])
  assert.equal(getSyncCursor(cursors, accountA, peer), 1)

  // Next catch-up retries from after_seq = 1 (the unadvanced syncCursor),
  // receives [#2, #3], fills in missing #2, deduplicates #3 by uuid, and advances cursor to 3.
  const retryCursor = getSyncCursor(cursors, accountA, peer)
  assert.equal(retryCursor, 1)
  const catchUpBatch = [
    { uuid: 'M2', seq: 2, status: 1, send_id: peer, receive_id: accountA, content: 'msg 2' },
    { uuid: 'M3', seq: 3, status: 1, send_id: peer, receive_id: accountA, content: 'msg 3' },
  ]
  messageList = mergeConfirmedMessages(messageList, catchUpBatch)
  cursors = advanceSyncCursorFromHistory(cursors, accountA, peer, catchUpBatch)

  assert.deepEqual(messageList.map((m) => m.uuid), ['M1', 'M2', 'M3'])
  assert.deepEqual(messageList.map((m) => m.seq), [1, 2, 3])
  assert.equal(getSyncCursor(cursors, accountA, peer), 3)
})

test('opening conversation does not lose WebSocket pushes arriving before sessionId is ready and deduplicates', async () => {
  const viewer = 'U_ALICE'
  const peer = 'U_BOB'
  let cursors = {}
  let rendered = []

  const controller = createConversationSyncController({
    fetchHistoryPage: async () => [],
    getCursor: (u, c) => getSyncCursor(cursors, u, c),
    onAdvanceCursor: (u, c, items) => {
      cursors = advanceSyncCursorFromHistory(cursors, u, c, items)
    },
    onMessagesChange: (messages) => {
      rendered = messages
    },
  })

  const version = controller.beginConversation(viewer, peer)

  // Suppose getMessageList returned [M1] from DB, and BEFORE openSession finishes
  // setting sessionId, WebSocket pushes M1 (duplicate) and M2 (brand-new message).
  assert.equal(
    controller.receiveRealtimePush({
      uuid: 'M1',
      seq: 1,
      type: 0,
      send_id: peer,
      receive_id: viewer,
      content: 'already in history',
    }),
    true
  )
  assert.equal(
    controller.receiveRealtimePush({
      uuid: 'M2',
      seq: 2,
      type: 0,
      send_id: peer,
      receive_id: viewer,
      content: 'arrived during openSession gap',
    }),
    true
  )
  // Pushes for a different conversation during init are ignored.
  assert.equal(
    controller.receiveRealtimePush({
      uuid: 'M_OTHER',
      seq: 1,
      type: 0,
      send_id: 'U_STRANGER',
      receive_id: viewer,
      content: 'wrong chat',
    }),
    false
  )

  controller.completeInitialLoad(version, [
    { uuid: 'M1', seq: 1, type: 0, send_id: peer, receive_id: viewer, content: 'already in history' },
  ])

  await new Promise((r) => setTimeout(r, 10))
  assert.deepEqual(rendered.map((m) => m.uuid), ['M1', 'M2'])
})

test('reconnect during active catch-up queues a follow-up pass and discards stale results on conversation switch', async () => {
  const viewer = 'U_ALICE'
  const chatA = 'U_BOB'
  const chatB = 'U_CAROL'
  let cursors = {}
  let rendered = []
  let activeChat = ''

  let resolveFirstFetch
  let chatAFetchCalls = 0

  const controller = createConversationSyncController({
    fetchHistoryPage: ({ contactId, afterSeq }) => {
      if (contactId === chatA) {
        chatAFetchCalls += 1
        if (chatAFetchCalls === 1) {
          // Initial post-load catch-up returns empty immediately.
          return Promise.resolve([])
        }
        if (chatAFetchCalls === 2) {
          // First reconnect catch-up is slow; a 2nd reconnect will fire while this is in flight!
          return new Promise((resolve) => {
            resolveFirstFetch = () =>
              resolve([{ uuid: 'MA_2', seq: 2, type: 0, send_id: chatA, receive_id: viewer, content: 'first pass' }])
          })
        }
        if (chatAFetchCalls === 3) {
          // Queued second pass must run starting from cursor = 2 and fetch seq = 3!
          assert.equal(afterSeq, 2)
          return Promise.resolve([
            { uuid: 'MA_3', seq: 3, type: 0, send_id: chatA, receive_id: viewer, content: 'queued second pass' },
          ])
        }
      }
      return Promise.resolve([])
    },
    getCursor: (u, c) => getSyncCursor(cursors, u, c),
    onAdvanceCursor: (u, c, items) => {
      cursors = advanceSyncCursorFromHistory(cursors, u, c, items)
    },
    onMessagesChange: (messages, state) => {
      activeChat = state.contactId
      rendered = messages
    },
  })

  const vA = controller.beginConversation(viewer, chatA)
  controller.completeInitialLoad(vA, [
    { uuid: 'MA_1', seq: 1, type: 0, send_id: chatA, receive_id: viewer, content: 'initial' },
  ])
  await new Promise((r) => setTimeout(r, 10))

  // Reconnect #1 starts an in-flight catch-up.
  const firstRunPromise = controller.requestCatchUp()
  await new Promise((r) => setTimeout(r, 5))

  // Reconnect #2 happens WHILE Reconnect #1's catch-up is still in flight!
  await controller.requestCatchUp()

  // Resolve Reconnect #1's HTTP response -> controller must automatically run Pass 2 and pick up MA_3!
  resolveFirstFetch()
  await firstRunPromise

  assert.equal(activeChat, chatA)
  assert.deepEqual(rendered.map((m) => m.uuid), ['MA_1', 'MA_2', 'MA_3'])
  assert.equal(getSyncCursor(cursors, viewer, chatA), 3)

  // Now verify conversation switch isolation: start slow catch-up in chatA, switch to chatB before it finishes.
  let resolveStaleChatA
  const controller2 = createConversationSyncController({
    fetchHistoryPage: ({ contactId }) => {
      if (contactId === chatA) {
        return new Promise((resolve) => {
          resolveStaleChatA = () =>
            resolve([{ uuid: 'MA_STALE', seq: 99, type: 0, send_id: chatA, receive_id: viewer, content: 'stale' }])
        })
      }
      return Promise.resolve([])
    },
    getCursor: (u, c) => getSyncCursor(cursors, u, c),
    onAdvanceCursor: (u, c, items) => {
      cursors = advanceSyncCursorFromHistory(cursors, u, c, items)
    },
    onMessagesChange: (messages, state) => {
      activeChat = state.contactId
      rendered = messages
    },
  })

  const v1 = controller2.beginConversation(viewer, chatA)
  controller2.completeInitialLoad(v1, [])
  await new Promise((r) => setTimeout(r, 5))

  // User switches to chatB while chatA's catch-up request is still pending!
  const v2 = controller2.beginConversation(viewer, chatB)
  controller2.completeInitialLoad(v2, [
    { uuid: 'MB_1', seq: 1, type: 0, send_id: chatB, receive_id: viewer, content: 'hello B' },
  ])
  resolveStaleChatA()
  await new Promise((r) => setTimeout(r, 10))

  assert.equal(activeChat, chatB)
  assert.deepEqual(rendered.map((m) => m.uuid), ['MB_1'])
  assert.equal(getSyncCursor(cursors, viewer, chatA), 3) // unchanged by stale 99!
})

test('extractShortFileType fits char(10) database column', () => {
  assert.equal(extractShortFileType('report.pdf', 'application/pdf'), 'pdf')
  assert.equal(
    extractShortFileType('archive', 'application/vnd.openxmlformats-officedocument'),
    'vnd.openxm'
  )
})

test('unread dot rules: ignores own messages, suppresses active chat, keeps readSeq monotonic and separate from syncCursor', () => {
  const viewer = 'U_ALICE'
  const bob = 'U_BOB'
  const group = 'G_TEAM'

  let unreadMap = {}
  let readSeqMap = {}
  let syncCursors = {}

  // Own message never lights unread dot.
  assert.equal(
    shouldLightUnreadDot({
      viewerId: viewer,
      activeViewingContactId: '',
      currentReadSeq: 0,
      message: { uuid: 'M1', seq: 1, type: 0, status: 1, send_id: viewer, receive_id: bob },
    }),
    false
  )

  // Peer message while viewing another chat lights unread dot.
  const bobMsg = { uuid: 'M2', seq: 2, type: MESSAGE_TYPE_IMAGE, status: 1, send_id: bob, receive_id: viewer }
  assert.equal(
    shouldLightUnreadDot({
      viewerId: viewer,
      activeViewingContactId: group,
      currentReadSeq: getConversationReadSeq(readSeqMap, viewer, bob),
      message: bobMsg,
    }),
    true
  )
  unreadMap = setConversationUnread(unreadMap, viewer, bob, true)
  assert.equal(unreadMap[`${viewer}::${bob}`], true)

  // Peer message arriving in the currently displayed active chat does NOT re-light unread dot.
  assert.equal(
    shouldLightUnreadDot({
      viewerId: viewer,
      activeViewingContactId: group,
      currentReadSeq: 0,
      message: { uuid: 'MG1', seq: 1, type: 0, status: 1, send_id: bob, receive_id: group },
    }),
    false
  )

  // Advancing syncCursor does NOT touch readSeqMap, and vice versa.
  syncCursors = advanceSyncCursorFromHistory(syncCursors, viewer, bob, [bobMsg])
  assert.equal(getSyncCursor(syncCursors, viewer, bob), 2)
  assert.equal(getConversationReadSeq(readSeqMap, viewer, bob), 0)
  // If load fails before display, unreadMap remains true.
  assert.equal(unreadMap[`${viewer}::${bob}`], true)

  // Successful display marks read up to seq 2; stale request with seq 1 cannot push readSeq back.
  readSeqMap = advanceConversationReadSeq(readSeqMap, viewer, bob, 2)
  readSeqMap = advanceConversationReadSeq(readSeqMap, viewer, bob, 1)
  assert.equal(getConversationReadSeq(readSeqMap, viewer, bob), 2)
  assert.equal(getMaxPeerSeq([bobMsg], viewer), 2)
})

test('recall state is terminal, redacts content and image url, and advances sync watermark via updated_seq', () => {
  const alice = 'U_ALICE'
  const bob = 'U_BOB'

  const originalImg = {
    uuid: 'M_IMG_1',
    client_msg_id: 'cid-img-1',
    seq: 5,
    updated_seq: 5,
    status: 1,
    type: MESSAGE_TYPE_IMAGE,
    send_id: alice,
    receive_id: bob,
    content: '',
    url: '/message/image/CI_SECRET.png',
    file_name: 'secret.png',
  }
  let list = mergeConfirmedMessages([], [originalImg])
  assert.equal(list[0].url, '/message/image/CI_SECRET.png')
  assert.equal(getMaxSyncWatermark(list), 5)

  // Recall event preserves uuid & seq=5, bumps updated_seq=8, sets status=2.
  const recallNotice = {
    uuid: 'M_IMG_1',
    client_msg_id: 'cid-img-1',
    seq: 5,
    updated_seq: 8,
    status: MESSAGE_STATUS_RECALLED,
    type: MESSAGE_TYPE_IMAGE,
    send_id: alice,
    receive_id: bob,
    content: 'should-be-stripped',
    url: '/message/image/CI_SECRET.png',
  }
  list = mergeConfirmedMessages(list, [recallNotice])
  assert.equal(list.length, 1)
  assert.equal(list[0].seq, 5)
  assert.equal(list[0].status, MESSAGE_STATUS_RECALLED)
  assert.equal(list[0].content, '')
  assert.equal(list[0].url, '')
  assert.equal(list[0].imageSrc, '')
  assert.equal(getMaxSyncWatermark(list), 8)

  // A delayed/duplicate pre-recall copy arriving afterwards MUST NOT overwrite recalled status or restore url!
  list = mergeConfirmedMessages(list, [originalImg])
  assert.equal(list.length, 1)
  assert.equal(list[0].status, MESSAGE_STATUS_RECALLED)
  assert.equal(list[0].url, '')
  assert.equal(list[0].content, '')
  assert.equal(list[0].updated_seq, 8)

  const originalTombstone = list[0]
  list = mergeConfirmedMessages(list, [recallNotice, { ...recallNotice, updated_seq: 7 }])
  assert.equal(list.length, 1)
  assert.equal(list[0], originalTombstone)
})
