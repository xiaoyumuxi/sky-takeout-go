<template>
  <div class="app-wrapper">
    <!-- 侧边栏 -->
    <aside class="sidebar">
      <div class="logo">苍穹外卖</div>
      <el-menu
        :default-active="activeMenu"
        background-color="#343744"
        text-color="#bfcbd9"
        active-text-color="#ffc200"
        router
      >
        <template v-for="item in menuRoutes" :key="item.path">
          <el-menu-item :index="'/' + item.path">
            <el-icon v-if="item.meta?.icon"><component :is="item.meta.icon" /></el-icon>
            <span>{{ item.meta?.title }}</span>
          </el-menu-item>
        </template>
      </el-menu>
    </aside>

    <!-- 主区域 -->
    <div class="main-container">
      <header class="navbar">
        <div class="shop-status">
          <span class="status-tag" :class="shopStatus === 1 ? 'open' : 'closed'">
            {{ shopStatus === 1 ? '营业中' : '打烊中' }}
          </span>
          <el-button link class="status-btn" @click="statusDialog = true">设置</el-button>
        </div>
        <div class="right">
          <el-dropdown @command="onCommand">
            <span class="user">
              {{ userStore.name || userStore.username }}
              <el-icon><ArrowDown /></el-icon>
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="password">修改密码</el-dropdown-item>
                <el-dropdown-item command="logout" divided>退出登录</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </header>

      <main class="app-main">
        <router-view v-slot="{ Component }">
          <keep-alive>
            <component :is="Component" />
          </keep-alive>
        </router-view>
      </main>
    </div>

    <!-- 营业状态设置弹窗 -->
    <el-dialog v-model="statusDialog" title="营业状态设置" width="420px">
      <el-radio-group v-model="pendingStatus">
        <div class="status-option">
          <el-radio :value="1">营业中</el-radio>
          <p>当前餐厅处于营业状态，自动接收任何订单，可点击打烊进入店铺打烊状态。</p>
        </div>
        <div class="status-option">
          <el-radio :value="0">打烊中</el-radio>
          <p>当前餐厅处于打烊状态，仅接受营业时间内的预定订单，可点击营业中手动恢复营业状态。</p>
        </div>
      </el-radio-group>
      <template #footer>
        <el-button @click="statusDialog = false">取消</el-button>
        <el-button type="primary" @click="confirmStatus">确定</el-button>
      </template>
    </el-dialog>

    <!-- 修改密码弹窗 -->
    <ChangePassword v-model="pwdDialog" />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useUserStore } from '@/stores/user'
import { logout } from '@/api/employee'
import { getShopStatus, setShopStatus } from '@/api/shop'
import ChangePassword from './ChangePassword.vue'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

// 取根布局下非隐藏的子路由作为菜单项。
const menuRoutes = computed(() => {
  const root = router.options.routes.find((r) => r.path === '/')
  return (root?.children || []).filter((c) => !c.meta?.hidden)
})

const activeMenu = computed(() => {
  const path = route.path
  // 子页面（如 /dish/add）高亮父菜单。
  const seg = path.split('/')[1]
  return '/' + (seg || 'dashboard')
})

const shopStatus = ref(1)
const statusDialog = ref(false)
const pendingStatus = ref(1)
const pwdDialog = ref(false)

watch(statusDialog, (v) => {
  if (v) pendingStatus.value = shopStatus.value
})

async function loadStatus() {
  const res = await getShopStatus()
  shopStatus.value = res.data
}

async function confirmStatus() {
  await setShopStatus(pendingStatus.value)
  shopStatus.value = pendingStatus.value
  statusDialog.value = false
  ElMessage.success('设置成功')
}

async function onCommand(command: string) {
  if (command === 'logout') {
    await ElMessageBox.confirm('确定退出登录吗？', '提示', { type: 'warning' })
    try {
      await logout()
    } finally {
      userStore.reset()
      router.push('/login')
    }
  } else if (command === 'password') {
    pwdDialog.value = true
  }
}

onMounted(loadStatus)
</script>

<style scoped lang="scss">
@use '@/styles/variables' as *;

.app-wrapper {
  display: flex;
  height: 100%;
}

.sidebar {
  width: $sidebar-width;
  background: $sidebar-bg;
  display: flex;
  flex-direction: column;

  .logo {
    height: $navbar-height;
    line-height: $navbar-height;
    text-align: center;
    background: $navbar-bg;
    color: $text-main;
    font-size: 20px;
    font-weight: 700;
    letter-spacing: 2px;
  }

  :deep(.el-menu) {
    border-right: none;
    flex: 1;
  }
}

.main-container {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.navbar {
  height: $navbar-height;
  background: $navbar-bg;
  display: flex;
  align-items: center;
  padding: 0 20px;

  .shop-status {
    display: flex;
    align-items: center;
    gap: 8px;

    .status-tag {
      padding: 2px 8px;
      border-radius: 4px;
      color: #fff;
      font-size: 13px;
      &.open {
        background: $red;
      }
      &.closed {
        background: #6a6a6a;
      }
    }
    .status-btn {
      color: $text-main;
    }
  }

  .right {
    margin-left: auto;

    .user {
      display: flex;
      align-items: center;
      gap: 4px;
      cursor: pointer;
      color: $text-main;
      outline: none;
    }
  }
}

.app-main {
  flex: 1;
  overflow: auto;
  background: $page-bg;
}

.status-option {
  margin-bottom: 16px;
  p {
    margin: 4px 0 0 24px;
    color: #999;
    font-size: 12px;
    line-height: 1.5;
  }
}
</style>
