import { BASE_URL } from './config'

// 统一响应结构。
export interface ApiResponse<T = unknown> {
  code: number
  msg: string
  data: T
}

export interface PageResult<T = unknown> {
  total: number
  records: T[]
}

const TOKEN_KEY = 'sky_user_token'

export function getToken(): string {
  return uni.getStorageSync(TOKEN_KEY) || ''
}
export function setToken(token: string) {
  uni.setStorageSync(TOKEN_KEY, token)
}
export function clearToken() {
  uni.removeStorageSync(TOKEN_KEY)
}

interface RequestOptions {
  url: string
  method?: 'GET' | 'POST' | 'PUT' | 'DELETE'
  data?: Record<string, unknown>
  // 是否需要登录态（默认 true）；登录接口设为 false。
  auth?: boolean
}

// 基于 uni.request 的统一封装：附加 token、按 code===1 判成功、401 跳登录。
export function request<T = unknown>(options: RequestOptions): Promise<ApiResponse<T>> {
  const { url, method = 'GET', data, auth = true } = options
  const header: Record<string, string> = { 'Content-Type': 'application/json' }
  if (auth) {
    const token = getToken()
    if (token) header.Authorization = `Bearer ${token}`
  }

  return new Promise((resolve, reject) => {
    uni.request({
      url: BASE_URL + url,
      method,
      data,
      header,
      success: (res) => {
        const body = res.data as ApiResponse<T>
        if (body && body.code === 1) {
          resolve(body)
          return
        }
        // 未登录 / 登录失效。
        if (body && (body.code === 1002 || body.code === 1003)) {
          clearToken()
          uni.reLaunch({ url: '/pages/login/login' })
        }
        uni.showToast({ title: body?.msg || '请求失败', icon: 'none' })
        reject(new Error(body?.msg || 'error'))
      },
      fail: (err) => {
        uni.showToast({ title: '网络异常', icon: 'none' })
        reject(err)
      },
    })
  })
}
