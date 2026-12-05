<script setup>
import { reactive, shallowRef } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useAccountForm } from '@/composables/useAccountForm'
import AuthShell from '@/components/AuthShell.vue'

const router = useRouter()
const resetting = shallowRef(false)
const loginData = reactive({ telephone: '', sms_code: '', password: '' })
const { submit, sendCode } = useAccountForm()
const handleRegister = () => router.push({ name: 'Register' })
const handleLogin = () => router.push({ name: 'Login' })
const sendSmsCode = () => sendCode(loginData.telephone)

async function handleSmsLogin() {
  if (!loginData.sms_code) return ElMessage.warning('请输入验证码')
  if (resetting.value) {
    if (!loginData.password) return ElMessage.warning('请输入新密码')
    if (await submit('/user/resetPassword', loginData)) handleLogin()
  } else {
    const { telephone, sms_code } = loginData
    await submit('/user/smsLogin', { telephone, sms_code }, true)
  }
}
</script>

<template>
  <AuthShell eyebrow="账号验证" :title="resetting ? '重置密码' : '验证码登录'" :description="resetting ? '通过短信验证设置新密码。' : '输入手机号和短信验证码登录。'">
    <el-form :model="loginData" label-position="top" class="auth-form" @submit.prevent="handleSmsLogin">
      <el-form-item label="手机号" prop="telephone" :rules="[{ required: true, message: '请输入手机号', trigger: 'blur' }]">
        <el-input v-model="loginData.telephone" placeholder="请输入手机号" autocomplete="tel" inputmode="tel" />
      </el-form-item>
      <el-form-item label="验证码" prop="sms_code" :rules="[{ required: true, message: '请输入验证码', trigger: 'blur' }]">
        <div class="auth-code-field">
          <el-input v-model="loginData.sms_code" placeholder="请输入验证码" autocomplete="one-time-code" inputmode="numeric" />
          <el-button native-type="button" @click="sendSmsCode">获取验证码</el-button>
        </div>
      </el-form-item>
      <el-form-item v-if="resetting" label="新密码" prop="password">
        <el-input v-model="loginData.password" type="password" autocomplete="new-password" show-password />
      </el-form-item>
      <el-button type="primary" native-type="submit" class="auth-submit">
        {{ resetting ? '重置密码' : '登录' }}<el-icon aria-hidden="true"><ArrowRight /></el-icon>
      </el-button>
    </el-form>
    <template #links>
      <button type="button" @click="handleRegister">创建账号</button>
      <button type="button" @click="handleLogin">密码登录</button>
      <button type="button" @click="resetting = !resetting">{{ resetting ? '验证码登录' : '忘记密码' }}</button>
    </template>
  </AuthShell>
</template>
