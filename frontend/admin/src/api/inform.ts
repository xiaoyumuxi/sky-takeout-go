import request from './request'
import type { PageResult } from './types'

// 通知中心（后端为占位实现）。
export const pageMessages = (params: { page: number; pageSize: number }) =>
  request<PageResult<unknown>>({ url: '/admin/messages/page', method: 'get', params })

export const countUnread = () => request<number>({ url: '/admin/messages/countUnread', method: 'get' })
