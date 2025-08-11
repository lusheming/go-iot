<template>
  <div>
    <el-card>
      <template #header>
        <div class="card-header">
          <span>用户管理</span>
          <el-button type="primary" @click="showAddDialog = true">
            <el-icon><plus /></el-icon>
            添加用户
          </el-button>
        </div>
      </template>
      
      <el-table :data="users" :loading="loading" stripe>
        <el-table-column prop="username" label="用户名" width="150" />
        <el-table-column prop="email" label="邮箱" />
        <el-table-column prop="roles" label="角色" width="200">
          <template #default="{ row }">
            <el-tag v-for="role in row.roles" :key="role" size="small" style="margin-right: 5px;">
              {{ getRoleText(role) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="tenantId" label="租户ID" width="150" />
        <el-table-column prop="isActive" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.isActive ? 'success' : 'danger'">
              {{ row.isActive ? '活跃' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="createdAt" label="创建时间" width="180">
          <template #default="{ row }">
            {{ formatTime(row.createdAt) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200">
          <template #default="{ row }">
            <el-button size="small" type="primary" @click="editUser(row)">编辑</el-button>
            <el-button 
              size="small" 
              :type="row.isActive ? 'warning' : 'success'"
              @click="toggleUserStatus(row)"
            >
              {{ row.isActive ? '禁用' : '启用' }}
            </el-button>
            <el-button size="small" type="danger" @click="deleteUser(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
    
    <!-- 添加/编辑用户对话框 -->
    <el-dialog
      v-model="showAddDialog"
      :title="editingUser ? '编辑用户' : '添加用户'"
      width="500px"
    >
      <el-form
        ref="userForm"
        :model="userFormData"
        :rules="userRules"
        label-width="100px"
      >
        <el-form-item label="用户名" prop="username">
          <el-input v-model="userFormData.username" :disabled="!!editingUser" />
        </el-form-item>
        <el-form-item label="邮箱" prop="email">
          <el-input v-model="userFormData.email" />
        </el-form-item>
        <el-form-item v-if="!editingUser" label="密码" prop="password">
          <el-input v-model="userFormData.password" type="password" />
        </el-form-item>
        <el-form-item label="角色" prop="roles">
          <el-select v-model="userFormData.roles" multiple placeholder="选择角色">
            <el-option label="系统管理员" value="admin" />
            <el-option label="租户管理员" value="tenant" />
            <el-option label="操作员" value="operator" />
            <el-option label="只读用户" value="viewer" />
          </el-select>
        </el-form-item>
        <el-form-item label="租户ID" prop="tenantId">
          <el-input v-model="userFormData.tenantId" />
        </el-form-item>
        <el-form-item label="状态">
          <el-switch v-model="userFormData.isActive" />
        </el-form-item>
      </el-form>
      
      <template #footer>
        <el-button @click="showAddDialog = false">取消</el-button>
        <el-button type="primary" @click="saveUser">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '@/utils/api'
import dayjs from 'dayjs'

const loading = ref(false)
const users = ref([])
const showAddDialog = ref(false)
const editingUser = ref(null)
const userForm = ref()

const userFormData = reactive({
  username: '',
  email: '',
  password: '',
  roles: [],
  tenantId: '',
  isActive: true
})

const userRules = {
  username: [{ required: true, message: '请输入用户名', trigger: 'blur' }],
  email: [
    { required: true, message: '请输入邮箱', trigger: 'blur' },
    { type: 'email', message: '请输入正确的邮箱格式', trigger: 'blur' }
  ],
  password: [{ required: true, message: '请输入密码', trigger: 'blur' }],
  roles: [{ required: true, message: '请选择角色', trigger: 'change' }],
  tenantId: [{ required: true, message: '请输入租户ID', trigger: 'blur' }]
}

const formatTime = (time) => {
  return time ? dayjs(time).format('YYYY-MM-DD HH:mm:ss') : '-'
}

const getRoleText = (role) => {
  const roleMap = {
    admin: '系统管理员',
    tenant: '租户管理员',
    operator: '操作员',
    viewer: '只读用户'
  }
  return roleMap[role] || role
}

const loadUsers = async () => {
  loading.value = true
  try {
    const response = await api.get('/admin/users')
    users.value = response.data.users || []
  } catch (error) {
    console.error('Load users error:', error)
  } finally {
    loading.value = false
  }
}

const editUser = (user) => {
  editingUser.value = user
  Object.assign(userFormData, {
    username: user.username,
    email: user.email,
    password: '',
    roles: [...user.roles],
    tenantId: user.tenantId,
    isActive: user.isActive
  })
  showAddDialog.value = true
}

const toggleUserStatus = async (user) => {
  try {
    await api.patch(`/admin/users/${user.id}`, {
      isActive: !user.isActive
    })
    ElMessage.success(`用户已${user.isActive ? '禁用' : '启用'}`)
    loadUsers()
  } catch (error) {
    console.error('Toggle user status error:', error)
  }
}

const deleteUser = async (user) => {
  try {
    await ElMessageBox.confirm(`确定要删除用户 ${user.username} 吗？`, '确认删除', {
      type: 'warning'
    })
    
    await api.delete(`/admin/users/${user.id}`)
    ElMessage.success('删除成功')
    loadUsers()
  } catch (error) {
    if (error !== 'cancel') {
      console.error('Delete user error:', error)
    }
  }
}

const saveUser = async () => {
  try {
    await userForm.value.validate()
    
    if (editingUser.value) {
      await api.put(`/admin/users/${editingUser.value.id}`, userFormData)
      ElMessage.success('更新成功')
    } else {
      await api.post('/admin/users', userFormData)
      ElMessage.success('创建成功')
    }
    
    showAddDialog.value = false
    resetForm()
    loadUsers()
  } catch (error) {
    console.error('Save user error:', error)
  }
}

const resetForm = () => {
  editingUser.value = null
  Object.assign(userFormData, {
    username: '',
    email: '',
    password: '',
    roles: [],
    tenantId: '',
    isActive: true
  })
}

onMounted(() => {
  loadUsers()
})
</script>

<style scoped>
/* 样式复用全局样式 */
</style> 