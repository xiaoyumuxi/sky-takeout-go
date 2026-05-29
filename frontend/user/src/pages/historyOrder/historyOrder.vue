<template>
  <view class="history">
    <view v-if="!userStore.isLogin()" class="need-login">
      <text>登录后查看订单</text>
      <button class="login-btn" @click="goLogin">去登录</button>
    </view>

    <template v-else>
      <view v-if="!orders.length" class="empty">暂无订单</view>
      <view v-for="o in orders" :key="o.id" class="order-card" @click="goDetail(o.id)">
        <view class="oc-head">
          <text class="number">订单号：{{ o.number }}</text>
          <text class="status">{{ statusText(o.status) }}</text>
        </view>
        <view class="oc-goods">
          <text v-for="(d, i) in o.orderDetailList" :key="i" class="g">{{ d.name }}×{{ d.number }}</text>
        </view>
        <view class="oc-foot">
          <text class="time">{{ o.orderTime }}</text>
          <text class="amount">￥{{ o.amount.toFixed(2) }}</text>
        </view>
        <view class="oc-actions" @click.stop>
          <button v-if="o.status === 1" class="act primary" @click="pay(o)">去支付</button>
          <button v-if="o.status === 1" class="act" @click="cancel(o)">取消订单</button>
          <button v-if="[2, 3, 4].includes(o.status)" class="act" @click="remind(o)">催单</button>
          <button v-if="[5, 6].includes(o.status)" class="act primary" @click="again(o)">再来一单</button>
        </view>
      </view>
    </template>
  </view>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { againOrder, cancelOrder, pageOrder, remindOrder, type Order } from '@/api/order'
import { useUserStore } from '@/stores/user'
import { ORDER_STATUS_TEXT } from '@/utils/orderStatus'

const userStore = useUserStore()
const orders = ref<Order[]>([])

function statusText(s: number) {
  return ORDER_STATUS_TEXT[s] || '未知'
}

async function load() {
  if (!userStore.isLogin()) return
  const res = await pageOrder({ page: 1, pageSize: 50 })
  orders.value = res.data.records
}

function goLogin() {
  uni.navigateTo({ url: '/pages/login/login' })
}
function goDetail(id: number) {
  uni.navigateTo({ url: `/pages/details/details?type=order&id=${id}` })
}

function pay(o: Order) {
  uni.navigateTo({ url: `/pages/pay/pay?orderNumber=${o.number}&amount=${o.amount}` })
}

async function cancel(o: Order) {
  const r = await uni.showModal({ title: '提示', content: '确定取消该订单吗？' })
  if (!r.confirm) return
  await cancelOrder(o.id)
  uni.showToast({ title: '已取消', icon: 'none' })
  load()
}

async function remind(o: Order) {
  await remindOrder(o.id)
  uni.showToast({ title: '已催单', icon: 'none' })
}

async function again(o: Order) {
  await againOrder(o.id)
  uni.showToast({ title: '已加入购物车', icon: 'none' })
  uni.switchTab({ url: '/pages/index/index' })
}

onShow(load)
</script>

<style lang="scss" scoped>
.history {
  padding: 20rpx;
}
.need-login {
  text-align: center;
  padding-top: 200rpx;
  color: $text-sub;
  .login-btn {
    margin-top: 40rpx;
    width: 240rpx;
    background: $primary;
    color: $text-main;
    border-radius: 44rpx;
  }
}
.empty {
  text-align: center;
  color: $text-sub;
  padding-top: 160rpx;
}
.order-card {
  background: #fff;
  border-radius: 16rpx;
  padding: 24rpx;
  margin-bottom: 20rpx;
  .oc-head {
    display: flex;
    justify-content: space-between;
    .number {
      font-size: 26rpx;
      color: $text-sub;
    }
    .status {
      color: $primary-dark;
      font-weight: 600;
    }
  }
  .oc-goods {
    margin: 16rpx 0;
    .g {
      display: inline-block;
      margin-right: 16rpx;
      color: $text-main;
      font-size: 26rpx;
    }
  }
  .oc-foot {
    display: flex;
    justify-content: space-between;
    border-top: 1rpx solid $border;
    padding-top: 16rpx;
    .time {
      color: $text-sub;
      font-size: 24rpx;
    }
    .amount {
      color: $red;
      font-weight: 600;
    }
  }
  .oc-actions {
    display: flex;
    justify-content: flex-end;
    margin-top: 16rpx;
    .act {
      margin-left: 16rpx;
      font-size: 24rpx;
      height: 56rpx;
      line-height: 56rpx;
      padding: 0 28rpx;
      border-radius: 28rpx;
      background: #f4f4f4;
      color: $text-main;
      &.primary {
        background: $primary;
      }
    }
  }
}
</style>
