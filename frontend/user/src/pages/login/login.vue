<template>
  <view class="login">
    <view class="logo">
      <text class="title">苍穹外卖</text>
      <text class="slogan">美味，触手可及</text>
    </view>

    <view class="form">
      <input v-model="phone" class="input" type="number" placeholder="请输入手机号" maxlength="11" />
      <button class="btn" :loading="loading" @click="doLogin">登录 / 注册</button>
      <button class="btn quick" @click="quickLogin">一键体验登录</button>
      <text class="tip">未注册的手机号将自动创建账号</text>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { login } from '@/api/user'
import { useUserStore } from '@/stores/user'

const userStore = useUserStore()
const phone = ref('')
const loading = ref(false)

async function loginWith(data: { phone?: string; code?: string }) {
  loading.value = true
  try {
    const res = await login(data)
    userStore.setLogin(res.data)
    uni.showToast({ title: '登录成功', icon: 'success' })
    setTimeout(() => uni.switchTab({ url: '/pages/index/index' }), 600)
  } finally {
    loading.value = false
  }
}

function doLogin() {
  if (!/^1[3-9]\d{9}$/.test(phone.value)) {
    uni.showToast({ title: '请输入正确的手机号', icon: 'none' })
    return
  }
  loginWith({ phone: phone.value })
}

// 一键体验：用固定 code 走 mock 登录。
function quickLogin() {
  loginWith({ code: 'demo-user' })
}
</script>

<style lang="scss" scoped>
.login {
  min-height: 100vh;
  background: linear-gradient(180deg, $primary 0%, #fff 60%);
  padding-top: 160rpx;
}
.logo {
  text-align: center;
  margin-bottom: 100rpx;
  .title {
    display: block;
    font-size: 64rpx;
    font-weight: 700;
    color: $text-main;
    letter-spacing: 8rpx;
  }
  .slogan {
    display: block;
    margin-top: 20rpx;
    color: #7a5c00;
    font-size: 28rpx;
  }
}
.form {
  padding: 0 60rpx;
  .input {
    height: 88rpx;
    background: #fff;
    border-radius: 44rpx;
    padding: 0 40rpx;
    margin-bottom: 30rpx;
    box-shadow: 0 4rpx 16rpx rgba(0, 0, 0, 0.05);
  }
  .btn {
    height: 88rpx;
    line-height: 88rpx;
    border-radius: 44rpx;
    background: $primary;
    color: $text-main;
    font-size: 32rpx;
    margin-bottom: 24rpx;
    &.quick {
      background: #fff;
      color: $primary-dark;
      border: 1rpx solid $primary;
    }
  }
  .tip {
    display: block;
    text-align: center;
    color: $text-sub;
    font-size: 24rpx;
  }
}
</style>
