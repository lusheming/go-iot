<template>
  <div>
    <el-card>
      <template #header>
        <div class="card-header">
          <span>租户管理</span>
          <el-button type="primary" @click="showAddDialog = true">
            <el-icon><plus /></el-icon>
            添加租户
          </el-button>
        </div>
      </template>
      
      <el-table :data="tenants" :loading="loading" stripe>
        <el-table-column prop="id" label="租户ID" width="150" />
        <el-table-column prop="name" label="租户名称" />
        <el-table-column prop="description" label="描述" />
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
            <el-button size="small" type="primary" @click="editTenant(row)">编辑</el-button>
            <el-button 
              size="small" 
              :type="row.isActive ? 'warning' : 'success'"
              @click="toggleTenantStatus(row)"
            >
              {{ row.isActive ? '禁用' : '启用' }}
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
    
    <!-- 添加/编辑租户对话框 -->
    <el-dialog
      v-model="showAddDialog"
      :title="editingTenant ? '编辑租户' : '添加租户'"
      width="500px"
    >
      <el-form
        ref="tenantForm"
        :model="tenantFormData"
        :rules="tenantRules"
        label-width="100px"
      >
        <el-form-item label="租户ID" prop="id">
          <el-input v-model="tenantFormData.id" :disabled="!!editingTenant" />
        </el-form-item>
        <el-form-item label="租户名称" prop="name">
          <el-input v-model="tenantFormData.name" />
        </el-form-item>
        <el-form-item label="描述" prop="description">
          <el-input v-model="tenantFormData.description" type="textarea" />
        </el-form-item>
        <el-form-item label="状态">
          <el-switch v-model="tenantFormData.isActive" />
        </el-form-item>
      </el-form>
      
      <template #footer>
        <el-button @click="showAddDialog = false">取消</el-button>
        <el-button type="primary" @click="saveTenant">保存</el-button>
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
const tenants = ref([])
const showAddDialog = ref(false)
const editingTenant = ref(null)
const tenantForm = ref()

const tenantFormData = reactive({
  id: '',
  name: '',
  description: '',
  isActive: true
})

const tenantRules = {
  id: [{ required: true, message: '请输入租户ID', trigger: 'blur' }],
  name: [{ required: true, message: '请输入租户名称', trigger: 'blur' }]
}

const formatTime = (time) => {
  return time ? dayjs(time).format('YYYY-MM-DD HH:mm:ss') : '-'
}

const loadTenants = async () => {
  loading.value = true
  try {
    const response = await api.get('/admin/tenants')
    tenants.value = response.data.tenants || []
  } catch (error) {
    console.error('Load tenants error:', error)
  } finally {
    loading.value = false
  }
}

const editTenant = (tenant) => {
  editingTenant.value = tenant
  Object.assign(tenantFormData, {
    id: tenant.id,
    name: tenant.name,
    description: tenant.description,
    isActive: tenant.isActive
  })
  showAddDialog.value = true
}

const toggleTenantStatus = async (tenant) => {
  try {
    await api.patch(`/admin/tenants/${tenant.id}`, {
      isActive: !tenant.isActive
    })
    ElMessage.success(`租户已${tenant.isActive ? '禁用' : '启用'}`)
    loadTenants()
  } catch (error) {
    console.error('Toggle tenant status error:', error)
  }
}

const saveTenant = async () => {
  try {
    await tenantForm.value.validate()
    
    if (editingTenant.value) {
      await api.put(`/admin/tenants/${editingTenant.value.id}`, tenantFormData)
      ElMessage.success('更新成功')
    } else {
      await api.post('/admin/tenants', tenantFormData)
      ElMessage.success('创建成功')
    }
    
    showAddDialog.value = false
    resetForm()
    loadTenants()
  } catch (error) {
    console.error('Save tenant error:', error)
  }
}

const resetForm = () => {
  editingTenant.value = null
  Object.assign(tenantFormData, {
    id: '',
    name: '',
    description: '',
    isActive: true
  })
}

onMounted(() => {
  loadTenants()
})
</script>

<style scoped>
/* 样式复用全局样式 */
</style> 