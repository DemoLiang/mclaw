<template>
  <div class="p-4">
    <h2>我的空间</h2>
    <el-button type="primary" @click="workspaceDialogVisible = true">新建空间</el-button>

    <el-table :data="workspaces" class="mt-4">
      <el-table-column prop="name" label="名称" />
      <el-table-column prop="type" label="类型" />
      <el-table-column label="操作">
        <template #default="{ row }">
          <el-button size="small" @click="openMemberDialog(row)">添加成员</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="workspaceDialogVisible" title="新建空间">
      <el-form :model="workspaceForm">
        <el-form-item label="名称">
          <el-input v-model="workspaceForm.name" />
        </el-form-item>
        <el-form-item label="Slug">
          <el-input v-model="workspaceForm.slug" />
        </el-form-item>
        <el-form-item label="类型">
          <el-select v-model="workspaceForm.type" placeholder="选择类型">
            <el-option label="公司" value="company" />
            <el-option label="部门" value="department" />
            <el-option label="个人" value="personal" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="workspaceDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="saveWorkspace">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="memberDialogVisible" title="添加成员">
      <el-form :model="memberForm">
        <el-form-item label="用户">
          <el-select v-model="memberForm.userId" placeholder="选择用户">
            <el-option v-for="u in users" :key="u.id" :label="u.nickname || u.username" :value="u.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="角色">
          <el-select v-model="memberForm.role" placeholder="选择角色">
            <el-option label="管理员" value="admin" />
            <el-option label="成员" value="member" />
            <el-option label="访客" value="viewer" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="memberDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="saveMember">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { listWorkspaces, createWorkspace, addMember, listUsers, type Workspace, type User } from '../api/user'

const workspaces = ref<Workspace[]>([])
const users = ref<User[]>([])
const workspaceDialogVisible = ref(false)
const memberDialogVisible = ref(false)
const workspaceForm = reactive({ name: '', slug: '', type: 'company' })
const memberForm = reactive({ userId: undefined as number | undefined, role: 'member' })
let selectedWorkspace: Workspace | null = null

async function load() {
  const res = await listWorkspaces()
  workspaces.value = res.data as Workspace[]
}

async function loadUsers() {
  const res = await listUsers()
  users.value = res.data as User[]
}

async function saveWorkspace() {
  try {
    await createWorkspace({ ...workspaceForm })
    ElMessage.success('创建成功')
    workspaceDialogVisible.value = false
    await load()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.message || '创建失败')
  }
}

function openMemberDialog(row: Workspace) {
  selectedWorkspace = row
  memberForm.userId = undefined
  memberForm.role = 'member'
  memberDialogVisible.value = true
}

async function saveMember() {
  if (!selectedWorkspace || !memberForm.userId) return
  try {
    await addMember(selectedWorkspace.id, memberForm.userId, memberForm.role)
    ElMessage.success('添加成功')
    memberDialogVisible.value = false
  } catch (e: any) {
    ElMessage.error(e.response?.data?.message || '添加失败')
  }
}

onMounted(() => {
  load()
  loadUsers()
})
</script>
