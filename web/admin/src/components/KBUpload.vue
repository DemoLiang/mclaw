<template>
  <el-upload :auto-upload="false" :on-change="handleChange" :show-file-list="false">
    <el-button size="small">上传文档</el-button>
  </el-upload>
</template>

<script setup lang="ts">
import { ElMessage } from 'element-plus'
import { uploadDocument } from '../api/kb'

const props = defineProps<{ kbId: number }>()
const emit = defineEmits(['success'])

async function handleChange(file: any) {
  try {
    await uploadDocument(props.kbId, file.raw)
    ElMessage.success('上传成功，处理中')
    emit('success')
  } catch (e: any) {
    ElMessage.error(e.response?.data?.message || '上传失败')
  }
}
</script>
