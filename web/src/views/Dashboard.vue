<template>
  <div>
    <el-row :gutter="20">
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-item">
            <div class="stat-value">{{ stats.totalDevices }}</div>
            <div class="stat-label">总设备数</div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-item">
            <div class="stat-value online">{{ stats.onlineDevices }}</div>
            <div class="stat-label">在线设备</div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-item">
            <div class="stat-value offline">{{ stats.offlineDevices }}</div>
            <div class="stat-label">离线设备</div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-item">
            <div class="stat-value">{{ stats.todayMessages }}</div>
            <div class="stat-label">今日消息</div>
          </div>
        </el-card>
      </el-col>
    </el-row>
    
    <el-row :gutter="20" style="margin-top: 20px;">
      <el-col :span="12">
        <el-card>
          <template #header>
            <span>最近设备活动</span>
          </template>
          <el-table :data="recentDevices" max-height="300">
            <el-table-column prop="id" label="设备ID" width="120" />
            <el-table-column prop="name" label="设备名称" />
            <el-table-column prop="status" label="状态" width="80">
              <template #default="{ row }">
                <el-tag :type="row.status === 'online' ? 'success' : 'danger'" size="small">
                  {{ row.status === 'online' ? '在线' : '离线' }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="lastSeen" label="最后上线" width="120">
              <template #default="{ row }">
                {{ formatTime(row.lastSeen) }}
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>
      
      <el-col :span="12">
        <el-card>
          <template #header>
            <span>最近操作日志</span>
          </template>
          <el-table :data="recentAuditLogs" max-height="300">
            <el-table-column prop="username" label="用户" width="100" />
            <el-table-column prop="action" label="操作" width="120" />
            <el-table-column prop="resource" label="资源" width="80" />
            <el-table-column prop="timestamp" label="时间" width="120">
              <template #default="{ row }">
                {{ formatTime(row.timestamp) }}
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import api from '@/utils/api'
import dayjs from 'dayjs'

const stats = ref({
  totalDevices: 0,
  onlineDevices: 0,
  offlineDevices: 0,
  todayMessages: 0
})

const recentDevices = ref([])
const recentAuditLogs = ref([])

const formatTime = (time) => {
  return time ? dayjs(time).format('MM-DD HH:mm') : '-'
}

const loadStats = async () => {
  try {
    const response = await api.get('/admin/stats')
    stats.value = response.data
  } catch (error) {
    console.error('Load stats error:', error)
  }
}

const loadRecentDevices = async () => {
  try {
    const response = await api.get('/admin/devices', {
      params: { page: 0, size: 10 }
    })
    recentDevices.value = response.data.devices || []
  } catch (error) {
    console.error('Load recent devices error:', error)
  }
}

const loadRecentAuditLogs = async () => {
  try {
    const response = await api.get('/admin/audit', {
      params: { page: 0, size: 10 }
    })
    recentAuditLogs.value = response.data.logs || []
  } catch (error) {
    console.error('Load recent audit logs error:', error)
  }
}

onMounted(() => {
  loadStats()
  loadRecentDevices()
  loadRecentAuditLogs()
})
</script>

<style scoped>
.stat-card {
  text-align: center;
}

.stat-item {
  padding: 20px;
}

.stat-value {
  font-size: 32px;
  font-weight: bold;
  color: #303133;
}

.stat-value.online {
  color: #67c23a;
}

.stat-value.offline {
  color: #f56c6c;
}

.stat-label {
  font-size: 14px;
  color: #909399;
  margin-top: 8px;
}
</style> 