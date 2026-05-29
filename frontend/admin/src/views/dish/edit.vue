<template>
  <div class="app-container">
    <HeadLable><span class="page-title">{{ isEdit ? '修改菜品' : '新建菜品' }}</span></HeadLable>

    <el-form ref="formRef" :model="form" :rules="rules" label-width="120px" style="max-width: 720px">
      <el-form-item label="菜品名称" prop="name">
        <el-input v-model="form.name" placeholder="请输入菜品名称" />
      </el-form-item>
      <el-form-item label="菜品分类" prop="categoryId">
        <el-select v-model="form.categoryId" placeholder="请选择菜品分类" style="width: 100%">
          <el-option v-for="c in categories" :key="c.id" :label="c.name" :value="c.id" />
        </el-select>
      </el-form-item>
      <el-form-item label="菜品价格" prop="price">
        <el-input v-model="form.price" placeholder="请输入菜品价格" style="width: 220px" />
      </el-form-item>

      <el-form-item label="口味做法配置">
        <div class="flavors">
          <div v-for="(f, i) in form.flavors" :key="i" class="flavor-row">
            <el-input v-model="f.name" placeholder="口味名" style="width: 120px" />
            <div class="tags">
              <el-tag
                v-for="(tag, ti) in f.tags"
                :key="ti"
                closable
                @close="f.tags.splice(ti, 1)"
              >
                {{ tag }}
              </el-tag>
              <el-input
                v-if="f.editing"
                ref="tagInputRefs"
                v-model="f.input"
                size="small"
                style="width: 90px"
                @keyup.enter="confirmTag(f)"
                @blur="confirmTag(f)"
              />
              <el-button v-else size="small" @click="f.editing = true">+ 添加</el-button>
            </div>
            <el-button link class="op-del" @click="form.flavors.splice(i, 1)">删除</el-button>
          </div>
          <el-button v-if="form.flavors.length < 10" type="primary" plain size="small" @click="addFlavor">
            + 添加口味
          </el-button>
        </div>
      </el-form-item>

      <el-form-item label="菜品图片" prop="pic">
        <ImageUpload v-model="form.pic" />
      </el-form-item>
      <el-form-item label="菜品描述">
        <el-input v-model="form.detail" type="textarea" :rows="3" maxlength="200" show-word-limit placeholder="菜品描述，最多200字" />
      </el-form-item>

      <el-form-item>
        <el-button @click="back">取消</el-button>
        <el-button type="primary" @click="submit">保存</el-button>
        <el-button v-if="!isEdit" type="primary" plain @click="submitContinue">保存并继续添加</el-button>
      </el-form-item>
    </el-form>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { addDish, getDish, updateDish, type DishFlavor } from '@/api/dish'
import { listCategory, type Category } from '@/api/category'
import HeadLable from '@/components/HeadLable.vue'
import ImageUpload from '@/components/ImageUpload.vue'

interface FlavorUI {
  name: string
  tags: string[]
  editing: boolean
  input: string
}

const route = useRoute()
const router = useRouter()
const formRef = ref<FormInstance>()
const categories = ref<Category[]>([])

const id = computed(() => (route.query.id ? Number(route.query.id) : 0))
const isEdit = computed(() => !!id.value)

const form = reactive({
  id: 0,
  name: '',
  categoryId: '' as number | '',
  price: '' as number | string,
  pic: '',
  detail: '',
  flavors: [] as FlavorUI[],
})

const rules: FormRules = {
  name: [{ required: true, message: '请输入菜品名称', trigger: 'blur' }],
  categoryId: [{ required: true, message: '请选择菜品分类', trigger: 'change' }],
  price: [
    { required: true, message: '请输入菜品价格', trigger: 'blur' },
    {
      pattern: /^([1-9]\d{0,5}|0)(\.\d{1,2})?$/,
      message: '价格格式不正确',
      trigger: 'blur',
    },
  ],
  pic: [{ required: true, message: '请上传菜品图片', trigger: 'change' }],
}

function addFlavor() {
  form.flavors.push({ name: '', tags: [], editing: false, input: '' })
}

function confirmTag(f: FlavorUI) {
  const val = f.input.trim()
  if (val && !f.tags.includes(val)) f.tags.push(val)
  f.input = ''
  f.editing = false
}

async function loadCategories() {
  const res = await listCategory(1)
  categories.value = res.data
}

async function loadDetail() {
  if (!isEdit.value) return
  const res = await getDish(id.value)
  const d = res.data
  Object.assign(form, {
    id: d.id,
    name: d.name,
    categoryId: d.categoryId,
    price: d.price,
    pic: d.pic,
    detail: d.detail,
    flavors: (d.flavors || []).map((fl) => ({
      name: fl.name,
      tags: parseTags(fl.list),
      editing: false,
      input: '',
    })),
  })
}

// 口味值在后端是字符串（通常 JSON 数组文本），兼容普通逗号分隔。
function parseTags(list: string): string[] {
  if (!list) return []
  try {
    const arr = JSON.parse(list)
    if (Array.isArray(arr)) return arr.map(String)
  } catch {
    // 非 JSON，按逗号切分。
  }
  return list.split(',').map((s) => s.trim()).filter(Boolean)
}

function buildFlavors(): DishFlavor[] {
  return form.flavors
    .filter((f) => f.name.trim() && f.tags.length)
    .map((f) => ({ name: f.name.trim(), list: JSON.stringify(f.tags) }))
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
    flavors: buildFlavors(),
  }
  if (isEdit.value) {
    await updateDish(payload)
  } else {
    await addDish(payload)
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
  form.flavors = []
  form.pic = ''
}

function back() {
  router.push('/dish')
}

loadCategories()
loadDetail()
</script>

<style scoped lang="scss">
.page-title {
  font-size: 16px;
  font-weight: 600;
}
.flavors {
  width: 100%;
}
.flavor-row {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 10px;
}
.tags {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
  flex: 1;
}
</style>
