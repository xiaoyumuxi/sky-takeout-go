import request from './request'
import type { PageResult } from './types'

export interface Category {
  id: number
  type: number // 1=菜品分类 2=套餐分类
  name: string
  sort: number
  status: number
  createTime: string
  updateTime: string
}

// 分页查询
export const pageCategory = (params: {
  page: number
  pageSize: number
  name?: string
  type?: number | string
}) => request<PageResult<Category>>({ url: '/admin/category/page', method: 'get', params })

// 按类型查询列表（type 可选：1 菜品 / 2 套餐）
export const listCategory = (type?: number) =>
  request<Category[]>({ url: '/admin/category/list', method: 'get', params: { type } })

// 新增
export const addCategory = (data: { name: string; type: number; sort: number }) =>
  request({ url: '/admin/category', method: 'post', data })

// 修改
export const updateCategory = (data: { id: number; name: string; type: number; sort: number }) =>
  request({ url: '/admin/category', method: 'put', data })

// 启用/禁用
export const setCategoryStatus = (status: number, id: number) =>
  request({ url: `/admin/category/status/${status}`, method: 'post', params: { id } })

// 删除
export const deleteCategory = (id: number) =>
  request({ url: '/admin/category', method: 'delete', params: { id } })
