<template>
  <div>
    <el-card>
      <template #header>
        <div class="card-header">
          <span>设备管理</span>
          <el-button type="primary" @click="showAddDialog = true">
            <el-icon><plus /></el-icon>
            添加设备
          </el-button>
        </div>
      </template>
      
      <div class="search-bar">
        <el-form :model="searchForm" inline>
          <el-form-item label="设备ID">
            <el-input v-model="searchForm.deviceId" placeholder="设备ID" clearable />
          </el-form-item>
          <el-form-item label="状态">
            <el-select v-model="searchForm.status" placeholder="选择状态" clearable>
              <el-option label="在线" value="online" />
              <el-option label="离线" value="offline" />
            </el-select>
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="loadDevices">
              <el-icon><search /></el-icon>
              搜索
            </el-button>
            <el-button @click="resetSearch">重置</el-button>
          </el-form-item>
        </el-form>
      </div>
      
      <el-table :data="devices" :loading="loading" stripe>
        <el-table-column prop="id" label="设备ID" width="200" />
        <el-table-column prop="name" label="设备名称" />
        <el-table-column prop="productId" label="产品ID" />
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 'online' ? 'success' : 'danger'">
              {{ row.status === 'online' ? '在线' : '离线' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="lastSeen" label="最后上线" width="180">
          <template #default="{ row }">
            {{ formatTime(row.lastSeen) }}
          </template>
        </el-table-column>
        <el-table-column prop="createdAt" label="创建时间" width="180">
          <template #default="{ row }">
            {{ formatTime(row.createdAt) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200">
          <template #default="{ row }">
            <el-button size="small" @click="viewDevice(row)">查看</el-button>
            <el-button size="small" type="primary" @click="editDevice(row)">编辑</el-button>
            <el-button size="small" type="danger" @click="deleteDevice(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
      
      <div class="pagination">
        <el-pagination
          v-model:current-page="pagination.page"
          v-model:page-size="pagination.size"
          :total="pagination.total"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="loadDevices"
          @current-change="loadDevices"
        />
      </div>
    </el-card>
    
    <!-- 添加/编辑设备对话框 -->
    <el-dialog
      v-model="showAddDialog"
      :title="editingDevice ? '编辑设备' : '添加设备'"
      width="500px"
    >
      <el-form
        ref="deviceForm"
        :model="deviceFormData"
        :rules="deviceRules"
        label-width="100px"
      >
        <el-form-item label="设备ID" prop="id">
          <el-input v-model="deviceFormData.id" :disabled="!!editingDevice" />
        </el-form-item>
        <el-form-item label="设备名称" prop="name">
          <el-input v-model="deviceFormData.name" />
        </el-form-item>
        <el-form-item label="产品ID" prop="productId">
          <el-input v-model="deviceFormData.productId" />
        </el-form-item>
        <el-form-item label="描述" prop="description">
          <el-input v-model="deviceFormData.description" type="textarea" />
        </el-form-item>
      </el-form>
      
      <template #footer>
        <el-button @click="showAddDialog = false">取消</el-button>
        <el-button type="primary" @click="saveDevice">保存</el-button>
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
const devices = ref([])
const showAddDialog = ref(false)
const editingDevice = ref(null)
const deviceForm = ref()

const searchForm = reactive({
  deviceId: '',
  status: ''
})

const pagination = reactive({
  page: 1,
  size: 20,
  total: 0
})

const deviceFormData = reactive({
  id: '',
  name: '',
  productId: '',
  description: ''
})

const deviceRules = {
  id: [{ required: true, message: '请输入设备ID', trigger: 'blur' }],
  name: [{ required: true, message: '请输入设备名称', trigger: 'blur' }],
  productId: [{ required: true, message: '请输入产品ID', trigger: 'blur' }]
}

const formatTime = (time) => {
  return time ? dayjs(time).format('YYYY-MM-DD HH:mm:ss') : '-'
}

const loadDevices = async () => {
  loading.value = true
  try {
    const response = await api.get('/admin/devices', {
      params: {
        page: pagination.page,
        size: pagination.size,
        deviceId: searchForm.deviceId,
        status: searchForm.status
      }
    })
    devices.value = response.data.devices
    pagination.total = response.data.total
  } catch (error) {
    console.error('Load devices error:', error)
  } finally {
    loading.value = false
  }
}

const resetSearch = () => {
  Object.assign(searchForm, {
    deviceId: '',
    status: ''
  })
  pagination.page = 1
  loadDevices()
}

const viewDevice = (device) => {
  // 可以跳转到设备详情页或打开详情对话框
  console.log('View device:', device)
}

const editDevice = (device) => {
  editingDevice.value = device
  Object.assign(deviceFormData, device)
  showAddDialog.value = true
}

const deleteDevice = async (device) => {
  try {
    await ElMessageBox.confirm(`确定要删除设备 ${device.name} 吗？`, '确认删除', {
      type: 'warning'
    })
    
    await api.delete(`/admin/devices/${device.id}`)
    ElMessage.success('删除成功')
    loadDevices()
  } catch (error) {
    if (error !== 'cancel') {
      console.error('Delete device error:', error)
    }
  }
}

const saveDevice = async () => {
  try {
    await deviceForm.value.validate()
    
    if (editingDevice.value) {
      await api.put(`/admin/devices/${editingDevice.value.id}`, deviceFormData)
      ElMessage.success('更新成功')
    } else {
      await api.post('/admin/devices', deviceFormData)
      ElMessage.success('创建成功')
    }
    
    showAddDialog.value = false
    resetForm()
    loadDevices()
  } catch (error) {
    console.error('Save device error:', error)
  }
}

const resetForm = () => {
  editingDevice.value = null
  Object.assign(deviceFormData, {
    id: '',
    name: '',
    productId: '',
    description: ''
  })
}

onMounted(() => {
  loadDevices()
})
</script>

<style scoped>
.search-bar {
  margin-bottom: 20px;
}

.pagination {
  margin-top: 20px;
  text-align: right;
}
</style> 