<template>
  <div class="p-4">
    <h2>数字员工</h2>
    <el-button type="primary" @click="openCreate">新建 Agent</el-button>

    <el-table :data="agents" class="mt-4">
      <el-table-column prop="name" label="名称" />
      <el-table-column prop="modelName" label="模型" />
      <el-table-column prop="primaryKbId" label="主知识库" />
      <el-table-column label="操作">
        <template #default="{ row }">
          <el-button size="small" @click="editAgent(row)">编辑</el-button>
          <el-button size="small" @click="openBindDialog(row)">绑定知识库</el-button>
          <el-button size="small" type="danger" @click="removeAgent(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="dialogVisible" title="Agent">
      <el-form :model="form">
        <el-form-item label="名称">
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="模型">
          <el-input v-model="form.modelName" />
        </el-form-item>
        <el-form-item label="主知识库">
          <el-select v-model="form.primaryKbId" placeholder="选择知识库" clearable>
            <el-option v-for="kb in kbs" :key="kb.id" :label="kb.name" :value="kb.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="系统提示词">
          <el-input v-model="form.systemPrompt" type="textarea" rows="6" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="save">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="bindDialogVisible" title="绑定知识库">
      <el-select v-model="selectedKBIds" multiple placeholder="选择知识库">
        <el-option v-for="kb in kbs" :key="kb.id" :label="kb.name" :value="kb.id" />
      </el-select>
      <template #footer>
        <el-button @click="bindDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="saveBind">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { listAgents, createAgent, updateAgent, deleteAgent, bindKBs, type Agent } from '../api/agent'
import { listKBs, type KB } from '../api/kb'

const agents = ref<Agent[]>([])
const kbs = ref<KB[]>([])
const dialogVisible = ref(false)
const bindDialogVisible = ref(false)
const form = reactive<Partial<Agent>>({
  name: '',
  modelName: 'deepseek-chat',
  systemPrompt: 'You are a helpful assistant.',
})
const selectedKBIds = ref<number[]>([])
let editingId: number | null = null
let bindingAgent: Agent | null = null

async function load() {
  const res = await listAgents()
  agents.value = res.data as Agent[]
}

async function loadKBs() {
  const res = await listKBs()
  kbs.value = res.data as KB[]
}

function openCreate() {
  editingId = null
  form.name = ''
  form.modelName = 'deepseek-chat'
  form.systemPrompt = 'You are a helpful assistant.'
  form.primaryKbId = undefined
  dialogVisible.value = true
}

function editAgent(row: Agent) {
  editingId = row.id
  form.name = row.name
  form.modelName = row.modelName
  form.systemPrompt = row.systemPrompt
  form.primaryKbId = row.primaryKbId
  dialogVisible.value = true
}

async function save() {
  try {
    if (editingId) {
      await updateAgent(editingId, form)
    } else {
      await createAgent({ ...form, workspaceId: 1 })
    }
    ElMessage.success('保存成功')
    dialogVisible.value = false
    await load()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.message || '保存失败')
  }
}

async function removeAgent(row: Agent) {
  try {
    await deleteAgent(row.id)
    ElMessage.success('删除成功')
    await load()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.message || '删除失败')
  }
}

function openBindDialog(row: Agent) {
  bindingAgent = row
  selectedKBIds.value = []
  bindDialogVisible.value = true
}

async function saveBind() {
  if (!bindingAgent) return
  try {
    await bindKBs(bindingAgent.id, selectedKBIds.value)
    ElMessage.success('绑定成功')
    bindDialogVisible.value = false
  } catch (e: any) {
    ElMessage.error(e.response?.data?.message || '绑定失败')
  }
}

onMounted(() => {
  load()
  loadKBs()
})
</script>
