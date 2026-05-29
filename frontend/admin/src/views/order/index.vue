<template>
  <div class="app-container">
    <el-tabs v-model="activeTab" @tab-change="onTabChange">
      <el-tab-pane v-for="t in tabs" :key="t.value" :label="t.label" :name="String(t.value)" />
    </el-tabs>

    <div class="table-bar">
      <label>订单号：</label>
      <el-input v-model="query.number" placeholder="请输入订单号" style="width: 160px" clearable />
      <label style="margin-left: 12px">手机号：</label>
      <el-input v-model="query.phone" placeholder="请输入手机号" style="width: 160px" clearable />
      <label style="margin-left: 12px">下单时间：</label>
      <el-date-picker
        v-model="dateRange"
        type="datetimerange"
        range-separator="至"
        start-placeholder="开始时间"
        end-placeholder="结束时间"
        value-format="YYYY-MM-DD HH:mm:ss"
        style="width: 360px"
      />
      <el-button type="primary" style="margin-left: 12px" @click="search">查询</el-button>
    </div>

    <el-table v-if="list.length" :data="list" stripe>
      <el-table-column prop="number" label="订单号" width="180" />
      <el-table-column prop="consignee" label="用户名" />
      <el-table-column prop="phone" label="手机号" width="130" />
      <el-table-column prop="address" label="地址" show-overflow-tooltip />
      <el-table-column label="下单时间" :formatter="(r:any)=>fmtTime(r,null,r.orderTime)" width="160" />
      <el-table-column label="实收金额" width="100">
        <template #default="{ row }">{{ fmtMoney(row.amount) }}</template>
      </el-table-column>
      <el-table-column label="订单状态" width="100">
        <template #default="{ row }">{{ statusText(row.status) }}</template>
      </el-table-column>
      <el-table-column label="操作" width="200" align="center" fixed="right">
        <template #default="{ row }">
          <el-button link class="op-edit" @click="openDetail(row.id)">查看</el-button>
          <el-button v-if="row.status === 2" link class="op-edit" @click="accept(row)">接单</el-button>
          <el-button v-if="row.status === 2" link class="op-del" @click="reject(row)">拒单</el-button>
          <el-button v-if="row.status === 3" link class="op-edit" @click="deliver(row)">派送</el-button>
          <el-button v-if="row.status === 4" link class="op-edit" @click="complete(row)">完成</el-button>
          <el-button
            v-if="[1, 3, 4].includes(row.status)"
            link
            class="op-del"
            @click="cancel(row)"
          >
            取消
          </el-button>
        </template>
      </el-table-column>
    </el-table>
    <Empty v-else :is-search="searched" />

    <Pagination v-model:page="query.page" v-model:page-size="query.pageSize" :total="total" @update:page="load" @change="load" />

    <OrderDetail v-model="detailVisible" :order-id="detailId" @changed="load" />
  </div>
</template>

<script setup lang="ts">
import { reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  cancelOrder,
  completeOrder,
  confirmOrder,
  deliveryOrder,
  pageOrder,
  rejectOrder,
  type Order,
} from '@/api/order'
import { fmtMoney, fmtTime } from '@/utils/format'
import { ORDER_STATUS_TEXT } from '@/utils/orderStatus'
import Empty from '@/components/Empty.vue'
import Pagination from '@/components/Pagination.vue'
import OrderDetail from './OrderDetail.vue'

const route = useRoute()
const tabs = [
  { label: '全部订单', value: 0 },
  { label: '待接单', value: 2 },
  { label: '待派送', value: 3 },
  { label: '派送中', value: 4 },
  { label: '已完成', value: 5 },
  { label: '已取消', value: 6 },
]

const activeTab = ref('0')
const list = ref<Order[]>([])
const total = ref(0)
const searched = ref(false)
const dateRange = ref<[string, string] | null>(null)
const query = reactive({ page: 1, pageSize: 10, number: '', phone: '', status: 0 })

const detailVisible = ref(false)
const detailId = ref(0)

function statusText(status: number) {
  return ORDER_STATUS_TEXT[status] || '未知'
}

async function load() {
  const res = await pageOrder({
    page: query.page,
    pageSize: query.pageSize,
    number: query.number || undefined,
    phone: query.phone || undefined,
    status: query.status || undefined,
    beginTime: dateRange.value?.[0],
    endTime: dateRange.value?.[1],
  })
  list.value = res.data.records
  total.value = res.data.total
}

function search() {
  searched.value = true
  query.page = 1
  load()
}

function onTabChange(name: string | number) {
  query.status = Number(name)
  query.page = 1
  load()
}

function openDetail(id: number) {
  detailId.value = id
  detailVisible.value = true
}

async function accept(row: Order) {
  await confirmOrder(row.id)
  ElMessage.success('已接单')
  load()
}

async function reject(row: Order) {
  const { value } = await ElMessageBox.prompt('请输入拒单原因', '拒单', {
    inputPlaceholder: '请输入拒单原因',
  })
  await rejectOrder(row.id, value || '商家拒单')
  ElMessage.success('已拒单')
  load()
}

async function deliver(row: Order) {
  await deliveryOrder(row.id)
  ElMessage.success('开始派送')
  load()
}

async function complete(row: Order) {
  await completeOrder(row.id)
  ElMessage.success('订单已完成')
  load()
}

async function cancel(row: Order) {
  const { value } = await ElMessageBox.prompt('请输入取消原因', '取消订单', {
    inputPlaceholder: '请输入取消原因',
  })
  await cancelOrder(row.id, value || '商家取消')
  ElMessage.success('订单已取消')
  load()
}

// 支持从工作台带 ?status= 进入对应 tab。
watch(
  () => route.query.status,
  (s) => {
    if (s !== undefined && route.path === '/order') {
      activeTab.value = String(s || 0)
      query.status = Number(s || 0)
    }
  },
  { immediate: true },
)

load()
</script>
