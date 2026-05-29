<template>
  <div class="login-wrapper">
    <div class="login-box">
      <div class="login-left">
        <div class="brand">
          <h1>苍穹外卖</h1>
          <p>美味，触手可及</p>
        </div>
      </div>
      <div class="login-right">
        <h2 class="title">登录</h2>
        <el-form ref="formRef" :model="form" :rules="rules" @keyup.enter="submit">
          <el-form-item prop="username">
            <el-input v-model="form.username" placeholder="账号" :prefix-icon="User" size="large" />
          </el-form-item>
          <el-form-item prop="password">
            <el-input
              v-model="form.password"
              type="password"
              placeholder="密码"
              :prefix-icon="Lock"
              size="large"
              show-password
            />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" class="login-btn" size="large" :loading="loading" @click="submit">
              {{ loading ? '登录中...' : '登录' }}
            </el-button>
          </el-form-item>
        </el-form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { Lock, User } from '@element-plus/icons-vue'
import { login } from '@/api/employee'
import { useUserStore } from '@/stores/user'

const router = useRouter()
const userStore = useUserStore()
const formRef = ref<FormInstance>()
const loading = ref(false)

const form = reactive({ username: 'admin', password: '123456' })

const rules: FormRules = {
  username: [{ required: true, message: '请输入账号', trigger: 'blur' }],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
    { min: 6, message: '密码至少6位', trigger: 'blur' },
  ],
}

async function submit() {
  await formRef.value?.validate()
  loading.value = true
  try {
    const res = await login({ username: form.username.trim(), password: form.password })
    userStore.setLogin(res.data)
    ElMessage.success('登录成功')
    router.push('/dashboard')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped lang="scss">
@use '@/styles/variables' as *;

.login-wrapper {
  height: 100%;
  display: flex;
  justify-content: center;
  align-items: center;
  background: #333;
}

.login-box {
  width: 1000px;
  height: 474px;
  display: flex;
  border-radius: 8px;
  overflow: hidden;
  box-shadow: 0 10px 40px rgba(0, 0, 0, 0.3);
}

.login-left {
  width: 60%;
  background: linear-gradient(135deg, #ffd16b 0%, #ffc200 100%);
  display: flex;
  align-items: center;
  justify-content: center;

  .brand {
    text-align: center;
    color: $text-main;
    h1 {
      font-size: 48px;
      letter-spacing: 6px;
    }
    p {
      margin-top: 16px;
      font-size: 16px;
      opacity: 0.7;
    }
  }
}

.login-right {
  width: 40%;
  background: #fff;
  padding: 60px 50px;
  display: flex;
  flex-direction: column;
  justify-content: center;

  .title {
    text-align: center;
    margin-bottom: 30px;
    color: $text-main;
  }

  .login-btn {
    width: 100%;
    border-radius: 17px;
  }
}
</style>
