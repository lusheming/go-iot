<template>
  <div>
    <el-card>
      <template #header>
        <span>审计日志</span>
      </template>
      
      <div class="search-bar">
        <el-form :model="searchForm" inline>
          <el-form-item label="用户">
            <el-input v-model="searchForm.username" placeholder="用户名" clearable />
          </el-form-item>
          <el-form-item label="操作">
            <el-select v-model="searchForm.action" placeholder="选择操作" clearable>
              <el-option label="用户登录" value="user.login" />
              <el-option label="设备创建" value="device.create" />
              <el-option label="设备更新" value="device.update" />
              <el-option label="设备删除" value="device.delete" />
              <el-option label="影子更新" value="shadow.update_desired" />
              <el-option label="命令发送" value="command.send" />
            </el-select>
          </el-form-item>
          <el-form-item label="资源">
            <el-select v-model="searchForm.resource" placeholder="选择资源" clearable>
              <el-option label="用户" value="user" />
              <el-option label="设备" value="device" />
              <el-option label="影子" value="shadow" />
              <el-option label="命令" value="command" />
            </el-select>
          </el-form-item>
          <el-form-item label="时间范围">
            <el-date-picker
              v-model="dateRange"
              type="datetimerange"
              range-separator="至"
              start-placeholder="开始时间"
              end-placeholder="结束时间"
              format="YYYY-MM-DD HH:mm:ss"
              value-format="YYYY-MM-DD HH:mm:ss"
            />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="loadAuditLogs">
              <el-icon><search /></el-icon>
              搜索
            </el-button>
            <el-button @click="resetSearch">重置</el-button>
            <el-button @click="exportLogs">
              <el-icon><download /></el-icon>
              导出
            </el-button>
          </el-form-item>
        </el-form>
      </div>
      
      <el-table :data="auditLogs" :loading="loading" stripe>
        <el-table-column type="expand">
          <template #default="{ row }">
            <div class="expand-content">
              <p><strong>用户ID:</strong> {{ row.userId }}</p>
              <p><strong>租户ID:</strong> {{ row.tenantId }}</p>
              <p><strong>IP地址:</strong> {{ row.ip || '-' }}</p>
              <p><strong>用户代理:</strong> {{ row.userAgent || '-' }}</p>
              <p><strong>详细信息:</strong></p>
              <pre class="details-json">{{ JSON.stringify(row.details, null, 2) }}</pre>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="username" label="用户" width="120" />
        <el-table-column prop="action" label="操作" width="150">
          <template #default="{ row }">
            <el-tag :type="getActionType(row.action)" size="small">
              {{ getActionText(row.action) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="resource" label="资源" width="100">
          <template #default="{ row }">
            <el-tag type="info" size="small">{{ row.resource }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="timestamp" label="时间" width="180">
          <template #default="{ row }">
            {{ formatTime(row.timestamp) }}
          </template>
        </el-table-column>
        <el-table-column prop="ip" label="IP地址" width="120" />
        <el-table-column label="详情" width="100">
          <template #default="{ row }">
            <el-button size="small" type="text" @click="showDetails(row)">查看</el-button>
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
          @size-change="loadAuditLogs"
          @current-change="loadAuditLogs"
        />
      </div>
    </el-card>
    
    <!-- 详情对话框 -->
    <el-dialog v-model="showDetailDialog" title="审计日志详情" width="600px">
      <div v-if="selectedLog">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="日志ID">{{ selectedLog.id }}</el-descriptions-item>
          <el-descriptions-item label="用户ID">{{ selectedLog.userId }}</el-descriptions-item>
          <el-descriptions-item label="用户名">{{ selectedLog.username }}</el-descriptions-item>
          <el-descriptions-item label="租户ID">{{ selectedLog.tenantId }}</el-descriptions-item>
          <el-descriptions-item label="操作">{{ selectedLog.action }}</el-descriptions-item>
          <el-descriptions-item label="资源">{{ selectedLog.resource }}</el-descriptions-item>
          <el-descriptions-item label="IP地址">{{ selectedLog.ip || '-' }}</el-descriptions-item>
          <el-descriptions-item label="时间">{{ formatTime(selectedLog.timestamp) }}</el-descriptions-item>
          <el-descriptions-item label="用户代理" :span="2">
            {{ selectedLog.userAgent || '-' }}
          </el-descriptions-item>
        </el-descriptions>
        
        <div style="margin-top: 20px;">
          <h4>详细信息</h4>
          <el-input
            v-model="detailsJson"
            type="textarea"
            :rows="10"
            readonly
            class="json-editor"
          />
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import api from '@/utils/api'
import dayjs from 'dayjs'

const loading = ref(false)
const auditLogs = ref([])
const showDetailDialog = ref(false)
const selectedLog = ref(null)

const searchForm = reactive({
  username: '',
  action: '',
  resource: ''
})

const dateRange = ref([])

const pagination = reactive({
  page: 1,
  size: 20,
  total: 0
})

const detailsJson = computed(() => {
  return selectedLog.value ? JSON.stringify(selectedLog.value.details, null, 2) : ''
})

const formatTime = (time) => {
  return time ? dayjs(time).format('YYYY-MM-DD HH:mm:ss') : '-'
}

const getActionType = (action) => {
  if (action.includes('login')) return 'success'
  if (action.includes('delete')) return 'danger'
  if (action.includes('create')) return 'primary'
  if (action.includes('update')) return 'warning'
  return 'info'
}

const getActionText = (action) => {
  const actionMap = {
    'user.login': '用户登录',
    'device.create': '设备创建',
    'device.update': '设备更新',
    'device.delete': '设备删除',
    'shadow.update_desired': '影子更新',
    'command.send': '命令发送'
  }
  return actionMap[action] || action
}

const loadAuditLogs = async () => {
  loading.value = true
  try {
    const params = {
      page: pagination.page - 1,
      size: pagination.size
    }
    
    if (searchForm.username) params.username = searchForm.username
    if (searchForm.action) params.action = searchForm.action
    if (searchForm.resource) params.resource = searchForm.resource
    if (dateRange.value && dateRange.value.length === 2) {
      params.startTime = dateRange.value[0]
      params.endTime = dateRange.value[1]
    }
    
    const response = await api.get('/admin/audit', { params })
    auditLogs.value = response.data.logs || []
    pagination.total = response.data.total || 0
  } catch (error) {
    console.error('Load audit logs error:', error)
  } finally {
    loading.value = false
  }
}

const resetSearch = () => {
  Object.assign(searchForm, {
    username: '',
    action: '',
    resource: ''
  })
  dateRange.value = []
  pagination.page = 1
  loadAuditLogs()
}

const showDetails = (log) => {
  selectedLog.value = log
  showDetailDialog.value = true
}

const exportLogs = async () => {
  try {
    const params = {
      export: true
    }
    
    if (searchForm.username) params.username = searchForm.username
    if (searchForm.action) params.action = searchForm.action
    if (searchForm.resource) params.resource = searchForm.resource
    if (dateRange.value && dateRange.value.length === 2) {
      params.startTime = dateRange.value[0]
      params.endTime = dateRange.value[1]
    }
    
    const response = await api.get('/admin/audit/export', { 
      params,
      responseType: 'blob'
    })
    
    // 创建下载链接
    const url = window.URL.createObjectURL(new Blob([response.data]))
    const link = document.createElement('a')
    link.href = url
    link.setAttribute('download', `audit_logs_${dayjs().format('YYYY-MM-DD')}.csv`)
    document.body.appendChild(link)
    link.click()
    link.remove()
    window.URL.revokeObjectURL(url)
    
    ElMessage.success('导出成功')
  } catch (error) {
    console.error('Export logs error:', error)
    ElMessage.error('导出失败')
  }
}

onMounted(() => {
  loadAuditLogs()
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

.expand-content {
  padding: 15px;
  background-color: #f9f9f9;
}

.expand-content p {
  margin: 5px 0;
}

.details-json {
  background-color: #f5f5f5;
  padding: 10px;
  border-radius: 4px;
  font-size: 12px;
  max-height: 200px;
  overflow: auto;
  margin: 10px 0 0 0;
}
</style> 