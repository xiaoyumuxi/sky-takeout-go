<template>
  <div class="app-container">
    <HeadLable><span class="page-title">{{ isEdit ? '修改套餐' : '新建套餐' }}</span></HeadLable>

    <el-form ref="formRef" :model="form" :rules="rules" label-width="120px" style="max-width: 760px">
      <el-form-item label="套餐名称" prop="name">
        <el-input v-model="form.name" placeholder="请输入套餐名称" />
      </el-form-item>
      <el-form-item label="套餐分类" prop="categoryId">
        <el-select v-model="form.categoryId" placeholder="请选择套餐分类" style="width: 100%">
          <el-option v-for="c in categories" :key="c.id" :label="c.name" :value="c.id" />
        </el-select>
      </el-form-item>
      <el-form-item label="套餐价格" prop="price">
        <el-input v-model="form.price" placeholder="请输入套餐价格" style="width: 220px" />
      </el-form-item>

      <el-form-item label="套餐菜品" prop="setmealDishes">
        <div style="width: 100%">
          <el-button type="primary" plain @click="dishDialog = true">+ 添加菜品</el-button>
          <el-table v-if="form.setmealDishes.length" :data="form.setmealDishes" style="margin-top: 10px">
            <el-table-column prop="name" label="名称" />
            <el-table-column label="原价">
              <template #default="{ row }">{{ fmtMoney(row.price) }}</template>
            </el-table-column>
            <el-table-column label="份数" width="160">
              <template #default="{ row }">
                <el-input-number v-model="row.copies" :min="1" :max="99" size="small" />
              </template>
            </el-table-column>
            <el-table-column label="操作" width="100" align="center">
              <template #default="{ $index }">
                <el-button link class="op-del" @click="form.setmealDishes.splice($index, 1)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>
        </div>
      </el-form-item>

      <el-form-item label="套餐图片" prop="pic">
        <ImageUpload v-model="form.pic" />
      </el-form-item>
      <el-form-item label="套餐描述">
        <el-input v-model="form.detail" type="textarea" :rows="3" maxlength="200" show-word-limit placeholder="套餐描述，最多200字" />
      </el-form-item>

      <el-form-item>
        <el-button @click="back">取消</el-button>
        <el-button type="primary" @click="submit">保存</el-button>
        <el-button v-if="!isEdit" type="primary" plain @click="submitContinue">保存并继续添加</el-button>
      </el-form-item>
    </el-form>

    <AddDish v-model="dishDialog" :selected-ids="selectedDishIds" @confirm="onDishesPicked" />
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { addSetmeal, getSetmeal, updateSetmeal, type SetmealDish } from '@/api/setmeal'
import { listCategory, type Category } from '@/api/category'
import type { Dish } from '@/api/dish'
import { fmtMoney } from '@/utils/format'
import HeadLable from '@/components/HeadLable.vue'
import ImageUpload from '@/components/ImageUpload.vue'
import AddDish from './AddDish.vue'

const route = useRoute()
const router = useRouter()
const formRef = ref<FormInstance>()
const categories = ref<Category[]>([])
const dishDialog = ref(false)

const id = computed(() => (route.query.id ? Number(route.query.id) : 0))
const isEdit = computed(() => !!id.value)

const form = reactive({
  id: 0,
  name: '',
  categoryId: '' as number | '',
  price: '' as number | string,
  pic: '',
  detail: '',
  setmealDishes: [] as SetmealDish[],
})

const selectedDishIds = computed(() => form.setmealDishes.map((d) => d.dishId))

const rules: FormRules = {
  name: [{ required: true, message: '请输入套餐名称', trigger: 'blur' }],
  categoryId: [{ required: true, message: '请选择套餐分类', trigger: 'change' }],
  price: [
    { required: true, message: '请输入套餐价格', trigger: 'blur' },
    { pattern: /^([1-9]\d{0,5}|0)(\.\d{1,2})?$/, message: '价格格式不正确', trigger: 'blur' },
  ],
  pic: [{ required: true, message: '请上传套餐图片', trigger: 'change' }],
  setmealDishes: [
    {
      validator: (_r, _v, cb) =>
        form.setmealDishes.length ? cb() : cb(new Error('请添加套餐菜品')),
      trigger: 'change',
    },
  ],
}

function onDishesPicked(dishes: Dish[]) {
  // 合并新选菜品，保留已存在的份数。
  const existing = new Map(form.setmealDishes.map((d) => [d.dishId, d]))
  form.setmealDishes = dishes.map((d) => {
    const prev = existing.get(d.id)
    return prev || { dishId: d.id, name: d.name, price: d.price, copies: 1 }
  })
}

async function loadCategories() {
  const res = await listCategory(2)
  categories.value = res.data
}

async function loadDetail() {
  if (!isEdit.value) return
  const res = await getSetmeal(id.value)
  const s = res.data
  Object.assign(form, {
    id: s.id,
    name: s.name,
    categoryId: s.categoryId,
    price: s.price,
    pic: s.pic,
    detail: s.detail,
    setmealDishes: (s.setmealDishes || []).map((d) => ({
      dishId: d.dishId,
      name: d.name,
      price: d.price,
      copies: d.copies,
    })),
  })
}

async function doSave() {
  await formRef.value?.validate()
  const payload = {
    id: form.id,
    name: form.name,
    categoryId: form.categoryId as number,
    price: form.price,
    pic: form.pic,
    detail: form.detail,
    setmealDishes: form.setmealDishes,
  }
  if (isEdit.value) {
    await updateSetmeal(payload)
  } else {
    await addSetmeal(payload)
  }
  ElMessage.success('保存成功')
}

async function submit() {
  await doSave()
  back()
}

async function submitContinue() {
  await doSave()
  formRef.value?.resetFields()
  form.setmealDishes = []
  form.pic = ''
}

function back() {
  router.push('/setmeal')
}

loadCategories()
loadDetail()
</script>

<style scoped>
.page-title {
  font-size: 16px;
  font-weight: 600;
}
</style>
