<template>
  <div class="p-4">
    <h2>知识库</h2>
    <el-button type="primary" @click="openCreateDialog">新建知识库</el-button>

    <el-table :data="kbs" class="mt-4">
      <el-table-column prop="name" label="名称" />
      <el-table-column prop="ownerType" label="类型" />
      <el-table-column prop="status" label="状态" />
      <el-table-column label="操作">
        <template #default="{ row }">
          <KBUpload :kb-id="row.id" @success="loadDocuments(row)" />
          <el-button size="small" @click="openDocuments(row)" class="ml-2">文档</el-button>
          <el-button size="small" @click="openACLDialog(row)" class="ml-2">权限</el-button>
          <el-button size="small" type="danger" @click="removeKB(row)" class="ml-2">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="createDialogVisible" title="知识库">
      <el-form :model="form">
        <el-form-item label="名称">
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="form.description" type="textarea" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="createDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="save">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="docDialogVisible" title="文档列表">
      <el-table :data="documents">
        <el-table-column prop="filename" label="文件名" />
        <el-table-column prop="status" label="状态" />
      </el-table>
    </el-dialog>

    <el-dialog v-model="aclDialogVisible" title="ACL 权限">
      <el-table :data="acls" class="mb-4">
        <el-table-column prop="subjectType" label="主体类型" />
        <el-table-column prop="subjectId" label="主体 ID" />
        <el-table-column prop="permission" label="权限" />
      </el-table>
      <el-form :model="aclForm" inline>
        <el-form-item label="类型">
          <el-select v-model="aclForm.subjectType" placeholder="选择类型">
            <el-option label="用户" value="user" />
            <el-option label="空间" value="workspace" />
            <el-option label="部门" value="department" />
            <el-option label="角色" value="role" />
          </el-select>
        </el-form-item>
        <el-form-item label="ID">
          <el-input v-model="aclForm.subjectId" />
        </el-form-item>
        <el-form-item label="权限">
          <el-select v-model="aclForm.permission" placeholder="选择权限">
            <el-option label="读" value="read" />
            <el-option label="写" value="write" />
            <el-option label="管理" value="admin" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="aclDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="addACL">添加</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { listKBs, createKB, deleteKB, listDocuments, setACL, type KB, type KBACL, type Document } from '../api/kb'
import KBUpload from '../components/KBUpload.vue'

const kbs = ref<KB[]>([])
const documents = ref<Document[]>([])
const acls = ref<KBACL[]>([])
const createDialogVisible = ref(false)
const docDialogVisible = ref(false)
const aclDialogVisible = ref(false)
const form = reactive<Partial<KB>>({ name: '', description: '' })
const aclForm = reactive<KBACL>({ subjectType: 'user', subjectId: '', permission: 'read' })
let selectedKB: KB | null = null

async function load() {
  const res = await listKBs()
  kbs.value = res.data as KB[]
}

function openCreateDialog() {
  form.name = ''
  form.description = ''
  createDialogVisible.value = true
}

async function save() {
  try {
    await createKB({ ...form, ownerType: 'user', workspaceId: 1 })
    ElMessage.success('创建成功')
    createDialogVisible.value = false
    await load()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.message || '创建失败')
  }
}

async function removeKB(row: KB) {
  try {
    await deleteKB(row.id)
    ElMessage.success('删除成功')
    await load()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.message || '删除失败')
  }
}

async function openDocuments(row: KB) {
  selectedKB = row
  await loadDocuments(row)
  docDialogVisible.value = true
}

async function loadDocuments(row: KB) {
  const res = await listDocuments(row.id)
  documents.value = res.data as Document[]
}

function openACLDialog(row: KB) {
  selectedKB = row
  acls.value = []
  aclForm.subjectType = 'user'
  aclForm.subjectId = ''
  aclForm.permission = 'read'
  aclDialogVisible.value = true
}

async function addACL() {
  if (!selectedKB) return
  try {
    await setACL(selectedKB.id, [...acls.value, { ...aclForm }])
    ElMessage.success('添加成功')
    acls.value.push({ ...aclForm })
  } catch (e: any) {
    ElMessage.error(e.response?.data?.message || '添加失败')
  }
}

onMounted(load)
</script>
