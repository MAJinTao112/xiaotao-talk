import axios from 'axios'
import { markRaw } from 'vue'
import { createStore } from 'vuex'
import {
  MESSAGE_STATUS_RECALLED,
  acknowledgeOutboxEntries,
  advanceConversationReadSeq,
  advanceSyncCursorFromHistory,
  conversationScopeKey,
  enqueueOutboxEntry,
  findOutboxEntry,
  getConversationReadSeq,
  getSyncCursor,
  listAccountOutboxPayloads,
  resolveContactIdForMessage,
  setConversationUnread,
  shouldLightUnreadDot,
} from '../utils/chatSync.js'

const backendUrl = `${window.location.origin}/api`
const wsUrl = `${window.location.protocol === 'https:' ? 'wss:' : 'ws:'}//${window.location.host}`

let reconnectTimer = null
let reconnectDelayMs = 1000
let momentBadgeRequest = 0

function clearReconnectTimer() {
  if (reconnectTimer) {
    clearTimeout(reconnectTimer)
    reconnectTimer = null
  }
}

function recordUnreadChange(state, key) {
  state.unreadRevision += 1
  state.unreadRevisions[key] = state.unreadRevision
}

export default createStore({
  state: {
    backendUrl,
    wsUrl,
    userInfo: {},
    socket: null,
    socketOpenCount: 0,
    sessionListVersion: 0,
    activeViewingContactId: '',
    outbox: {},
    syncCursors: {},
    unreadMap: {},
    readSeqMap: {},
    knownPeerSeqMap: {},
    unreadRevision: 0,
    unreadRevisions: {},
    momentUnread: 0,
    momentActivityVersion: 0,
    momentActivityHint: null,
  },
  getters: {
    pendingMessages: (state) => (accountId, contactId) => {
      const key = conversationScopeKey(accountId, contactId)
      return key && Array.isArray(state.outbox[key]) ? state.outbox[key] : []
    },
    syncCursor: (state) => (accountId, contactId) => {
      return getSyncCursor(state.syncCursors, accountId, contactId)
    },
    hasUnread: (state) => (accountId, contactId) => {
      const key = conversationScopeKey(accountId, contactId)
      return Boolean(key && state.unreadMap[key])
    },
    readSeq: (state) => (accountId, contactId) => {
      return getConversationReadSeq(state.readSeqMap, accountId, contactId)
    },
  },
  mutations: {
    setUserInfo(state, profile) {
      if (state.userInfo.uuid !== profile.uuid) {
        momentBadgeRequest += 1
        state.momentUnread = 0
        state.momentActivityVersion = 0
        state.momentActivityHint = null
      }
      const avatar = profile.avatar?.startsWith('/') ? backendUrl + profile.avatar : profile.avatar
      state.userInfo = { ...profile, avatar }
    },
    setSocket(state, socket) {
      state.socket = socket
    },
    incrementSocketOpenCount(state) {
      state.socketOpenCount += 1
    },
    bumpSessionListVersion(state) {
      state.sessionListVersion += 1
    },
    setMomentUnread(state, count) {
      state.momentUnread = count
    },
    bumpMomentActivity(state) {
      state.momentActivityVersion += 1
    },
    receiveMomentActivity(state, uuid) {
      state.momentActivityVersion += 1
      state.momentActivityHint = { uuid }
    },
    setActiveViewingContact(state, contactId) {
      state.activeViewingContactId = contactId || ''
    },
    enqueuePendingMessage(state, { accountId, contactId, entry }) {
      state.outbox = enqueueOutboxEntry(state.outbox, accountId, contactId, entry)
    },
    acknowledgeMessages(state, { accountId, contactId, messages }) {
      state.outbox = acknowledgeOutboxEntries(state.outbox, accountId, contactId, messages)
    },
    advanceSyncCursor(state, { accountId, contactId, messages }) {
      state.syncCursors = advanceSyncCursorFromHistory(state.syncCursors, accountId, contactId, messages)
    },
    setSessionUnread(state, { accountId, contactId, hasUnread }) {
      const next = setConversationUnread(state.unreadMap, accountId, contactId, hasUnread)
      if (next === state.unreadMap) return
      state.unreadMap = next
      recordUnreadChange(state, conversationScopeKey(accountId, contactId))
    },
    syncServerUnread(state, { accountId, contactId, hasUnread, requestedRevision }) {
      const key = conversationScopeKey(accountId, contactId)
      if (!key || (state.unreadRevisions[key] || 0) > requestedRevision) return
      if (hasUnread && state.activeViewingContactId === contactId) {
        return
      }
      state.unreadMap = setConversationUnread(state.unreadMap, accountId, contactId, hasUnread)
    },
    recordKnownPeerSeq(state, { accountId, contactId, seq }) {
      const key = conversationScopeKey(accountId, contactId)
      const numericSeq = Number(seq || 0)
      if (!key || numericSeq <= 0) return
      const current = Number(state.knownPeerSeqMap[key] || 0)
      if (numericSeq > current) {
        state.knownPeerSeqMap = { ...state.knownPeerSeqMap, [key]: numericSeq }
        recordUnreadChange(state, key)
      }
    },
    advanceReadProgress(state, { accountId, contactId, readSeq, latestPeerSeq = 0, serverHasUnread }) {
      const key = conversationScopeKey(accountId, contactId)
      const previousRead = getConversationReadSeq(state.readSeqMap, accountId, contactId)
      if (!key || readSeq < previousRead) return
      const previousUnread = Boolean(state.unreadMap[key])
      state.readSeqMap = advanceConversationReadSeq(state.readSeqMap, accountId, contactId, readSeq)
      const knownPeerSeq = Math.max(
        Number(latestPeerSeq || 0),
        Number(state.knownPeerSeqMap[key] || 0)
      )
      const stillUnread = serverHasUnread || knownPeerSeq > readSeq
      state.unreadMap = setConversationUnread(state.unreadMap, accountId, contactId, stillUnread)
      if (readSeq !== previousRead || stillUnread !== previousUnread) {
        recordUnreadChange(state, key)
      }
    },
    clearConversationSyncState(state, { accountId, contactId }) {
      const key = conversationScopeKey(accountId, contactId)
      if (!key) return
      recordUnreadChange(state, key)
      if (state.outbox[key]) {
        const nextOutbox = { ...state.outbox }
        delete nextOutbox[key]
        state.outbox = nextOutbox
      }
      if (key in state.syncCursors) {
        const nextCursors = { ...state.syncCursors }
        delete nextCursors[key]
        state.syncCursors = nextCursors
      }
      if (key in state.unreadMap) {
        const nextUnread = { ...state.unreadMap }
        delete nextUnread[key]
        state.unreadMap = nextUnread
      }
      if (key in state.readSeqMap) {
        const nextRead = { ...state.readSeqMap }
        delete nextRead[key]
        state.readSeqMap = nextRead
      }
      if (key in state.knownPeerSeqMap) {
        const nextKnown = { ...state.knownPeerSeqMap }
        delete nextKnown[key]
        state.knownPeerSeqMap = nextKnown
      }
    },
  },
  actions: {
    async refreshMomentBadge({ state, commit }) {
      const account = state.userInfo.uuid
      if (!account) return
      const request = ++momentBadgeRequest
      try {
        const { data } = await axios.post(backendUrl + '/moment/notifications', { count_only: true })
        const count = data?.data?.unread_count
        if (request === momentBadgeRequest && state.userInfo.uuid === account &&
            data.code === 200 && Number.isSafeInteger(count) && count >= 0) {
          commit('setMomentUnread', count)
        }
      } catch {
        // Keep the last confirmed badge; reconnect/poll can recover.
      }
    },
    async readMomentNotifications({ state, commit, dispatch }, ids) {
      const account = state.userInfo.uuid
      if (!account) return false
      try {
        for (let start = 0; start < ids.length; start += 100) {
          if (state.userInfo.uuid !== account) return false
          const { data } = await axios.post(backendUrl + '/moment/notifications/read', { ids: ids.slice(start, start + 100) })
          if (data?.code !== 200) return false
        }
        return state.userInfo.uuid === account
      } catch {
        return false
      } finally {
        if (state.userInfo.uuid === account) {
          commit('bumpMomentActivity')
          void dispatch('refreshMomentBadge')
        }
      }
    },
    async markConversationRead({ state, commit }, { contactId, readSeq, latestPeerSeq = 0 }) {
      const accountId = state.userInfo.uuid
      if (!accountId || !contactId) return false
      const safeSeq = Number(readSeq)
      if (!Number.isSafeInteger(safeSeq) || safeSeq <= 0) return true
      const previousRead = getConversationReadSeq(state.readSeqMap, accountId, contactId)
      if (safeSeq <= previousRead) return true
      try {
        const { data } = await axios.post(backendUrl + '/session/markRead', {
          user_id: accountId,
          target_id: contactId,
          read_seq: safeSeq,
        })
        const confirmedSeq = Number(data?.data?.last_read_seq)
        if (data?.code === 200 && Number.isSafeInteger(confirmedSeq) && typeof data.data.has_unread === 'boolean') {
          if (state.userInfo.uuid !== accountId) return false
          commit('advanceReadProgress', {
            accountId,
            contactId,
            readSeq: confirmedSeq,
            latestPeerSeq,
            serverHasUnread: data.data.has_unread,
          })
          if (contactId.startsWith('G') && data.data.has_unread) commit('bumpSessionListVersion')
          return confirmedSeq >= safeSeq
        }
      } catch (err) {
        console.error('markConversationRead failed:', err)
      }
      return false
    },
    flushOutbox({ state }) {
      const socket = state.socket
      const accountId = state.userInfo.uuid
      if (!accountId || !socket || socket.readyState !== WebSocket.OPEN) return
      const payloads = listAccountOutboxPayloads(state.outbox, accountId)
      for (const payload of payloads) {
        socket.send(JSON.stringify(payload))
      }
    },
    retryOutboxMessage({ state }, { accountId, contactId, clientMsgId }) {
      const entry = findOutboxEntry(state.outbox, accountId, contactId, clientMsgId)
      if (!entry?.payload) return false
      const socket = state.socket
      if (!socket || socket.readyState !== WebSocket.OPEN) return false
      socket.send(JSON.stringify(entry.payload))
      return true
    },
    connectSocket({ state, commit, dispatch }) {
      clearReconnectTimer()
      if (!state.userInfo.uuid) return
      if (state.socket) state.socket.close()
      const socket = markRaw(new WebSocket(wsUrl + '/wss'))
      commit('setSocket', socket)
      socket.addEventListener('message', (event) => {
        if (state.socket !== socket || !state.userInfo.uuid) return
        let message
        try {
          message = JSON.parse(event.data)
        } catch {
          return
        }
        if (message?.event === 'moment_activity') {
          commit('receiveMomentActivity', message.moment_uuid)
          void dispatch('refreshMomentBadge')
          return
        }
        const viewerId = state.userInfo.uuid
        const contactId = resolveContactIdForMessage(viewerId, message)
        if (message?.uuid && message?.client_msg_id && message.send_id === viewerId && contactId) {
          commit('acknowledgeMessages', {
            accountId: viewerId,
            contactId,
            messages: [message],
          })
        }
        if (contactId && message?.send_id && message.send_id !== viewerId && Number(message.seq || 0) > 0) {
          commit('recordKnownPeerSeq', {
            accountId: viewerId,
            contactId,
            seq: Number(message.seq),
          })
        }
        if (
          contactId &&
          shouldLightUnreadDot({
            viewerId,
            activeViewingContactId: state.activeViewingContactId,
            currentReadSeq: getConversationReadSeq(state.readSeqMap, viewerId, contactId),
            message,
          })
        ) {
          commit('setSessionUnread', {
            accountId: viewerId,
            contactId,
            hasUnread: true,
          })
          commit('bumpSessionListVersion')
        } else if (contactId?.startsWith('G') && Number(message.status) === MESSAGE_STATUS_RECALLED) {
          // A recalled mention no longer warrants an @ badge, even if other messages stay unread.
          commit('bumpSessionListVersion')
        }
      })
      socket.addEventListener('open', () => {
        if (state.socket !== socket) return
        reconnectDelayMs = 1000
        commit('incrementSocketOpenCount')
        commit('bumpSessionListVersion')
        dispatch('flushOutbox')
        dispatch('refreshMomentBadge')
      }, { once: true })
      socket.addEventListener('close', ({ code }) => {
        if (state.socket !== socket) return
        commit('setSocket', null)
        if (code === 1008) {
          dispatch('clearLogin')
          return
        }
        if (state.userInfo.uuid) {
          const delay = reconnectDelayMs
          reconnectDelayMs = Math.min(reconnectDelayMs * 2, 10000)
          reconnectTimer = setTimeout(() => {
            reconnectTimer = null
            dispatch('connectSocket')
          }, delay)
        }
      }, { once: true })
    },
    acceptLogin({ commit, dispatch }, profile) {
      commit('setUserInfo', profile)
      commit('setActiveViewingContact', '')
      dispatch('connectSocket')
      dispatch('refreshMomentBadge')
    },
    async restoreSession({ state, dispatch }) {
      if (state.userInfo.uuid) return true
      try {
        const { data } = await axios.post(backendUrl + '/user/getUserInfo', {})
        if (data.code !== 200 || !data.data?.uuid) return false
        await dispatch('acceptLogin', data.data)
        return true
      } catch {
        return false
      }
    },
    clearLogin({ state, commit }) {
      clearReconnectTimer()
      reconnectDelayMs = 1000
      const socket = state.socket
      commit('setSocket', null)
      commit('setActiveViewingContact', '')
      commit('setUserInfo', {})
      socket?.close()
    },
    async logout({ dispatch }) {
      const { data } = await axios.post(backendUrl + '/user/wsLogout')
      if (data.code !== 200) throw new Error(data.message)
      await dispatch('clearLogin')
    },
  },
})
