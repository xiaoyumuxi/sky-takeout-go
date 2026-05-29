<template>
  <div class="app-container">
    <div class="table-bar">
      <label>员工姓名：</label>
      <el-input
        v-model="query.name"
        placeholder="请输入员工姓名"
        style="width: 220px"
        clearable
        @keyup.enter="search"
        @clear="search"
      />
      <el-button type="primary" @click="search">查询</el-button>
      <div class="right">
        <el-button type="primary" @click="goAdd">+ 添加员工</el-button>
      </div>
    </div>

    <el-table v-if="list.length" :data="list" stripe>
      <el-table-column prop="name" label="员工姓名" />
      <el-table-column prop="username" label="账号" />
      <el-table-column prop="phone" label="手机号" />
      <el-table-column label="账号状态">
        <template #default="{ row }">
          <span class="status-text" :class="row.status === 1 ? 'enabled' : 'disabled'">
            {{ row.status === 1 ? '启用' : '禁用' }}
          </span>
        </template>
      </el-table-column>
      <el-table-column prop="updateTime" label="最后操作时间" :formatter="fmtTime" />
      <el-table-column label="操作" width="160" align="center">
        <template #default="{ row }">
          <el-button link class="op-edit" :disabled="row.username === 'admin'" @click="goEdit(row.id)">
            修改
          </el-button>
          <el-button
            link
            :class="row.status === 1 ? 'op-del' : 'op-edit'"
            :disabled="row.username === 'admin'"
            @click="toggleStatus(row)"
          >
            {{ row.status === 1 ? '禁用' : '启用' }}
          </el-button>
        </template>
      </el-table-column>
    </el-table>
    <Empty v-else :is-search="searched" />

    <Pagination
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
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { pageEmployee, setEmployeeStatus, type Employee } from '@/api/employee'
import { fmtTime } from '@/utils/format'
import Empty from '@/components/Empty.vue'
import Pagination from '@/components/Pagination.vue'

const router = useRouter()
const list = ref<Employee[]>([])
const total = ref(0)
const searched = ref(false)
const query = reactive({ page: 1, pageSize: 10, name: '' })

async function load() {
  const res = await pageEmployee({
    page: query.page,
    pageSize: query.pageSize,
    name: query.name || undefined,
  })
  list.value = res.data.records
  total.value = res.data.total
}

function search() {
  searched.value = !!query.name
  query.page = 1
  load()
}

function goAdd() {
  router.push('/employee/add')
}

function goEdit(id: number) {
  router.push({ path: '/employee/add', query: { id } })
}

async function toggleStatus(row: Employee) {
  const target = row.status === 1 ? 0 : 1
  await ElMessageBox.confirm(`确定${target === 1 ? '启用' : '禁用'}该员工吗？`, '提示', {
    type: 'warning',
  })
  await setEmployeeStatus(target, row.id)
  ElMessage.success('操作成功')
  load()
}

load()
</script>
