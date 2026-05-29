<template>
  <view class="pay">
    <view class="amount-box">
      <text class="label">支付金额</text>
      <text class="amount">￥{{ amount }}</text>
    </view>

    <view class="methods">
      <view class="method active">
        <text class="icon">💚</text>
        <text class="m-name">微信支付</text>
        <text class="check">●</text>
      </view>
    </view>

    <button class="pay-btn" :loading="paying" @click="doPay">确认支付</button>
  </view>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import { payOrder } from '@/api/order'

const orderNumber = ref('')
const amount = ref('0.00')
const paying = ref(false)

onLoad((options) => {
  orderNumber.value = options?.orderNumber || ''
  amount.value = Number(options?.amount || 0).toFixed(2)
})

async function doPay() {
  paying.value = true
  try {
    await payOrder({ orderNumber: orderNumber.value, payMethod: 1 })
    uni.redirectTo({ url: '/pages/success/success' })
  } finally {
    paying.value = false
  }
}
</script>

<style lang="scss" scoped>
.pay {
  padding: 40rpx;
}
.amount-box {
  text-align: center;
  padding: 80rpx 0;
  .label {
    display: block;
    color: $text-sub;
    margin-bottom: 20rpx;
  }
  .amount {
    font-size: 72rpx;
    font-weight: 700;
    color: $text-main;
  }
}
.methods {
  background: #fff;
  border-radius: 16rpx;
  .method {
    display: flex;
    align-items: center;
    padding: 32rpx 24rpx;
    .icon {
      font-size: 40rpx;
      margin-right: 20rpx;
    }
    .m-name {
      flex: 1;
    }
    .check {
      color: $primary;
    }
  }
}
.pay-btn {
  margin-top: 80rpx;
  background: $primary;
  color: $text-main;
  border-radius: 44rpx;
  height: 88rpx;
  line-height: 88rpx;
}
</style>
