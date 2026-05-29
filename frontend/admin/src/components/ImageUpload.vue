<template>
  <el-upload
    class="image-upload"
    :show-file-list="false"
    :before-upload="beforeUpload"
    :http-request="doUpload"
    accept="image/png,image/jpeg,image/jpg"
  >
    <img v-if="modelValue" :src="modelValue" class="preview" />
    <div v-else class="placeholder">
      <el-icon :size="28"><Plus /></el-icon>
      <span>上传图片</span>
    </div>
  </el-upload>
</template>

<script setup lang="ts">
import { ElMessage, type UploadRequestOptions } from 'element-plus'
import { uploadFile } from '@/api/common'

defineProps<{ modelValue: string }>()
const emit = defineEmits<{ 'update:modelValue': [v: string] }>()

function beforeUpload(file: File) {
  const okType = ['image/png', 'image/jpeg', 'image/jpg'].includes(file.type)
  if (!okType) {
    ElMessage.error('只能上传 PNG/JPG 图片')
    return false
  }
  if (file.size / 1024 / 1024 > 10) {
    ElMessage.error('图片大小不能超过 10MB')
    return false
  }
  return true
}

async function doUpload(options: UploadRequestOptions) {
  const res = await uploadFile(options.file)
  emit('update:modelValue', res.data)
  ElMessage.success('上传成功')
}
</script>

<style scoped lang="scss">
.image-upload {
  :deep(.el-upload) {
    border: 1px dashed #d9d9d9;
    border-radius: 6px;
    width: 200px;
    height: 200px;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    overflow: hidden;
    &:hover {
      border-color: var(--el-color-primary);
    }
  }
}
.preview {
  width: 200px;
  height: 200px;
  object-fit: cover;
}
.placeholder {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  color: #8c939d;
  font-size: 13px;
}
</style>
