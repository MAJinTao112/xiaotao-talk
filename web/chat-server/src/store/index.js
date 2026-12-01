import { createStore } from 'vuex'

const sameOrigin = process.env.NODE_ENV === 'production' || process.env.VUE_APP_USE_DEV_PROXY === 'true'
const proxiedBackendUrl = `${window.location.origin}/api`
const proxiedWsUrl =
  `${window.location.protocol === 'https:' ? 'wss:' : 'ws:'}//${window.location.host}`

export default createStore({
  state: {
    // web服务器地址
    // backendUrl: 'https://192.168.2.114:8000',
    // wsUrl: 'wss://192.168.2.114:8000',
    backendUrl: sameOrigin ? proxiedBackendUrl : 'https://127.0.0.1:8000',
    wsUrl: sameOrigin ? proxiedWsUrl : 'wss://127.0.0.1:8000',
    // 信令服务器地址
    // signalUrl: 'wss://127.0.0.1:8001',
    userInfo: (sessionStorage.getItem('userInfo') && JSON.parse(sessionStorage.getItem('userInfo'))) || {},
    socket: null,
  },
  getters: {
  },
  mutations: {
    setUserInfo(state, userInfo) {
      state.userInfo = userInfo;
      sessionStorage.setItem('userInfo', JSON.stringify(userInfo));
    },
    cleanUserInfo(state) {
      state.userInfo = {};
      sessionStorage.removeItem('userInfo');
    }
  },
  actions: {
  },
  modules: {
  }
})
