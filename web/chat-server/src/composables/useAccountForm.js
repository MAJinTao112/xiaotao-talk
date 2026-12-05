import axios from 'axios'
import { ElMessage } from 'element-plus'
import { useRouter } from 'vue-router'
import { useStore } from 'vuex'

export function useAccountForm() {
  const router = useRouter()
  const store = useStore()

  async function submit(path, payload, login = false) {
    if (!/^1[3-9]\d{9}$/.test(payload.telephone)) {
      ElMessage.warning('请输入有效的 11 位手机号')
      return false
    }
    try {
      const { data } = await axios.post(store.state.backendUrl + path, payload)
      if (data.code !== 200) {
        ElMessage.error(data.message)
        return false
      }
      if (login) {
        await store.dispatch('acceptLogin', data.data)
        await router.replace({ name: 'SessionList' })
      }
      ElMessage.success(data.message)
      return true
    } catch (error) {
      ElMessage.error(error.response?.data?.message || '服务暂不可用，请稍后重试')
      return false
    }
  }

  return {
    submit,
    sendCode: (telephone) => submit('/user/sendSmsCode', { telephone }),
  }
}
