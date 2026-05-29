<template>
  <view class="details">
    <!-- 订单详情 -->
    <template v-if="type === 'order' && order">
      <view class="card">
        <view class="row"><text class="label">订单号</text><text>{{ order.number }}</text></view>
        <view class="row"><text class="label">状态</text><text class="status">{{ statusText(order.status) }}</text></view>
        <view class="row"><text class="label">收货人</text><text>{{ order.consignee }}</text></view>
        <view class="row"><text class="label">手机号</text><text>{{ order.phone }}</text></view>
        <view class="row"><text class="label">地址</text><text class="addr">{{ order.address }}</text></view>
        <view class="row"><text class="label">下单时间</text><text>{{ order.orderTime }}</text></view>
        <view class="row" v-if="order.remark"><text class="label">备注</text><text>{{ order.remark }}</text></view>
      </view>
      <view class="card">
        <view class="title">菜品明细</view>
        <view v-for="d in order.orderDetailList" :key="d.id" class="goods-row">
          <text>{{ d.name }} ×{{ d.number }}</text>
          <text class="price">￥{{ (d.amount * d.number).toFixed(2) }}</text>
        </view>
        <view class="goods-row total">
          <text>实付</text>
          <text class="price">￥{{ order.amount.toFixed(2) }}</text>
        </view>
      </view>
    </template>

    <!-- 套餐详情 -->
    <template v-if="type === 'setmeal' && setmeal">
      <image class="setmeal-pic" :src="setmeal.pic" mode="aspectFill" />
      <view class="card">
        <text class="setmeal-name">{{ setmeal.name }}</text>
        <text class="setmeal-price">￥{{ setmeal.price.toFixed(2) }}</text>
        <text class="setmeal-detail">{{ setmeal.detail }}</text>
      </view>
      <view class="card">
        <view class="title">套餐内菜品</view>
        <view v-for="d in setmeal.setmealDishes" :key="d.dishId" class="goods-row">
          <text>{{ d.name }} ×{{ d.copies }}</text>
        </view>
      </view>
    </template>
  </view>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import { getOrderDetail, type Order } from '@/api/order'
import { getSetmealDishes, type Setmeal } from '@/api/goods'
import { ORDER_STATUS_TEXT } from '@/utils/orderStatus'

const type = ref<'order' | 'setmeal'>('order')
const order = ref<Order | null>(null)
const setmeal = ref<Setmeal | null>(null)

function statusText(s: number) {
  return ORDER_STATUS_TEXT[s] || '未知'
}

onLoad(async (options) => {
  type.value = (options?.type as 'order' | 'setmeal') || 'order'
  const id = Number(options?.id || 0)
  if (!id) return
  if (type.value === 'order') {
    uni.setNavigationBarTitle({ title: '订单详情' })
    const res = await getOrderDetail(id)
    order.value = res.data
  } else {
    uni.setNavigationBarTitle({ title: '套餐详情' })
    const res = await getSetmealDishes(id)
    setmeal.value = res.data
  }
})
</script>

<style lang="scss" scoped>
.details {
  padding: 20rpx;
}
.card {
  background: #fff;
  border-radius: 16rpx;
  padding: 24rpx;
  margin-bottom: 20rpx;
}
.row {
  display: flex;
  padding: 12rpx 0;
  font-size: 28rpx;
  .label {
    width: 160rpx;
    color: $text-sub;
  }
  .addr {
    flex: 1;
  }
  .status {
    color: $primary-dark;
    font-weight: 600;
  }
}
.title {
  font-weight: 600;
  margin-bottom: 16rpx;
}
.goods-row {
  display: flex;
  justify-content: space-between;
  padding: 12rpx 0;
  font-size: 28rpx;
  .price {
    color: $red;
  }
  &.total {
    border-top: 1rpx solid $border;
    margin-top: 12rpx;
    padding-top: 16rpx;
    font-weight: 600;
  }
}
.setmeal-pic {
  width: 100%;
  height: 360rpx;
  border-radius: 16rpx;
}
.setmeal-name {
  display: block;
  font-size: 36rpx;
  font-weight: 700;
}
.setmeal-price {
  display: block;
  color: $red;
  font-size: 32rpx;
  margin: 12rpx 0;
}
.setmeal-detail {
  display: block;
  color: $text-sub;
  font-size: 26rpx;
}
</style>
