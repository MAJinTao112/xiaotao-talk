import axios from 'axios'
import { markRaw } from 'vue'
import { createStore } from 'vuex'

const backendUrl = `${window.location.origin}/api`
const wsUrl = `${window.location.protocol === 'https:' ? 'wss:' : 'ws:'}//${window.location.host}`

export default createStore({
  state: { backendUrl, wsUrl, userInfo: {}, socket: null },
  mutations: {
    setUserInfo(state, profile) {
      const avatar = profile.avatar?.startsWith('/') ? backendUrl + profile.avatar : profile.avatar
      state.userInfo = { ...profile, avatar }
    },
    setSocket(state, socket) {
      state.socket = socket
    },
  },
  actions: {
    acceptLogin({ state, commit, dispatch }, profile) {
      if (state.socket) state.socket.close()
      commit('setUserInfo', profile)
      const socket = markRaw(new WebSocket(wsUrl + '/wss'))
      commit('setSocket', socket)
      socket.addEventListener('close', ({ code }) => {
        if (state.socket !== socket) return
        commit('setSocket', null)
        if (code === 1008) dispatch('clearLogin')
      }, { once: true })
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
      const socket = state.socket
      commit('setSocket', null)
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
