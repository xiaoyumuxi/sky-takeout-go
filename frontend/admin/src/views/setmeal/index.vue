<template>
  <div class="app-container">
    <div class="table-bar">
      <label>套餐名称：</label>
      <el-input v-model="query.name" placeholder="请输入套餐名称" style="width: 180px" clearable @keyup.enter="search" @clear="search" />
      <label style="margin-left: 12px">套餐分类：</label>
      <el-select v-model="query.categoryId" placeholder="全部" clearable style="width: 150px" @change="search">
        <el-option v-for="c in categories" :key="c.id" :label="c.name" :value="c.id" />
      </el-select>
      <label style="margin-left: 12px">售卖状态：</label>
      <el-select v-model="query.status" placeholder="全部" clearable style="width: 120px" @change="search">
        <el-option label="启售" :value="1" />
        <el-option label="停售" :value="0" />
      </el-select>
      <el-button type="primary" @click="search">查询</el-button>
      <div class="right">
        <el-button :disabled="!selected.length" @click="batchDelete">批量删除</el-button>
        <el-button type="primary" @click="goAdd">+ 新建套餐</el-button>
      </div>
    </div>

    <el-table v-if="list.length" :data="list" stripe @selection-change="onSelect">
      <el-table-column type="selection" width="50" />
      <el-table-column prop="name" label="套餐名称" />
      <el-table-column label="图片">
        <template #default="{ row }">
          <el-image v-if="row.pic" :src="row.pic" style="width: 80px; height: 40px" fit="cover" :preview-src-list="[row.pic]" preview-teleported />
        </template>
      </el-table-column>
      <el-table-column label="套餐分类">
        <template #default="{ row }">{{ categoryName(row.categoryId) }}</template>
      </el-table-column>
      <el-table-column label="套餐价">
        <template #default="{ row }">{{ fmtMoney(row.price) }}</template>
      </el-table-column>
      <el-table-column label="售卖状态">
        <template #default="{ row }">
          <span class="status-text" :class="row.status === 1 ? 'enabled' : 'disabled'">
            {{ row.status === 1 ? '启售' : '停售' }}
          </span>
        </template>
      </el-table-column>
      <el-table-column prop="updateTime" label="最后操作时间" :formatter="fmtTime" />
      <el-table-column label="操作" width="200" align="center">
        <template #default="{ row }">
          <el-button link class="op-edit" @click="goEdit(row.id)">修改</el-button>
          <el-button link class="op-edit" @click="toggleStatus(row)">{{ row.status === 1 ? '停售' : '启售' }}</el-button>
          <el-button link class="op-del" @click="remove(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>
    <Empty v-else :is-search="searched" />

    <Pagination v-model:page="query.page" v-model:page-size="query.pageSize" :total="total" @update:page="load" @change="load" />
  </div>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { deleteSetmeal, pageSetmeal, setSetmealStatus, type Setmeal } from '@/api/setmeal'
import { listCategory, type Category } from '@/api/category'
import { fmtMoney, fmtTime } from '@/utils/format'
import Empty from '@/components/Empty.vue'
import Pagination from '@/components/Pagination.vue'

const router = useRouter()
const list = ref<Setmeal[]>([])
const total = ref(0)
const searched = ref(false)
const categories = ref<Category[]>([])
const selected = ref<Setmeal[]>([])
const query = reactive({ page: 1, pageSize: 10, name: '', categoryId: '' as number | '', status: '' as number | '' })

const catMap = ref<Record<number, string>>({})
function categoryName(id: number) {
  return catMap.value[id] || '-'
}

async function loadCategories() {
  const res = await listCategory(2)
  categories.value = res.data
  res.data.forEach((c) => (catMap.value[c.id] = c.name))
}

async function load() {
  const res = await pageSetmeal({
    page: query.page,
    pageSize: query.pageSize,
    name: query.name || undefined,
    categoryId: query.categoryId || undefined,
    status: query.status === '' ? undefined : query.status,
  })
  list.value = res.data.records
  total.value = res.data.total
}

function search() {
  searched.value = !!query.name || query.categoryId !== '' || query.status !== ''
  query.page = 1
  load()
}

function onSelect(rows: Setmeal[]) {
  selected.value = rows
}

function goAdd() {
  router.push('/setmeal/add')
}
function goEdit(id: number) {
  router.push({ path: '/setmeal/add', query: { id } })
}

async function toggleStatus(row: Setmeal) {
  await setSetmealStatus(row.status === 1 ? 0 : 1, row.id)
  ElMessage.success('操作成功')
  load()
}

async function remove(row: Setmeal) {
  await ElMessageBox.confirm('确定删除该套餐吗？', '提示', { type: 'warning' })
  await deleteSetmeal(String(row.id))
  ElMessage.success('删除成功')
  load()
}

async function batchDelete() {
  await ElMessageBox.confirm(`确定删除选中的 ${selected.value.length} 个套餐吗？`, '提示', { type: 'warning' })
  await deleteSetmeal(selected.value.map((d) => d.id).join(','))
  ElMessage.success('删除成功')
  load()
}

loadCategories()
load()
</script>
