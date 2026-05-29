<template>
  <div class="app-container dashboard">
    <!-- 今日数据 -->
    <el-card shadow="never" class="block">
      <template #header>
        <div class="block-head">
          <span>今日数据</span>
          <router-link to="/statistics" class="more">详细数据 ›</router-link>
        </div>
      </template>
      <div class="metrics">
        <div class="metric"><div class="num">{{ fmtMoney(business.turnover) }}</div><div class="label">营业额</div></div>
        <div class="metric"><div class="num">{{ business.validOrderCount }}</div><div class="label">有效订单</div></div>
        <div class="metric"><div class="num">{{ (business.orderCompletionRate * 100).toFixed(1) }}%</div><div class="label">订单完成率</div></div>
        <div class="metric"><div class="num">{{ fmtMoney(business.unitPrice) }}</div><div class="label">平均客单价</div></div>
        <div class="metric"><div class="num">{{ business.newUsers }}</div><div class="label">新增用户</div></div>
      </div>
    </el-card>

    <!-- 订单管理 -->
    <el-card shadow="never" class="block">
      <template #header>
        <div class="block-head">
          <span>订单管理</span>
          <router-link to="/order" class="more">订单明细 ›</router-link>
        </div>
      </template>
      <div class="metrics">
        <div class="metric clickable" @click="goOrder(2)"><div class="num">{{ orderOv.waitingOrders }}</div><div class="label">待接单</div></div>
        <div class="metric clickable" @click="goOrder(3)"><div class="num">{{ orderOv.deliveredOrders }}</div><div class="label">待派送</div></div>
        <div class="metric clickable" @click="goOrder(5)"><div class="num">{{ orderOv.completedOrders }}</div><div class="label">已完成</div></div>
        <div class="metric clickable" @click="goOrder(6)"><div class="num">{{ orderOv.cancelledOrders }}</div><div class="label">已取消</div></div>
        <div class="metric clickable" @click="goOrder(0)"><div class="num">{{ orderOv.allOrders }}</div><div class="label">全部订单</div></div>
      </div>
    </el-card>

    <div class="row">
      <!-- 菜品总览 -->
      <el-card shadow="never" class="block half">
        <template #header>
          <div class="block-head"><span>菜品总览</span><router-link to="/dish" class="more">菜品管理 ›</router-link></div>
        </template>
        <div class="metrics">
          <div class="metric"><div class="num enabled">{{ dishOv.sold }}</div><div class="label">已启售</div></div>
          <div class="metric"><div class="num disabled">{{ dishOv.discontinued }}</div><div class="label">已停售</div></div>
        </div>
      </el-card>

      <!-- 套餐总览 -->
      <el-card shadow="never" class="block half">
        <template #header>
          <div class="block-head"><span>套餐总览</span><router-link to="/setmeal" class="more">套餐管理 ›</router-link></div>
        </template>
        <div class="metrics">
          <div class="metric"><div class="num enabled">{{ setmealOv.sold }}</div><div class="label">已启售</div></div>
          <div class="metric"><div class="num disabled">{{ setmealOv.discontinued }}</div><div class="label">已停售</div></div>
        </div>
      </el-card>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive } from 'vue'
import { useRouter } from 'vue-router'
import {
  getBusinessData,
  getDishOverview,
  getOrderOverview,
  getSetmealOverview,
} from '@/api/report'
import { fmtMoney } from '@/utils/format'
import { useOrderSocket } from '@/composables/useOrderSocket'

const router = useRouter()
const business = reactive({ turnover: 0, validOrderCount: 0, orderCompletionRate: 0, unitPrice: 0, newUsers: 0 })
const orderOv = reactive({ waitingOrders: 0, deliveredOrders: 0, completedOrders: 0, cancelledOrders: 0, allOrders: 0 })
const dishOv = reactive({ sold: 0, discontinued: 0 })
const setmealOv = reactive({ sold: 0, discontinued: 0 })

async function loadAll() {
  const [b, o, d, s] = await Promise.all([
    getBusinessData(),
    getOrderOverview(),
    getDishOverview(),
    getSetmealOverview(),
  ])
  Object.assign(business, b.data)
  Object.assign(orderOv, o.data)
  Object.assign(dishOv, d.data)
  Object.assign(setmealOv, s.data)
}

function goOrder(status: number) {
  router.push({ path: '/order', query: { status } })
}

// 收到来单提醒后刷新订单概览。
useOrderSocket(() => getOrderOverview().then((r) => Object.assign(orderOv, r.data)))

loadAll()
</script>

<style scoped lang="scss">
.dashboard {
  display: flex;
  flex-direction: column;
  gap: 20px;
}
.block-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-weight: 600;
  .more {
    font-size: 13px;
    font-weight: 400;
    color: #909399;
  }
}
.metrics {
  display: flex;
  gap: 20px;
}
.metric {
  flex: 1;
  text-align: center;
  padding: 10px 0;
  &.clickable {
    cursor: pointer;
    border-radius: 6px;
    &:hover {
      background: #fdf6ec;
    }
  }
  .num {
    font-size: 26px;
    font-weight: 700;
    color: #333;
    &.enabled {
      color: #1dc779;
    }
    &.disabled {
      color: #fd3333;
    }
  }
  .label {
    margin-top: 6px;
    color: #909399;
    font-size: 13px;
  }
}
.row {
  display: flex;
  gap: 20px;
}
.half {
  flex: 1;
}
</style>
