<template>
  <el-dialog
    :model-value="modelValue"
    title="订单详情"
    width="700px"
    @update:model-value="(v: boolean) => emit('update:modelValue', v)"
    @open="load"
  >
    <template v-if="order">
      <el-descriptions :column="2" border>
        <el-descriptions-item label="订单号">{{ order.number }}</el-descriptions-item>
        <el-descriptions-item label="订单状态">{{ statusText(order.status) }}</el-descriptions-item>
        <el-descriptions-item label="用户名">{{ order.consignee }}</el-descriptions-item>
        <el-descriptions-item label="手机号">{{ order.phone }}</el-descriptions-item>
        <el-descriptions-item label="地址" :span="2">{{ order.address }}</el-descriptions-item>
        <el-descriptions-item label="下单时间">{{ formatTime(order.orderTime) }}</el-descriptions-item>
        <el-descriptions-item label="预计送达">{{ formatTime(order.estimatedDeliveryTime) || '-' }}</el-descriptions-item>
        <el-descriptions-item label="备注" :span="2">{{ order.remark || '-' }}</el-descriptions-item>
        <el-descriptions-item label="餐具数量">{{ order.tablewareNumber }}</el-descriptions-item>
        <el-descriptions-item label="实收金额">{{ fmtMoney(order.amount) }}</el-descriptions-item>
        <el-descriptions-item v-if="order.cancelReason" label="取消原因" :span="2">
          {{ order.cancelReason }}
        </el-descriptions-item>
        <el-descriptions-item v-if="order.rejectionReason" label="拒单原因" :span="2">
          {{ order.rejectionReason }}
        </el-descriptions-item>
      </el-descriptions>

      <h4 style="margin: 16px 0 8px">菜品明细</h4>
      <el-table :data="order.orderDetailList || []" size="small" border>
        <el-table-column prop="name" label="菜品" />
        <el-table-column prop="number" label="数量" width="80" />
        <el-table-column label="金额" width="100">
          <template #default="{ row }">{{ fmtMoney(row.amount) }}</template>
        </el-table-column>
      </el-table>
    </template>

    <template #footer>
      <el-button @click="emit('update:modelValue', false)">关闭</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { getOrderDetail, type Order } from '@/api/order'
import { fmtMoney, formatTime } from '@/utils/format'
import { ORDER_STATUS_TEXT } from '@/utils/orderStatus'

const props = defineProps<{ modelValue: boolean; orderId: number }>()
const emit = defineEmits<{ 'update:modelValue': [v: boolean]; changed: [] }>()

const order = ref<Order | null>(null)

function statusText(status: number) {
  return ORDER_STATUS_TEXT[status] || '未知'
}

async function load() {
  if (!props.orderId) return
  const res = await getOrderDetail(props.orderId)
  order.value = res.data
}
</script>
