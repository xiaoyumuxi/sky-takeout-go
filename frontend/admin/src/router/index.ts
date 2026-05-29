import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import { useUserStore } from '@/stores/user'

// 路由 meta：title 用于面包屑/菜单，icon 用于菜单图标，hidden 控制是否在菜单显示。
declare module 'vue-router' {
  interface RouteMeta {
    title?: string
    icon?: string
    hidden?: boolean
    notNeedAuth?: boolean
  }
}

const routes: RouteRecordRaw[] = [
  {
    path: '/login',
    component: () => import('@/views/login/index.vue'),
    meta: { title: '登录', hidden: true, notNeedAuth: true },
  },
  {
    path: '/',
    component: () => import('@/layout/index.vue'),
    redirect: '/dashboard',
    children: [
      {
        path: 'dashboard',
        component: () => import('@/views/dashboard/index.vue'),
        meta: { title: '工作台', icon: 'Odometer' },
      },
      {
        path: 'order',
        component: () => import('@/views/order/index.vue'),
        meta: { title: '订单管理', icon: 'List' },
      },
      {
        path: 'category',
        component: () => import('@/views/category/index.vue'),
        meta: { title: '分类管理', icon: 'Menu' },
      },
      {
        path: 'dish',
        component: () => import('@/views/dish/index.vue'),
        meta: { title: '菜品管理', icon: 'Food' },
      },
      {
        path: 'dish/add',
        component: () => import('@/views/dish/edit.vue'),
        meta: { title: '添加菜品', hidden: true },
      },
      {
        path: 'setmeal',
        component: () => import('@/views/setmeal/index.vue'),
        meta: { title: '套餐管理', icon: 'Dish' },
      },
      {
        path: 'setmeal/add',
        component: () => import('@/views/setmeal/edit.vue'),
        meta: { title: '添加套餐', hidden: true },
      },
      {
        path: 'statistics',
        component: () => import('@/views/statistics/index.vue'),
        meta: { title: '数据统计', icon: 'TrendCharts' },
      },
      {
        path: 'employee',
        component: () => import('@/views/employee/index.vue'),
        meta: { title: '员工管理', icon: 'User' },
      },
      {
        path: 'employee/add',
        component: () => import('@/views/employee/edit.vue'),
        meta: { title: '添加员工', hidden: true },
      },
      {
        path: 'inform',
        component: () => import('@/views/inform/index.vue'),
        meta: { title: '通知中心', icon: 'Bell' },
      },
    ],
  },
  { path: '/:pathMatch(.*)*', redirect: '/dashboard', meta: { hidden: true } },
]

const router = createRouter({
  history: createWebHistory(),
  scrollBehavior: () => ({ left: 0, top: 0 }),
  routes,
})

// 全局前置守卫：未登录访问受保护页面则跳登录。
router.beforeEach((to) => {
  const userStore = useUserStore()
  if (to.meta.notNeedAuth) {
    return true
  }
  if (!userStore.token) {
    return { path: '/login' }
  }
  return true
})

export default router
