<template>
  <div>
    <el-card>
      <template #header>
        <span>命令下发</span>
      </template>
      
      <el-form :model="commandForm" :rules="commandRules" ref="commandFormRef" label-width="100px">
        <el-form-item label="设备ID" prop="deviceId">
          <el-input v-model="commandForm.deviceId" placeholder="请输入设备ID" />
        </el-form-item>
        <el-form-item label="命令内容" prop="payload">
          <el-input
            v-model="commandForm.payload"
            type="textarea"
            :rows="8"
            placeholder="请输入命令内容(JSON格式)"
            class="json-editor"
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="sendCommand" :loading="sending">
            <el-icon><promotion /></el-icon>
            发送命令
          </el-button>
          <el-button @click="resetForm">重置</el-button>
        </el-form-item>
      </el-form>
      
      <el-divider>命令模板</el-divider>
      
      <el-row :gutter="20">
        <el-col :span="8" v-for="template in commandTemplates" :key="template.name">
          <el-card class="template-card" @click="useTemplate(template)">
            <div class="template-name">{{ template.name }}</div>
            <div class="template-desc">{{ template.description }}</div>
            <pre class="template-payload">{{ JSON.stringify(template.payload, null, 2) }}</pre>
          </el-card>
        </el-col>
      </el-row>
    </el-card>
    
    <el-card style="margin-top: 20px;">
      <template #header>
        <span>命令历史</span>
      </template>
      
      <el-table :data="commandHistory" :loading="loading">
        <el-table-column prop="deviceId" label="设备ID" width="150" />
        <el-table-column prop="payload" label="命令内容" show-overflow-tooltip>
          <template #default="{ row }">
            <pre class="command-payload">{{ row.payload }}</pre>
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)">
              {{ getStatusText(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="timestamp" label="发送时间" width="180">
          <template #default="{ row }">
            {{ formatTime(row.timestamp) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="120">
          <template #default="{ row }">
            <el-button size="small" @click="resendCommand(row)">重发</el-button>
          </template>
        </el-table-column>
      </el-table>
      
      <div class="pagination">
        <el-pagination
          v-model:current-page="pagination.page"
          v-model:page-size="pagination.size"
          :total="pagination.total"
          :page-sizes="[10, 20, 50]"
          layout="total, sizes, prev, pager, next"
          @size-change="loadCommandHistory"
          @current-change="loadCommandHistory"
        />
      </div>
    </el-card>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import api from '@/utils/api'
import dayjs from 'dayjs'

const commandFormRef = ref()
const sending = ref(false)
const loading = ref(false)

const commandForm = reactive({
  deviceId: '',
  payload: ''
})

const commandRules = {
  deviceId: [{ required: true, message: '请输入设备ID', trigger: 'blur' }],
  payload: [{ required: true, message: '请输入命令内容', trigger: 'blur' }]
}

const pagination = reactive({
  page: 1,
  size: 20,
  total: 0
})

const commandHistory = ref([])

const commandTemplates = [
  {
    name: '开关控制',
    description: '设备开关命令',
    payload: {
      action: 'switch',
      params: {
        state: 'on'
      }
    }
  },
  {
    name: '设置温度',
    description: '温控设备温度设置',
    payload: {
      action: 'setTemperature',
      params: {
        temperature: 25,
        unit: 'celsius'
      }
    }
  },
  {
    name: '获取状态',
    description: '查询设备当前状态',
    payload: {
      action: 'getStatus',
      params: {}
    }
  },
  {
    name: '重启设备',
    description: '远程重启设备',
    payload: {
      action: 'reboot',
      params: {
        delay: 5
      }
    }
  },
  {
    name: '固件升级',
    description: '设备固件升级',
    payload: {
      action: 'upgrade',
      params: {
        version: '1.2.0',
        url: 'https://firmware.example.com/v1.2.0.bin'
      }
    }
  },
  {
    name: '配置更新',
    description: '更新设备配置',
    payload: {
      action: 'updateConfig',
      params: {
        config: {
          reportInterval: 60,
          threshold: 80
        }
      }
    }
  }
]

const formatTime = (time) => {
  return time ? dayjs(time).format('YYYY-MM-DD HH:mm:ss') : '-'
}

const getStatusType = (status) => {
  switch (status) {
    case 'success': return 'success'
    case 'failed': return 'danger'
    case 'pending': return 'warning'
    default: return 'info'
  }
}

const getStatusText = (status) => {
  switch (status) {
    case 'success': return '成功'
    case 'failed': return '失败'
    case 'pending': return '等待'
    default: return '未知'
  }
}

const useTemplate = (template) => {
  commandForm.payload = JSON.stringify(template.payload, null, 2)
}

const sendCommand = async () => {
  try {
    await commandFormRef.value.validate()
    
    // 验证 JSON 格式
    try {
      JSON.parse(commandForm.payload)
    } catch {
      ElMessage.error('命令内容不是有效的JSON格式')
      return
    }
    
    sending.value = true
    
    await api.post('/admin/command', {
      deviceId: commandForm.deviceId,
      payload: commandForm.payload
    })
    
    ElMessage.success('命令发送成功')
    loadCommandHistory()
  } catch (error) {
    console.error('Send command error:', error)
  } finally {
    sending.value = false
  }
}

const resendCommand = async (command) => {
  commandForm.deviceId = command.deviceId
  commandForm.payload = command.payload
  await sendCommand()
}

const resetForm = () => {
  commandForm.deviceId = ''
  commandForm.payload = ''
}

const loadCommandHistory = async () => {
  loading.value = true
  try {
    const response = await api.get('/admin/commands', {
      params: {
        page: pagination.page - 1,
        size: pagination.size
      }
    })
    commandHistory.value = response.data.commands || []
    pagination.total = response.data.total || 0
  } catch (error) {
    console.error('Load command history error:', error)
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  loadCommandHistory()
})
</script>

<style scoped>
.template-card {
  cursor: pointer;
  transition: all 0.3s;
  margin-bottom: 20px;
}

.template-card:hover {
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
}

.template-name {
  font-weight: bold;
  margin-bottom: 8px;
}

.template-desc {
  color: #909399;
  font-size: 12px;
  margin-bottom: 8px;
}

.template-payload {
  font-size: 11px;
  color: #606266;
  background-color: #f5f5f5;
  padding: 8px;
  border-radius: 4px;
  margin: 0;
  max-height: 100px;
  overflow: auto;
}

.command-payload {
  font-size: 12px;
  margin: 0;
  white-space: pre-wrap;
}

.pagination {
  margin-top: 20px;
  text-align: right;
}
</style> 