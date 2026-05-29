<template>
  <view class="page">
    <!-- 店铺状态条 -->
    <view class="shop-bar">
      <text class="shop-name">苍穹外卖</text>
      <text class="shop-status" :class="{ closed: shopStatus === 0 }">
        {{ shopStatus === 1 ? '营业中' : '休息中' }}
      </text>
    </view>

    <view class="body">
      <!-- 左侧分类 -->
      <scroll-view scroll-y class="cat-nav">
        <view
          v-for="c in categories"
          :key="c.id"
          class="cat-item"
          :class="{ active: c.id === activeCat }"
          @click="selectCat(c.id)"
        >
          {{ c.name }}
        </view>
      </scroll-view>

      <!-- 右侧商品 -->
      <scroll-view scroll-y class="goods">
        <view v-if="!goods.length" class="empty">该分类暂无商品</view>
        <view v-for="g in goods" :key="g.key" class="goods-item">
          <image class="pic" :src="g.pic || placeholder" mode="aspectFill" />
          <view class="info">
            <text class="name">{{ g.name }}</text>
            <text class="detail">{{ g.detail }}</text>
            <text class="price">￥{{ g.price.toFixed(2) }}</text>
          </view>
          <view class="action">
            <!-- 套餐：查看详情 -->
            <button v-if="g.isSetmeal" class="spec-btn" @click="viewSetmeal(g.id)">查看</button>
            <!-- 有口味的菜品：选规格 -->
            <button v-else-if="g.hasFlavor" class="spec-btn" @click="openFlavor(g)">选规格</button>
            <!-- 普通增减 -->
            <view class="stepper">
              <text v-if="count(g) > 0" class="minus" @click="onSub(g)">−</text>
              <text v-if="count(g) > 0" class="num">{{ count(g) }}</text>
              <text class="plus" @click="onAdd(g)">＋</text>
            </view>
          </view>
        </view>
      </scroll-view>
    </view>

    <!-- 底部购物车栏 -->
    <view class="cart-bar">
      <view class="cart-icon" @click="toggleCart">
        <text class="iconfont">🛒</text>
        <text v-if="cart.totalCount > 0" class="badge">{{ cart.totalCount }}</text>
      </view>
      <view class="cart-info">
        <text class="amount">￥{{ cart.totalAmount.toFixed(2) }}</text>
      </view>
      <button class="checkout" :disabled="cart.totalCount === 0" @click="goCheckout">去结算</button>
    </view>

    <!-- 购物车明细弹层 -->
    <view v-if="cartPopup" class="cart-popup-mask" @click="cartPopup = false">
      <view class="cart-popup" @click.stop>
        <view class="cp-head">
          <text>已选商品</text>
          <text class="clear" @click="onClean">清空</text>
        </view>
        <scroll-view scroll-y class="cp-list">
          <view v-for="it in cart.items" :key="it.id" class="cp-item">
            <text class="cp-name">{{ it.name }}</text>
            <text class="cp-price">￥{{ (it.amount * it.number).toFixed(2) }}</text>
            <view class="stepper">
              <text class="minus" @click="onSubItem(it)">−</text>
              <text class="num">{{ it.number }}</text>
              <text class="plus" @click="onAddItem(it)">＋</text>
            </view>
          </view>
        </scroll-view>
      </view>
    </view>

    <!-- 口味选择弹层 -->
    <FlavorPopup v-model="flavorPopup" :dish="flavorDish" @confirm="onFlavorConfirm" />
  </view>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { listCategory, listDish, listSetmeal, getShopStatus, type Dish } from '@/api/goods'
import { useCartStore } from '@/stores/cart'
import { useUserStore } from '@/stores/user'
import FlavorPopup from './FlavorPopup.vue'

// 统一的商品展示模型（菜品与套餐合并渲染）。
interface Goods {
  key: string
  id: number
  name: string
  detail: string
  price: number
  pic: string
  isSetmeal: boolean
  hasFlavor: boolean
  raw: Dish | null
}

const placeholder = 'https://img.alicdn.com/imgextra/i1/O1CN01D6cR1Q1S5pXY/placeholder.png'
const cart = useCartStore()
const userStore = useUserStore()

const shopStatus = ref(1)
const categories = ref<{ id: number; name: string }[]>([])
const activeCat = ref(0)
const goods = ref<Goods[]>([])

const flavorPopup = ref(false)
const flavorDish = ref<Dish | null>(null)
const cartPopup = ref(false)

function count(g: Goods) {
  return g.isSetmeal ? cart.setmealCount(g.id) : cart.dishCount(g.id)
}

async function loadShop() {
  try {
    const res = await getShopStatus()
    shopStatus.value = res.data
  } catch {
    // 忽略
  }
}

async function loadCategories() {
  const res = await listCategory()
  categories.value = res.data
  if (res.data.length) {
    selectCat(res.data[0].id, res.data[0].type)
  }
}

async function selectCat(id: number, type?: number) {
  activeCat.value = id
  const t = type ?? categories.value.find((c) => c.id === id)?.['type' as never]
  // type=2 为套餐分类，其余按菜品分类处理。
  if (Number(t) === 2) {
    const res = await listSetmeal(id)
    goods.value = res.data.map((s) => ({
      key: 's' + s.id,
      id: s.id,
      name: s.name,
      detail: s.detail,
      price: s.price,
      pic: s.pic,
      isSetmeal: true,
      hasFlavor: false,
      raw: null,
    }))
  } else {
    const res = await listDish(id)
    goods.value = res.data.map((d) => ({
      key: 'd' + d.id,
      id: d.id,
      name: d.name,
      detail: d.detail,
      price: d.price,
      pic: d.pic,
      isSetmeal: false,
      hasFlavor: !!(d.flavors && d.flavors.length),
      raw: d,
    }))
  }
}

function requireLogin(): boolean {
  if (!userStore.isLogin()) {
    uni.navigateTo({ url: '/pages/login/login' })
    return false
  }
  return true
}

async function onAdd(g: Goods) {
  if (!requireLogin()) return
  if (g.isSetmeal) {
    await cart.add({ setmealId: g.id })
  } else if (g.hasFlavor) {
    openFlavor(g)
  } else {
    await cart.add({ dishId: g.id })
  }
}

async function onSub(g: Goods) {
  if (!requireLogin()) return
  if (g.isSetmeal) await cart.sub({ setmealId: g.id })
  else await cart.sub({ dishId: g.id })
}

function openFlavor(g: Goods) {
  if (!requireLogin()) return
  flavorDish.value = g.raw
  flavorPopup.value = true
}

async function onFlavorConfirm(flavor: string) {
  if (flavorDish.value) {
    await cart.add({ dishId: flavorDish.value.id, dishFlavor: flavor })
  }
}

function viewSetmeal(id: number) {
  uni.navigateTo({ url: `/pages/details/details?type=setmeal&id=${id}` })
}

function toggleCart() {
  if (cart.totalCount === 0) return
  cartPopup.value = !cartPopup.value
}

async function onClean() {
  await cart.clean()
  cartPopup.value = false
}

async function onAddItem(it: { dishId: number; setmealId: number; dishFlavor: string }) {
  if (it.dishId) await cart.add({ dishId: it.dishId, dishFlavor: it.dishFlavor })
  else await cart.add({ setmealId: it.setmealId })
}

async function onSubItem(it: { dishId: number; setmealId: number; dishFlavor: string }) {
  if (it.dishId) await cart.sub({ dishId: it.dishId, dishFlavor: it.dishFlavor })
  else await cart.sub({ setmealId: it.setmealId })
  if (cart.items.length === 0) cartPopup.value = false
}

function goCheckout() {
  if (!requireLogin()) return
  uni.navigateTo({ url: '/pages/order/order' })
}

onShow(() => {
  loadShop()
  if (!categories.value.length) loadCategories()
  if (userStore.isLogin()) cart.load()
})
</script>
<!-- STYLE_PLACEHOLDER -->

<style lang="scss" scoped>
.page {
  display: flex;
  flex-direction: column;
  height: 100vh;
}
.shop-bar {
  height: 80rpx;
  background: $primary;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 24rpx;
  .shop-name {
    font-weight: 700;
    color: $text-main;
  }
  .shop-status {
    font-size: 24rpx;
    background: #fff;
    color: #1dc779;
    padding: 4rpx 16rpx;
    border-radius: 20rpx;
    &.closed {
      color: #999;
    }
  }
}
.body {
  flex: 1;
  display: flex;
  overflow: hidden;
}
.cat-nav {
  width: 180rpx;
  background: #f4f4f4;
  height: 100%;
  .cat-item {
    padding: 32rpx 16rpx;
    font-size: 26rpx;
    text-align: center;
    color: $text-main;
    &.active {
      background: #fff;
      color: $primary-dark;
      font-weight: 600;
    }
  }
}
.goods {
  flex: 1;
  height: 100%;
  background: #fff;
  padding: 0 20rpx;
}
.empty {
  text-align: center;
  color: $text-sub;
  padding: 80rpx 0;
}
.goods-item {
  display: flex;
  padding: 24rpx 0;
  border-bottom: 1rpx solid $border;
  .pic {
    width: 140rpx;
    height: 140rpx;
    border-radius: 12rpx;
    background: #f4f4f4;
    flex-shrink: 0;
  }
  .info {
    flex: 1;
    padding: 0 16rpx;
    display: flex;
    flex-direction: column;
    .name {
      font-size: 28rpx;
      font-weight: 600;
    }
    .detail {
      font-size: 22rpx;
      color: $text-sub;
      margin: 8rpx 0;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .price {
      color: $red;
      font-weight: 600;
      margin-top: auto;
    }
  }
  .action {
    display: flex;
    flex-direction: column;
    justify-content: flex-end;
    align-items: flex-end;
  }
}
.spec-btn {
  font-size: 22rpx;
  background: $primary;
  color: $text-main;
  border-radius: 24rpx;
  padding: 0 20rpx;
  height: 48rpx;
  line-height: 48rpx;
  margin-bottom: 10rpx;
}
.stepper {
  display: flex;
  align-items: center;
  .minus,
  .plus {
    width: 48rpx;
    height: 48rpx;
    line-height: 44rpx;
    text-align: center;
    border-radius: 50%;
    font-size: 36rpx;
  }
  .plus {
    background: $primary;
    color: $text-main;
  }
  .minus {
    border: 1rpx solid $primary;
    color: $primary-dark;
  }
  .num {
    min-width: 48rpx;
    text-align: center;
  }
}
.cart-bar {
  height: 100rpx;
  background: #2c2c2c;
  display: flex;
  align-items: center;
  padding: 0 24rpx;
  .cart-icon {
    position: relative;
    width: 96rpx;
    height: 96rpx;
    background: $primary;
    border-radius: 50%;
    margin-top: -30rpx;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 44rpx;
    .badge {
      position: absolute;
      top: -6rpx;
      right: -6rpx;
      background: $red;
      color: #fff;
      font-size: 20rpx;
      border-radius: 20rpx;
      padding: 0 10rpx;
      line-height: 32rpx;
    }
  }
  .cart-info {
    flex: 1;
    padding-left: 24rpx;
    .amount {
      color: #fff;
      font-size: 36rpx;
      font-weight: 700;
    }
  }
  .checkout {
    width: 200rpx;
    height: 100rpx;
    line-height: 100rpx;
    background: $primary;
    color: $text-main;
    border-radius: 0;
    font-size: 30rpx;
    &[disabled] {
      background: #555;
      color: #999;
    }
  }
}
.cart-popup-mask {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.5);
  z-index: 10;
  display: flex;
  align-items: flex-end;
}
.cart-popup {
  width: 100%;
  background: #fff;
  border-radius: 24rpx 24rpx 0 0;
  padding-bottom: 120rpx;
  max-height: 60vh;
  .cp-head {
    display: flex;
    justify-content: space-between;
    padding: 24rpx;
    border-bottom: 1rpx solid $border;
    .clear {
      color: $text-sub;
      font-size: 26rpx;
    }
  }
  .cp-list {
    max-height: 40vh;
  }
  .cp-item {
    display: flex;
    align-items: center;
    padding: 20rpx 24rpx;
    .cp-name {
      flex: 1;
    }
    .cp-price {
      color: $red;
      margin-right: 20rpx;
    }
  }
}
</style>
