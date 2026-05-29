<template>
  <div class="app-container">
    <div class="table-bar">
      <label>分类名称：</label>
      <el-input
        v-model="query.name"
        placeholder="请输入分类名称"
        style="width: 200px"
        clearable
        @keyup.enter="search"
        @clear="search"
      />
      <label style="margin-left: 12px">分类类型：</label>
      <el-select v-model="query.type" placeholder="全部" clearable style="width: 140px" @change="search">
        <el-option label="菜品分类" :value="1" />
        <el-option label="套餐分类" :value="2" />
      </el-select>
      <el-button type="primary" @click="search">查询</el-button>
      <div class="right">
        <el-button type="primary" @click="openAdd(1)">+ 新增菜品分类</el-button>
        <el-button type="primary" @click="openAdd(2)">+ 新增套餐分类</el-button>
      </div>
    </div>

    <el-table v-if="list.length" :data="list" stripe>
      <el-table-column prop="name" label="分类名称" />
      <el-table-column label="分类类型">
        <template #default="{ row }">{{ row.type === 1 ? '菜品分类' : '套餐分类' }}</template>
      </el-table-column>
      <el-table-column prop="sort" label="排序" />
      <el-table-column label="状态">
        <template #default="{ row }">
          <span class="status-text" :class="row.status === 1 ? 'enabled' : 'disabled'">
            {{ row.status === 1 ? '启用' : '禁用' }}
          </span>
        </template>
      </el-table-column>
      <el-table-column prop="updateTime" label="操作时间" :formatter="fmtTime" />
      <el-table-column label="操作" width="220" align="center">
        <template #default="{ row }">
          <el-button link class="op-edit" @click="openEdit(row)">修改</el-button>
          <el-button link :class="row.status === 1 ? 'op-del' : 'op-edit'" @click="toggleStatus(row)">
            {{ row.status === 1 ? '禁用' : '启用' }}
          </el-button>
          <el-button link class="op-del" @click="remove(row)">删除</el-button>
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

    <el-dialog v-model="dialog" :title="dialogTitle" width="500px">
      <el-form ref="formRef" :model="form" :rules="rules" label-width="100px">
        <el-form-item label="分类名称" prop="name">
          <el-input v-model="form.name" placeholder="请输入分类名称" />
        </el-form-item>
        <el-form-item label="排序" prop="sort">
          <el-input v-model.number="form.sort" placeholder="请输入排序" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialog = false">取消</el-button>
        <el-button type="primary" @click="submit">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import {
  addCategory,
  deleteCategory,
  pageCategory,
  setCategoryStatus,
  updateCategory,
  type Category,
} from '@/api/category'
import { fmtTime } from '@/utils/format'
import Empty from '@/components/Empty.vue'
import Pagination from '@/components/Pagination.vue'

const list = ref<Category[]>([])
const total = ref(0)
const searched = ref(false)
const query = reactive({ page: 1, pageSize: 10, name: '', type: '' as number | '' })

const dialog = ref(false)
const isEdit = ref(false)
const formRef = ref<FormInstance>()
const form = reactive({ id: 0, name: '', type: 1, sort: 0 })

const dialogTitle = computed(() =>
  isEdit.value ? '修改分类' : form.type === 1 ? '新增菜品分类' : '新增套餐分类',
)

const rules: FormRules = {
  name: [{ required: true, message: '请输入分类名称', trigger: 'blur' }],
  sort: [{ required: true, message: '请输入排序', trigger: 'blur' }],
}

async function load() {
  const res = await pageCategory({
    page: query.page,
    pageSize: query.pageSize,
    name: query.name || undefined,
    type: query.type || undefined,
  })
  list.value = res.data.records
  total.value = res.data.total
}

function search() {
  searched.value = !!query.name || query.type !== ''
  query.page = 1
  load()
}

function openAdd(type: number) {
  isEdit.value = false
  Object.assign(form, { id: 0, name: '', type, sort: 0 })
  dialog.value = true
  formRef.value?.clearValidate()
}

function openEdit(row: Category) {
  isEdit.value = true
  Object.assign(form, { id: row.id, name: row.name, type: row.type, sort: row.sort })
  dialog.value = true
  formRef.value?.clearValidate()
}

async function submit() {
  await formRef.value?.validate()
  if (isEdit.value) {
    await updateCategory({ id: form.id, name: form.name, type: form.type, sort: form.sort })
  } else {
    await addCategory({ name: form.name, type: form.type, sort: form.sort })
  }
  ElMessage.success('保存成功')
  dialog.value = false
  load()
}

async function toggleStatus(row: Category) {
  const target = row.status === 1 ? 0 : 1
  await setCategoryStatus(target, row.id)
  ElMessage.success('操作成功')
  load()
}

async function remove(row: Category) {
  await ElMessageBox.confirm('确定删除该分类吗？', '提示', { type: 'warning' })
  await deleteCategory(row.id)
  ElMessage.success('删除成功')
  load()
}

load()
</script>
