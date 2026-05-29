<template>
  <view class="address">
    <view v-if="!list.length" class="empty">暂无收货地址</view>
    <view
      v-for="a in list"
      :key="a.id"
      class="addr-card"
      @click="onPick(a)"
    >
      <view class="ac-main">
        <text class="consignee">{{ a.consignee }}</text>
        <text class="sex">{{ a.sex === '1' ? '女士' : '先生' }}</text>
        <text class="phone">{{ a.phone }}</text>
        <text v-if="a.isDefault === 1" class="default-tag">默认</text>
      </view>
      <text class="detail">{{ fullAddress(a) }}</text>
      <view class="ac-ops" @click.stop>
        <text class="op" @click="setDefault(a)">{{ a.isDefault === 1 ? '已默认' : '设为默认' }}</text>
        <text class="op" @click="edit(a)">编辑</text>
        <text class="op del" @click="remove(a)">删除</text>
      </view>
    </view>

    <button class="add-btn" @click="add">+ 新增收货地址</button>
  </view>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { onLoad, onShow } from '@dcloudio/uni-app'
import {
  deleteAddress,
  listAddress,
  setDefaultAddress,
  type Address,
} from '@/api/user'

const list = ref<Address[]>([])
const fromOrder = ref(false)

function fullAddress(a: Address) {
  return `${a.provinceName || ''}${a.cityName || ''}${a.districtName || ''}${a.detail}`
}

async function load() {
  const res = await listAddress()
  list.value = res.data
}

// 从下单页进入时，点击地址即回传选择。
function onPick(a: Address) {
  if (fromOrder.value) {
    uni.setStorageSync('selected_address', a)
    uni.navigateBack()
  }
}

function add() {
  uni.navigateTo({ url: '/pages/addOrEditAddress/addOrEditAddress' })
}
function edit(a: Address) {
  uni.navigateTo({ url: `/pages/addOrEditAddress/addOrEditAddress?id=${a.id}` })
}

async function setDefault(a: Address) {
  if (a.isDefault === 1) return
  await setDefaultAddress(a.id)
  load()
}

async function remove(a: Address) {
  const r = await uni.showModal({ title: '提示', content: '确定删除该地址吗？' })
  if (!r.confirm) return
  await deleteAddress(a.id)
  load()
}

onLoad((options) => {
  fromOrder.value = options?.from === 'order'
})
onShow(load)
</script>

<style lang="scss" scoped>
.address {
  padding: 20rpx;
  padding-bottom: 140rpx;
}
.empty {
  text-align: center;
  color: $text-sub;
  padding-top: 120rpx;
}
.addr-card {
  background: #fff;
  border-radius: 16rpx;
  padding: 24rpx;
  margin-bottom: 20rpx;
  .ac-main {
    display: flex;
    align-items: center;
    .consignee {
      font-size: 32rpx;
      font-weight: 600;
      margin-right: 16rpx;
    }
    .sex {
      color: $text-sub;
      margin-right: 16rpx;
    }
    .phone {
      color: $text-sub;
    }
    .default-tag {
      margin-left: auto;
      background: $primary;
      color: $text-main;
      font-size: 20rpx;
      padding: 2rpx 12rpx;
      border-radius: 16rpx;
    }
  }
  .detail {
    display: block;
    margin: 12rpx 0;
    color: $text-main;
    font-size: 26rpx;
  }
  .ac-ops {
    display: flex;
    border-top: 1rpx solid $border;
    padding-top: 16rpx;
    .op {
      margin-right: 32rpx;
      font-size: 26rpx;
      color: $text-sub;
      &.del {
        color: $red;
      }
    }
  }
}
.add-btn {
  position: fixed;
  left: 20rpx;
  right: 20rpx;
  bottom: 20rpx;
  background: $primary;
  color: $text-main;
  border-radius: 44rpx;
  height: 88rpx;
  line-height: 88rpx;
}
</style>
