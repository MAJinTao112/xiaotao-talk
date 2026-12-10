import assert from 'node:assert/strict'
import test from 'node:test'
import axios from 'axios'

globalThis.window = { location: new URL('https://localhost') }
const { default: store } = await import('../src/store/index.js')

function setupConversation(accountId) {
  const contactId = 'U_PEER'
  const scope = { accountId, contactId }
  store.commit('setUserInfo', { uuid: accountId })
  const hasUnread = () => store.getters.hasUnread(accountId, contactId)
  const push = (seq) => {
    store.commit('recordKnownPeerSeq', { ...scope, seq })
    store.commit('setSessionUnread', { ...scope, hasUnread: true })
  }
  return { scope, contactId, hasUnread, push }
}

const acknowledged = (seq) => ({ data: { code: 200, data: { last_read_seq: seq, has_unread: false } } })

test('failed read does not clear the red dot; successful retry does', async (t) => {
  const { scope, contactId, hasUnread, push } = setupConversation('U_READ_FAILURE')
  push(5)
  let attempts = 0
  t.mock.method(axios, 'post', async (url, body) => {
    assert.ok(url.endsWith('/session/markRead'))
    assert.equal(body.read_seq, 5)
    attempts += 1
    return attempts === 1 ? { data: { code: 503 } } : acknowledged(5)
  })
  const read = () => store.dispatch('markConversationRead', { contactId, readSeq: 5 })
  assert.equal(await read(), false)
  assert.equal(hasUnread(), true)
  assert.equal(store.getters.readSeq(scope.accountId, contactId), 0)
  const retry = read()
  assert.equal(hasUnread(), true, 'only the acknowledged result can clear unread')
  assert.equal(await retry, true)
  assert.equal(hasUnread(), false)
})

test('a read acknowledgement cannot clear a newer unread WebSocket message', async (t) => {
  const { contactId, hasUnread, push } = setupConversation('U_READ_RACE')
  push(5)
  let respond
  t.mock.method(axios, 'post', () => new Promise((resolve) => { respond = resolve }))
  const firstRead = store.dispatch('markConversationRead', { contactId, readSeq: 5 })
  push(6)
  respond(acknowledged(5))
  assert.equal(await firstRead, true)
  assert.equal(hasUnread(), true)

  const secondRead = store.dispatch('markConversationRead', { contactId, readSeq: 6 })
  respond(acknowledged(6))
  assert.equal(await secondRead, true)
  assert.equal(hasUnread(), false)
})

test('a stale list cannot clear a newer push or resurrect a confirmed read', async (t) => {
  const { scope, contactId, hasUnread, push } = setupConversation('U_LIST_RACE')
  const loadList = () => {
    const requestedRevision = store.state.unreadRevision
    return (serverValue) => store.commit('syncServerUnread', {
      ...scope, requestedRevision, hasUnread: serverValue,
    })
  }

  const outdatedList = loadList()
  push(7)
  outdatedList(false)
  assert.equal(hasUnread(), true)

  const beforeRead = loadList()
  t.mock.method(axios, 'post', async () => acknowledged(7))
  assert.equal(await store.dispatch('markConversationRead', { contactId, readSeq: 7 }), true)
  beforeRead(true)
  assert.equal(hasUnread(), false)

  loadList()(true)
  assert.equal(hasUnread(), true, 'fresh server results are still applied')
  loadList()(false)
  assert.equal(hasUnread(), false)
})
