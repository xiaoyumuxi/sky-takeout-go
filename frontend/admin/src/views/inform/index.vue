<template>
  <div class="app-container">
    <HeadLable><span class="page-title">通知中心</span></HeadLable>
    <el-table v-if="list.length" :data="list" stripe>
      <el-table-column prop="title" label="标题" />
      <el-table-column prop="content" label="内容" />
      <el-table-column prop="createTime" label="时间" :formatter="fmtTime" />
    </el-table>
    <Empty v-else />
    <Pagination
      v-if="list.length"
      v-model:page="query.page"
      v-model:page-size="query.pageSize"
      :total="total"
      @update:page="load"
      @change="load"
    />
  </div>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { pageMessages } from '@/api/inform'
import { fmtTime } from '@/utils/format'
import HeadLable from '@/components/HeadLable.vue'
import Empty from '@/components/Empty.vue'
import Pagination from '@/components/Pagination.vue'

const list = ref<unknown[]>([])
const total = ref(0)
const query = reactive({ page: 1, pageSize: 10 })

async function load() {
  const res = await pageMessages({ page: query.page, pageSize: query.pageSize })
  list.value = res.data.records
  total.value = res.data.total
}

load()
</script>

<style scoped>
.page-title {
  font-size: 16px;
  font-weight: 600;
}
</style>
