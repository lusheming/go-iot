<template>
  <div>
    <el-card>
      <template #header>
        <div class="card-header">
          <span>设备影子管理</span>
        </div>
      </template>
      
      <div class="search-bar">
        <el-form :model="searchForm" inline>
          <el-form-item label="设备ID">
            <el-input v-model="searchForm.deviceId" placeholder="输入设备ID查询" clearable />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="searchShadow">
              <el-icon><search /></el-icon>
              查询影子
            </el-button>
          </el-form-item>
        </el-form>
      </div>
      
      <div v-if="shadowData" class="shadow-content">
        <el-row :gutter="20">
          <el-col :span="12">
            <el-card>
              <template #header>
                <div class="card-header">
                  <span>Reported (设备上报)</span>
                  <el-tag>版本: {{ shadowData.version }}</el-tag>
                </div>
              </template>
              <el-input
                v-model="reportedJson"
                type="textarea"
                :rows="15"
                readonly
                class="json-editor"
              />
            </el-card>
          </el-col>
          
          <el-col :span="12">
            <el-card>
              <template #header>
                <div class="card-header">
                  <span>Desired (期望状态)</span>
                  <el-button type="primary" size="small" @click="updateDesired">
                    更新 Desired
                  </el-button>
                </div>
              </template>
              <el-input
                v-model="desiredJson"
                type="textarea"
                :rows="15"
                class="json-editor"
                placeholder="输入期望状态的 JSON"
              />
            </el-card>
          </el-col>
        </el-row>
        
        <el-card style="margin-top: 20px;">
          <template #header>
            <span>Delta (差异)</span>
          </template>
          <el-input
            v-model="deltaJson"
            type="textarea"
            :rows="8"
            readonly
            class="json-editor"
          />
        </el-card>
        
        <div class="shadow-meta">
          <p><strong>设备ID:</strong> {{ shadowData.deviceId }}</p>
          <p><strong>最后更新:</strong> {{ formatTime(shadowData.updatedAt) }}</p>
          <p><strong>版本:</strong> {{ shadowData.version }}</p>
        </div>
      </div>
      
      <div v-else class="empty-state">
        <el-empty description="请输入设备ID查询影子信息" />
      </div>
    </el-card>
  </div>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { ElMessage } from 'element-plus'
import api from '@/utils/api'
import dayjs from 'dayjs'

const searchForm = ref({
  deviceId: ''
})

const shadowData = ref(null)

const reportedJson = computed(() => {
  return shadowData.value?.reported ? JSON.stringify(shadowData.value.reported, null, 2) : ''
})

const desiredJson = ref('')

const deltaJson = computed(() => {
  if (!shadowData.value?.reported || !shadowData.value?.desired) return ''
  
  // 简单的 delta 计算
  const delta = {}
  const reported = shadowData.value.reported
  const desired = shadowData.value.desired
  
  Object.keys(desired).forEach(key => {
    if (JSON.stringify(reported[key]) !== JSON.stringify(desired[key])) {
      delta[key] = {
        reported: reported[key],
        desired: desired[key]
      }
    }
  })
  
  return JSON.stringify(delta, null, 2)
})

const formatTime = (time) => {
  return time ? dayjs(time).format('YYYY-MM-DD HH:mm:ss') : '-'
}

const searchShadow = async () => {
  if (!searchForm.value.deviceId) {
    ElMessage.warning('请输入设备ID')
    return
  }
  
  try {
    const response = await api.get('/admin/shadow', {
      params: { deviceId: searchForm.value.deviceId }
    })
    shadowData.value = response.data
    desiredJson.value = shadowData.value.desired ? JSON.stringify(shadowData.value.desired, null, 2) : ''
  } catch (error) {
    shadowData.value = null
    console.error('Search shadow error:', error)
  }
}

const updateDesired = async () => {
  if (!shadowData.value?.deviceId) {
    ElMessage.warning('请先查询设备影子')
    return
  }
  
  try {
    const desired = JSON.parse(desiredJson.value || '{}')
    await api.patch('/admin/shadow/desired', {
      deviceId: shadowData.value.deviceId,
      desired
    })
    ElMessage.success('Desired 状态更新成功')
    // 重新查询影子数据
    await searchShadow()
  } catch (error) {
    if (error.name === 'SyntaxError') {
      ElMessage.error('JSON 格式错误')
    } else {
      console.error('Update desired error:', error)
    }
  }
}

// 监听 shadowData 变化，更新 desiredJson
watch(shadowData, (newData) => {
  if (newData?.desired) {
    desiredJson.value = JSON.stringify(newData.desired, null, 2)
  } else {
    desiredJson.value = ''
  }
})
</script>

<style scoped>
.search-bar {
  margin-bottom: 20px;
}

.shadow-content {
  margin-top: 20px;
}

.shadow-meta {
  margin-top: 20px;
  padding: 15px;
  background-color: #f5f5f5;
  border-radius: 4px;
}

.shadow-meta p {
  margin: 5px 0;
}

.empty-state {
  text-align: center;
  padding: 40px;
}
</style> 