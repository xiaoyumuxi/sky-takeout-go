// 后端统一响应结构。
export interface ApiResponse<T = unknown> {
  code: number
  msg: string
  data: T
}

// 分页响应数据。
export interface PageResult<T = unknown> {
  total: number
  records: T[]
}

// 业务成功码。
export const CODE_SUCCESS = 1
// 未登录 / 登录失效码，触发跳转登录。
export const CODE_UNAUTHORIZED = 1002
export const CODE_TOKEN_EXPIRED = 1003
