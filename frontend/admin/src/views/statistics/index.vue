<template>
  <div class="app-container">
    <div class="stat-bar">
      <el-radio-group v-model="preset" @change="onPresetChange">
        <el-radio-button :value="1">今日</el-radio-button>
        <el-radio-button :value="2">近7天</el-radio-button>
        <el-radio-button :value="3">近30天</el-radio-button>
        <el-radio-button :value="4">本周</el-radio-button>
        <el-radio-button :value="5">本月</el-radio-button>
      </el-radio-group>
      <el-date-picker
        v-model="customRange"
        type="daterange"
        range-separator="至"
        start-placeholder="开始日期"
        end-placeholder="结束日期"
        value-format="YYYY-MM-DD"
        style="margin-left: 16px; width: 280px"
        @change="onCustomChange"
      />
      <div class="right">
        <el-button type="primary" @click="exportExcel">导出运营数据</el-button>
      </div>
    </div>

    <el-row :gutter="20">
      <el-col :span="12">
        <el-card shadow="never" header="营业额统计">
          <BaseChart :option="turnoverOption" />
        </el-card>
      </el-col>
      <el-col :span="12">
        <el-card shadow="never" header="用户统计">
          <BaseChart :option="userOption" />
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20" style="margin-top: 20px">
      <el-col :span="12">
        <el-card shadow="never" header="订单统计">
          <BaseChart :option="orderOption" />
        </el-card>
      </el-col>
      <el-col :span="12">
        <el-card shadow="never" header="销量排名 Top10">
          <BaseChart :option="top10Option" />
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { ref, shallowRef } from 'vue'
import type { EChartsOption } from 'echarts'
import { ElMessage } from 'element-plus'
import {
  exportReportUrl,
  getOrderStatistics,
  getTop10Statistics,
  getTurnoverStatistics,
  getUserStatistics,
} from '@/api/report'
import { rangeByPreset, splitCsv } from '@/utils/date'
import { useUserStore } from '@/stores/user'
import BaseChart from '@/components/BaseChart.vue'

const preset = ref(2)
const customRange = ref<[string, string] | null>(null)
const userStore = useUserStore()

const turnoverOption = shallowRef<EChartsOption>({})
const userOption = shallowRef<EChartsOption>({})
const orderOption = shallowRef<EChartsOption>({})
const top10Option = shallowRef<EChartsOption>({})

function currentRange(): [string, string] {
  if (customRange.value) return customRange.value
  return rangeByPreset(preset.value)
}

async function loadAll() {
  const [begin, end] = currentRange()
  const params = { begin, end }

  const [turnover, user, order, top10] = await Promise.all([
    getTurnoverStatistics(params),
    getUserStatistics(params),
    getOrderStatistics(params),
    getTop10Statistics(params),
  ])

  const tDates = splitCsv(turnover.data.dateList)
  turnoverOption.value = {
    tooltip: { trigger: 'axis' },
    xAxis: { type: 'category', data: tDates },
    yAxis: { type: 'value' },
    series: [{ name: '营业额', type: 'line', smooth: true, areaStyle: {}, data: splitCsv(turnover.data.turnoverList).map(Number), itemStyle: { color: '#ffc200' } }],
  }

  const uDates = splitCsv(user.data.dateList)
  userOption.value = {
    tooltip: { trigger: 'axis' },
    legend: { data: ['总用户', '新增用户'] },
    xAxis: { type: 'category', data: uDates },
    yAxis: { type: 'value' },
    series: [
      { name: '总用户', type: 'line', smooth: true, data: splitCsv(user.data.totalUserList).map(Number), itemStyle: { color: '#2892e5' } },
      { name: '新增用户', type: 'line', smooth: true, data: splitCsv(user.data.newUserList).map(Number), itemStyle: { color: '#1dc779' } },
    ],
  }

  const oDates = splitCsv(order.data.dateList)
  orderOption.value = {
    tooltip: { trigger: 'axis' },
    legend: { data: ['订单总数', '有效订单'] },
    xAxis: { type: 'category', data: oDates },
    yAxis: { type: 'value' },
    series: [
      { name: '订单总数', type: 'bar', data: splitCsv(order.data.orderCountList).map(Number), itemStyle: { color: '#bac0cd' } },
      { name: '有效订单', type: 'bar', data: splitCsv(order.data.validOrderCountList).map(Number), itemStyle: { color: '#ffc200' } },
    ],
  }

  const names = splitCsv(top10.data.nameList).reverse()
  const numbers = splitCsv(top10.data.numberList).map(Number).reverse()
  top10Option.value = {
    tooltip: { trigger: 'axis' },
    grid: { left: 120 },
    xAxis: { type: 'value' },
    yAxis: { type: 'category', data: names },
    series: [{ name: '销量', type: 'bar', data: numbers, itemStyle: { color: '#ffc200' } }],
  }
}

function onPresetChange() {
  customRange.value = null
  loadAll()
}

function onCustomChange(v: [string, string] | null) {
  if (v) loadAll()
}

// 导出 xlsx：带 token 直接 fetch 后触发下载。
async function exportExcel() {
  const resp = await fetch(exportReportUrl, {
    headers: { Authorization: `Bearer ${userStore.token}` },
  })
  if (!resp.ok) {
    ElMessage.error('导出失败')
    return
  }
  const blob = await resp.blob()
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `运营数据报表_${new Date().toISOString().slice(0, 10)}.xlsx`
  a.click()
  URL.revokeObjectURL(url)
}

loadAll()
</script>

<style scoped>
.stat-bar {
  display: flex;
  align-items: center;
  margin-bottom: 20px;
}
.stat-bar .right {
  margin-left: auto;
}
</style>
