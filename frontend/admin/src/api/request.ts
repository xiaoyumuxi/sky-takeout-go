import axios, { type AxiosRequestConfig } from 'axios'
import { ElMessage } from 'element-plus'
import { CODE_SUCCESS, CODE_TOKEN_EXPIRED, CODE_UNAUTHORIZED, type ApiResponse } from './types'
import { useUserStore } from '@/stores/user'
import router from '@/router'

// 基础地址留空，依赖 vite 代理把 /admin、/images 转发到后端。
const service = axios.create({
  baseURL: '',
  timeout: 600000,
})

// 请求拦截器：附加 Authorization 头（原版用裸 token，这里用 Bearer，后端两者都兼容）。
service.interceptors.request.use(
  (config) => {
    const userStore = useUserStore()
    if (userStore.token) {
      config.headers.Authorization = `Bearer ${userStore.token}`
    }
    return config
  },
  (error) => Promise.reject(error),
)

// 响应拦截器：按 code===1 判成功；1002/1003 跳登录；其余弹错误提示。
service.interceptors.response.use(
  (response) => {
    const res = response.data as ApiResponse
    if (res.code === CODE_SUCCESS) {
      return response
    }

    if (res.code === CODE_UNAUTHORIZED || res.code === CODE_TOKEN_EXPIRED) {
      const userStore = useUserStore()
      userStore.reset()
      router.push('/login')
      ElMessage.error(res.msg || '登录已失效，请重新登录')
      return Promise.reject(new Error(res.msg || 'unauthorized'))
    }

    ElMessage.error(res.msg || '请求失败')
    return Promise.reject(new Error(res.msg || 'error'))
  },
  (error) => {
    ElMessage.error('请求出错了：' + (error.message || '网络异常'))
    return Promise.reject(error)
  },
)

// request 直接返回 data（已是 ApiResponse），便于业务层取 res.data。
export default function request<T = unknown>(config: AxiosRequestConfig): Promise<ApiResponse<T>> {
  return service.request<ApiResponse<T>>(config).then((r) => r.data)
}
