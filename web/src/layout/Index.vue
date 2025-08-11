<template>
  <el-container class="layout-container">
    <el-header class="header">
      <div class="header-left">
        <h2>IoT 管理平台</h2>
      </div>
      <div class="header-right">
        <el-dropdown v-if="authStore.user?.tenants?.length > 1">
          <span class="tenant-switch">
            {{ currentTenantName }} <el-icon><arrow-down /></el-icon>
          </span>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item 
                v-for="tenant in authStore.user.tenants" 
                :key="tenant.id"
                @click="switchTenant(tenant.id)"
              >
                {{ tenant.name }}
              </el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
        
        <el-dropdown>
          <span class="user-dropdown">
            {{ authStore.user?.username }} <el-icon><arrow-down /></el-icon>
          </span>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item @click="logout">退出登录</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </div>
    </el-header>
    
    <el-container>
      <el-aside width="200px" class="sidebar">
        <el-menu
          :default-active="$route.path"
          class="sidebar-menu"
          router
        >
          <el-menu-item index="/dashboard">
            <el-icon><platform /></el-icon>
            <span>仪表盘</span>
          </el-menu-item>
          <el-menu-item index="/devices">
            <el-icon><monitor /></el-icon>
            <span>设备管理</span>
          </el-menu-item>
          <el-menu-item index="/shadows">
            <el-icon><view /></el-icon>
            <span>设备影子</span>
          </el-menu-item>
          <el-menu-item index="/commands">
            <el-icon><promotion /></el-icon>
            <span>命令下发</span>
          </el-menu-item>
          <el-menu-item v-if="authStore.hasRole(['admin'])" index="/users">
            <el-icon><user /></el-icon>
            <span>用户管理</span>
          </el-menu-item>
          <el-menu-item v-if="authStore.hasRole(['admin'])" index="/tenants">
            <el-icon><office-building /></el-icon>
            <span>租户管理</span>
          </el-menu-item>
          <el-menu-item index="/audit">
            <el-icon><document /></el-icon>
            <span>审计日志</span>
          </el-menu-item>
        </el-menu>
      </el-aside>
      
      <el-main class="main-content">
        <router-view />
      </el-main>
    </el-container>
  </el-container>
</template>

<script setup>
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const authStore = useAuthStore()

const currentTenantName = computed(() => {
  const tenant = authStore.user?.tenants?.find(t => t.id === authStore.tenantId)
  return tenant?.name || '当前租户'
})

const switchTenant = (tenantId) => {
  authStore.switchTenant(tenantId)
  location.reload() // 切换租户后刷新页面
}

const logout = () => {
  authStore.logout()
  router.push('/login')
}
</script>

<style scoped>
.header {
  background-color: #545c64;
  color: white;
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0 20px;
}

.header-left h2 {
  margin: 0;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 20px;
}

.tenant-switch,
.user-dropdown {
  cursor: pointer;
  padding: 5px 10px;
  border-radius: 4px;
}

.tenant-switch:hover,
.user-dropdown:hover {
  background-color: rgba(255, 255, 255, 0.1);
}

.sidebar {
  background-color: #304156;
}

.sidebar-menu {
  border: none;
  background-color: #304156;
}

.sidebar-menu .el-menu-item {
  color: #bfcbd9;
}

.sidebar-menu .el-menu-item:hover {
  background-color: #263445;
}

.sidebar-menu .el-menu-item.is-active {
  background-color: #409eff;
  color: white;
}
</style> 