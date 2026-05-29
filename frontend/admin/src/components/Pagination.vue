<template>
  <div class="page-list">
    <el-pagination
      :current-page="page"
      :page-size="pageSize"
      :page-sizes="[10, 20, 30, 40]"
      :total="total"
      layout="total, sizes, prev, pager, next, jumper"
      @current-change="(p: number) => emit('update:page', p)"
      @size-change="onSizeChange"
    />
  </div>
</template>

<script setup lang="ts">
defineProps<{ page: number; pageSize: number; total: number }>()
const emit = defineEmits<{
  'update:page': [v: number]
  'update:pageSize': [v: number]
  change: []
}>()

// 改变每页条数时回到第一页并通知刷新。
function onSizeChange(size: number) {
  emit('update:pageSize', size)
  emit('update:page', 1)
  emit('change')
}
</script>
