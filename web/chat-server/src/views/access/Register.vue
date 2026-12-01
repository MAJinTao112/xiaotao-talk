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

<script>
import { reactive, toRefs } from "vue";
import axios from "axios";
import { useRouter } from "vue-router";
import { ElMessage } from "element-plus";
import { useStore } from "vuex";
import AuthShell from "@/components/AuthShell.vue";
export default {
  name: "RegisterView",
  components: { AuthShell },
  setup() {
    const data = reactive({
      registerData: {
        telephone: "",
        password: "",
        nickname: "",
        sms_code: "",
      },
    });
    const router = useRouter();
    const store = useStore();
    const handleRegister = async () => {
      try {
        if (
          !data.registerData.nickname ||
          !data.registerData.telephone ||
          !data.registerData.password ||
          !data.registerData.sms_code
        ) {
          ElMessage.error("请填写完整注册信息。");
          return;
        }
        if (
          data.registerData.nickname.length < 3 ||
          data.registerData.nickname.length > 10
        ) {
          ElMessage.error("昵称长度在 3 到 10 个字符。");
          return;
        }
        if (!checkTelephoneValid()) {
          ElMessage.error("请输入有效的手机号码。");
          return;
        }
        const response = await axios.post(
          store.state.backendUrl + "/register",
          data.registerData
        ); // 发送POST请求
        if (response.data.code == 200) {
          ElMessage.success(response.data.message);
          console.log(response.data.message);
          // 查看avatar前缀有没有http
          if (!response.data.data.avatar.startsWith("http")) {
            response.data.data.avatar =
              store.state.backendUrl + response.data.data.avatar;
          }
          store.commit("setUserInfo", response.data.data);
          // 准备创建websocket连接
          const wsUrl =
            store.state.wsUrl + "/wss?client_id=" + response.data.data.uuid;
          console.log(wsUrl);
          store.state.socket = new WebSocket(wsUrl);
          store.state.socket.onopen = () => {
            console.log("WebSocket连接已打开");
          };
          store.state.socket.onmessage = (message) => {
            console.log("收到消息：", message.data);
          };
          store.state.socket.onclose = () => {
            console.log("WebSocket连接已关闭");
          };
          store.state.socket.onerror = () => {
            console.log("WebSocket连接发生错误");
          };
          router.push("/chat/sessionlist");
        } else {
          ElMessage.error(response.data.message);
          console.log(response.data.message);
        }
      } catch (error) {
        ElMessage.error(error);
        console.log(error);
      }
    };
    const checkTelephoneValid = () => {
      const regex = /^1[3456789]\d{9}$/;
      return regex.test(data.registerData.telephone);
    };

    const handleLogin = () => {
      router.push("/login");
    };

    const handleSmsLogin = () => {
      router.push("/smsLogin");
    };

    const sendSmsCode = async () => {
      if (
        !data.registerData.telephone ||
        !data.registerData.nickname ||
        !data.registerData.password
      ) {
        ElMessage.error("请填写完整注册信息。");
        return;
      }
      if (!checkTelephoneValid()) {
        ElMessage.error("请输入有效的手机号码。");
        return;
      }
      const req = {
        telephone: data.registerData.telephone,
      };
      const rsp = await axios.post(
        store.state.backendUrl + "/user/sendSmsCode",
        req
      );
      console.log(rsp);
      if (rsp.data.code == 200) {
        ElMessage.success(rsp.data.message);
      } else if (rsp.data.code == 400) {
        ElMessage.warning(rsp.data.message);
      } else {
        ElMessage.error(rsp.data.message);
      }
    };

    return {
      ...toRefs(data),
      router,
      handleRegister,
      handleLogin,
      handleSmsLogin,
      sendSmsCode,
    };
  },
};
</script>
