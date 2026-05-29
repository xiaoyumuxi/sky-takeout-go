<template>
  <div class="empty">
    <el-icon :size="64" color="#dcdfe6"><Box /></el-icon>
    <p>{{ isSearch ? '没有找到相关数据' : '暂无数据' }}</p>
  </div>
</template>

<script setup lang="ts">
defineProps<{ isSearch?: boolean }>()
</script>

<style scoped>
.empty {
  padding: 60px 0;
  text-align: center;
  color: #909399;
}
.empty p {
  margin-top: 12px;
  font-size: 14px;
}
</style>
