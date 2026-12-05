<script setup>
import { reactive } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useAccountForm } from '@/composables/useAccountForm'
import AuthShell from '@/components/AuthShell.vue'

const router = useRouter()
const loginData = reactive({ telephone: '', password: '' })
const { submit } = useAccountForm()
const handleRegister = () => router.push({ name: 'Register' })
const handleSmsLogin = () => router.push({ name: 'smsLogin' })

function handleLogin() {
  if (!loginData.password) return ElMessage.warning('请输入密码')
  return submit('/login', loginData, true)
}
</script>

<template>
  <AuthShell eyebrow="登录账号" title="密码登录" description="登录后继续你的对话。">
    <el-form :model="loginData" label-position="top" class="auth-form" @submit.prevent="handleLogin">
      <el-form-item label="账号" prop="telephone" :rules="[{ required: true, message: '请输入账号', trigger: 'blur' }]">
        <el-input v-model="loginData.telephone" placeholder="请输入账号" autocomplete="username" inputmode="numeric" />
      </el-form-item>
      <el-form-item label="密码" prop="password" :rules="[{ required: true, message: '请输入密码', trigger: 'blur' }]">
        <el-input v-model="loginData.password" placeholder="请输入密码" autocomplete="current-password" type="password" show-password />
      </el-form-item>
      <el-button type="primary" native-type="submit" class="auth-submit">
        登录<el-icon aria-hidden="true"><ArrowRight /></el-icon>
      </el-button>
    </el-form>
    <template #links>
      <button type="button" @click="handleRegister">创建账号</button>
      <button type="button" @click="handleSmsLogin">验证码登录</button>
    </template>
  </AuthShell>
</template>
