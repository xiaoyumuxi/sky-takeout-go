<template>
  <view class="success">
    <text class="icon">✓</text>
    <text class="title">下单成功</text>
    <text class="tip">商家已收到您的订单，请耐心等待</text>
    <view class="btns">
      <button class="btn primary" @click="toOrders">查看订单</button>
      <button class="btn" @click="toHome">返回首页</button>
    </view>
  </view>
</template>

<script setup lang="ts">
function toOrders() {
  uni.switchTab({ url: '/pages/historyOrder/historyOrder' })
}
function toHome() {
  uni.switchTab({ url: '/pages/index/index' })
}
</script>

<style lang="scss" scoped>
.success {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding-top: 160rpx;
  .icon {
    width: 140rpx;
    height: 140rpx;
    line-height: 140rpx;
    text-align: center;
    border-radius: 50%;
    background: #1dc779;
    color: #fff;
    font-size: 80rpx;
  }
  .title {
    margin-top: 40rpx;
    font-size: 40rpx;
    font-weight: 700;
  }
  .tip {
    margin-top: 20rpx;
    color: $text-sub;
    font-size: 26rpx;
  }
  .btns {
    margin-top: 80rpx;
    width: 80%;
    .btn {
      margin-bottom: 24rpx;
      border-radius: 44rpx;
      height: 84rpx;
      line-height: 84rpx;
      &.primary {
        background: $primary;
        color: $text-main;
      }
    }
  }
}
</style>
