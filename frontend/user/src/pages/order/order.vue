<template>
  <view class="order">
    <!-- 收货地址 -->
    <view class="card address" @click="chooseAddress">
      <template v-if="address">
        <view class="addr-main">
          <text class="consignee">{{ address.consignee }} {{ address.sex === '1' ? '女士' : '先生' }}</text>
          <text class="phone">{{ address.phone }}</text>
        </view>
        <text class="addr-detail">{{ fullAddress(address) }}</text>
      </template>
      <text v-else class="addr-empty">请选择收货地址 ›</text>
    </view>

    <!-- 商品清单 -->
    <view class="card goods">
      <view class="title">订单明细</view>
      <view v-for="it in cart.items" :key="it.id" class="goods-row">
        <text class="g-name">{{ it.name }} ×{{ it.number }}</text>
        <text class="g-price">￥{{ (it.amount * it.number).toFixed(2) }}</text>
      </view>
      <view class="goods-row total">
        <text>合计</text>
        <text class="g-price">￥{{ cart.totalAmount.toFixed(2) }}</text>
      </view>
    </view>

    <!-- 备注与餐具 -->
    <view class="card">
      <view class="form-row">
        <text class="label">备注</text>
        <input v-model="remark" class="input" placeholder="请输入备注信息" />
      </view>
      <view class="form-row">
        <text class="label">餐具数量</text>
        <input v-model.number="tableware" class="input" type="number" placeholder="按需" />
      </view>
      <view class="form-row">
        <text class="label">支付方式</text>
        <text class="value">微信支付</text>
      </view>
    </view>

    <!-- 底部提交 -->
    <view class="submit-bar">
      <text class="amount">￥{{ cart.totalAmount.toFixed(2) }}</text>
      <button class="submit" :loading="submitting" @click="submit">去支付</button>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { getDefaultAddress, type Address } from '@/api/user'
import { submitOrder } from '@/api/order'
import { useCartStore } from '@/stores/cart'

const cart = useCartStore()
const address = ref<Address | null>(null)
const remark = ref('')
const tableware = ref<number>(1)
const submitting = ref(false)

function fullAddress(a: Address) {
  return `${a.provinceName || ''}${a.cityName || ''}${a.districtName || ''}${a.detail}`
}

async function loadAddress() {
  // 优先用选择页回传的地址；否则取默认地址。
  const picked = uni.getStorageSync('selected_address')
  if (picked) {
    address.value = picked
    uni.removeStorageSync('selected_address')
    return
  }
  try {
    const res = await getDefaultAddress()
    address.value = res.data
  } catch {
    address.value = null
  }
}

function chooseAddress() {
  uni.navigateTo({ url: '/pages/address/address?from=order' })
}

async function submit() {
  if (!address.value) {
    uni.showToast({ title: '请选择收货地址', icon: 'none' })
    return
  }
  if (cart.totalCount === 0) {
    uni.showToast({ title: '购物车为空', icon: 'none' })
    return
  }
  submitting.value = true
  try {
    const res = await submitOrder({
      addressBookId: address.value.id,
      payMethod: 1,
      remark: remark.value,
      tablewareNumber: tableware.value || 1,
      tablewareStatus: 1,
    })
    // 跳支付页，带订单号与金额。
    uni.redirectTo({
      url: `/pages/pay/pay?orderNumber=${res.data.orderNumber}&amount=${res.data.orderAmount}`,
    })
  } finally {
    submitting.value = false
  }
}

onShow(() => {
  cart.load()
  loadAddress()
})
</script>

<style lang="scss" scoped>
.order {
  padding: 20rpx;
  padding-bottom: 140rpx;
}
.card {
  background: #fff;
  border-radius: 16rpx;
  padding: 24rpx;
  margin-bottom: 20rpx;
}
.address {
  .addr-main {
    display: flex;
    align-items: baseline;
    .consignee {
      font-size: 32rpx;
      font-weight: 600;
      margin-right: 20rpx;
    }
    .phone {
      color: $text-sub;
    }
  }
  .addr-detail {
    display: block;
    margin-top: 12rpx;
    color: $text-main;
    font-size: 26rpx;
  }
  .addr-empty {
    color: $text-sub;
  }
}
.goods {
  .title {
    font-weight: 600;
    margin-bottom: 16rpx;
  }
  .goods-row {
    display: flex;
    justify-content: space-between;
    padding: 12rpx 0;
    font-size: 28rpx;
    .g-name {
      color: $text-main;
    }
    .g-price {
      color: $red;
    }
    &.total {
      border-top: 1rpx solid $border;
      margin-top: 12rpx;
      padding-top: 16rpx;
      font-weight: 600;
    }
  }
}
.form-row {
  display: flex;
  align-items: center;
  padding: 20rpx 0;
  border-bottom: 1rpx solid $border;
  &:last-child {
    border-bottom: none;
  }
  .label {
    width: 160rpx;
    color: $text-main;
  }
  .input {
    flex: 1;
  }
  .value {
    color: $text-sub;
  }
}
.submit-bar {
  position: fixed;
  left: 0;
  right: 0;
  bottom: 0;
  height: 100rpx;
  background: #2c2c2c;
  display: flex;
  align-items: center;
  padding: 0 24rpx;
  .amount {
    flex: 1;
    color: #fff;
    font-size: 36rpx;
    font-weight: 700;
  }
  .submit {
    width: 220rpx;
    height: 100rpx;
    line-height: 100rpx;
    background: $primary;
    color: $text-main;
    border-radius: 0;
  }
}
</style>
