<script setup>
import { reactive } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useAccountForm } from '@/composables/useAccountForm'
import AuthShell from '@/components/AuthShell.vue'

const router = useRouter()
const registerData = reactive({ nickname: '', telephone: '', password: '', sms_code: '' })
const { submit, sendCode } = useAccountForm()
const handleLogin = () => router.push({ name: 'Login' })
const handleSmsLogin = () => router.push({ name: 'smsLogin' })
const sendSmsCode = () => sendCode(registerData.telephone)

function handleRegister() {
  if (registerData.nickname.length < 3 || registerData.nickname.length > 10) {
    return ElMessage.warning('昵称长度在 3 到 10 个字符')
  }
  if (!registerData.password || !registerData.sms_code) return ElMessage.warning('请填写密码和验证码')
  return submit('/register', registerData, true)
}
</script>

<template>
  <AuthShell eyebrow="创建账号" title="注册 xiaotao talk" description="填写以下信息，开始你的第一段对话。">
    <el-form :model="registerData" label-position="top" class="auth-form" @submit.prevent="handleRegister">
      <el-form-item label="昵称" prop="nickname" required :rules="[{ required: true, message: '此项为必填项', trigger: 'blur' }, { min: 3, max: 10, message: '昵称长度在 3 到 10 个字符', trigger: 'blur' }]">
        <el-input v-model="registerData.nickname" placeholder="请输入昵称" autocomplete="nickname" />
      </el-form-item>
      <el-form-item label="手机号" prop="telephone" :rules="[{ required: true, message: '请输入手机号', trigger: 'blur' }]">
        <el-input v-model="registerData.telephone" placeholder="请输入手机号" autocomplete="tel" inputmode="tel" />
      </el-form-item>
      <el-form-item label="密码" prop="password" :rules="[{ required: true, message: '请输入密码', trigger: 'blur' }]">
        <el-input v-model="registerData.password" placeholder="请输入密码" autocomplete="new-password" type="password" show-password />
      </el-form-item>
      <el-form-item label="验证码" prop="sms_code" :rules="[{ required: true, message: '请输入验证码', trigger: 'blur' }]">
        <div class="auth-code-field">
          <el-input v-model="registerData.sms_code" placeholder="请输入验证码" autocomplete="one-time-code" inputmode="numeric" />
          <el-button native-type="button" @click="sendSmsCode">获取验证码</el-button>
        </div>
      </el-form-item>
      <el-button type="primary" native-type="submit" class="auth-submit">
        创建账号<el-icon aria-hidden="true"><ArrowRight /></el-icon>
      </el-button>
    </el-form>
    <template #links>
      <button type="button" @click="handleLogin">返回登录</button>
      <button type="button" @click="handleSmsLogin">验证码登录</button>
    </template>
  </AuthShell>
</template>
