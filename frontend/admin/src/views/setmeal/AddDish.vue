<template>
  <el-dialog
    :model-value="modelValue"
    title="添加菜品"
    width="640px"
    @update:model-value="(v: boolean) => emit('update:modelValue', v)"
    @open="onOpen"
  >
    <div class="picker">
      <div class="left">
        <div class="cat-title">菜品分类</div>
        <div
          v-for="c in categories"
          :key="c.id"
          class="cat-item"
          :class="{ active: c.id === activeCat }"
          @click="selectCategory(c.id)"
        >
          {{ c.name }}
        </div>
      </div>
      <div class="right">
        <el-input v-model="keyword" placeholder="请输入菜品名称进行搜索" clearable size="small" style="margin-bottom: 10px" />
        <el-checkbox-group v-model="checkedIds">
          <div v-for="d in filteredDishes" :key="d.id" class="dish-item">
            <el-checkbox :value="d.id">{{ d.name }}</el-checkbox>
            <span class="price">{{ fmtMoney(d.price) }}</span>
          </div>
        </el-checkbox-group>
        <Empty v-if="!filteredDishes.length" />
      </div>
    </div>
    <template #footer>
      <el-button @click="emit('update:modelValue', false)">取消</el-button>
      <el-button type="primary" @click="confirm">添加</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { listDishByCategory, type Dish } from '@/api/dish'
import { listCategory, type Category } from '@/api/category'
import { fmtMoney } from '@/utils/format'
import Empty from '@/components/Empty.vue'

const props = defineProps<{ modelValue: boolean; selectedIds: number[] }>()
const emit = defineEmits<{
  'update:modelValue': [v: boolean]
  confirm: [dishes: Dish[]]
}>()

const categories = ref<Category[]>([])
const activeCat = ref(0)
const keyword = ref('')
const dishes = ref<Dish[]>([])
const checkedIds = ref<number[]>([])
// 记录所有分类下被选中的菜品对象，跨分类切换时不丢失。
const pickedMap = ref<Map<number, Dish>>(new Map())

const filteredDishes = computed(() =>
  keyword.value ? dishes.value.filter((d) => d.name.includes(keyword.value)) : dishes.value,
)

async function onOpen() {
  checkedIds.value = [...props.selectedIds]
  pickedMap.value = new Map()
  const res = await listCategory(1)
  categories.value = res.data
  if (res.data.length) {
    selectCategory(res.data[0].id)
  }
}

async function selectCategory(catId: number) {
  // 切换分类前，记下当前分类内已勾选的菜品对象。
  rememberChecked()
  activeCat.value = catId
  const res = await listDishByCategory(catId)
  dishes.value = res.data
}

function rememberChecked() {
  dishes.value.forEach((d) => {
    if (checkedIds.value.includes(d.id)) pickedMap.value.set(d.id, d)
    else pickedMap.value.delete(d.id)
  })
}

function confirm() {
  rememberChecked()
  emit('confirm', Array.from(pickedMap.value.values()))
  emit('update:modelValue', false)
}
</script>

<style scoped lang="scss">
.picker {
  display: flex;
  height: 360px;
  border: 1px solid #ebeef5;
  border-radius: 4px;
}
.left {
  width: 160px;
  border-right: 1px solid #ebeef5;
  overflow-y: auto;
  .cat-title {
    padding: 10px;
    font-weight: 600;
    color: #909399;
    font-size: 13px;
  }
  .cat-item {
    padding: 10px 14px;
    cursor: pointer;
    font-size: 14px;
    &:hover {
      background: #f5f7fa;
    }
    &.active {
      color: var(--el-color-primary);
      background: #fdf6ec;
    }
  }
}
.right {
  flex: 1;
  padding: 10px 14px;
  overflow-y: auto;
}
.dish-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 6px 0;
  .price {
    color: #f56c6c;
    font-size: 13px;
  }
}
</style>
