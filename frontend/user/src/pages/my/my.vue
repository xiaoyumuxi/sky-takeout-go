<template>
  <view class="my">
    <view class="header">
      <view class="avatar">{{ avatarText }}</view>
      <view class="user-info">
        <template v-if="userStore.isLogin()">
          <text class="nick">用户 {{ userStore.userId }}</text>
          <text class="openid">{{ userStore.openid }}</text>
        </template>
        <text v-else class="login-link" @click="goLogin">点击登录 ›</text>
      </view>
    </view>

    <view class="menu">
      <view class="menu-item" @click="goOrders">
        <text class="m-icon">📋</text>
        <text class="m-text">我的订单</text>
        <text class="m-arrow">›</text>
      </view>
      <view class="menu-item" @click="goAddress">
        <text class="m-icon">📍</text>
        <text class="m-text">收货地址</text>
        <text class="m-arrow">›</text>
      </view>
    </view>

    <button v-if="userStore.isLogin()" class="logout" @click="logout">退出登录</button>
  </view>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useUserStore } from '@/stores/user'

const userStore = useUserStore()

const avatarText = computed(() => (userStore.isLogin() ? '我' : '?'))

function goLogin() {
  uni.navigateTo({ url: '/pages/login/login' })
}
function requireLogin(): boolean {
  if (!userStore.isLogin()) {
    goLogin()
    return false
  }
  return true
}
function goOrders() {
  uni.switchTab({ url: '/pages/historyOrder/historyOrder' })
}
function goAddress() {
  if (!requireLogin()) return
  uni.navigateTo({ url: '/pages/address/address' })
}

async function logout() {
  const r = await uni.showModal({ title: '提示', content: '确定退出登录吗？' })
  if (!r.confirm) return
  userStore.logout()
  uni.showToast({ title: '已退出', icon: 'none' })
}
</script>

<style lang="scss" scoped>
.my {
  min-height: 100vh;
}
.header {
  background: $primary;
  padding: 60rpx 40rpx;
  display: flex;
  align-items: center;
  .avatar {
    width: 120rpx;
    height: 120rpx;
    border-radius: 50%;
    background: #fff;
    color: $primary-dark;
    font-size: 48rpx;
    display: flex;
    align-items: center;
    justify-content: center;
  }
  .user-info {
    margin-left: 24rpx;
    display: flex;
    flex-direction: column;
    .nick {
      font-size: 36rpx;
      font-weight: 700;
      color: $text-main;
    }
    .openid {
      font-size: 22rpx;
      color: #7a5c00;
      margin-top: 8rpx;
    }
    .login-link {
      font-size: 34rpx;
      font-weight: 600;
      color: $text-main;
    }
  }
}
.menu {
  background: #fff;
  margin: 20rpx;
  border-radius: 16rpx;
  .menu-item {
    display: flex;
    align-items: center;
    padding: 32rpx 24rpx;
    border-bottom: 1rpx solid $border;
    &:last-child {
      border-bottom: none;
    }
    .m-icon {
      font-size: 36rpx;
      margin-right: 20rpx;
    }
    .m-text {
      flex: 1;
    }
    .m-arrow {
      color: $text-sub;
      font-size: 36rpx;
    }
  }
}
.logout {
  margin: 40rpx 20rpx;
  background: #fff;
  color: $red;
  border-radius: 44rpx;
  height: 88rpx;
  line-height: 88rpx;
}
</style>
