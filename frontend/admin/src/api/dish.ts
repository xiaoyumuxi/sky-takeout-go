import request from './request'
import type { PageResult } from './types'

export interface DishFlavor {
  id?: number
  dishId?: number
  name: string
  list: string // 后端口味值为字符串（通常是 JSON 数组文本）
}

export interface Dish {
  id: number
  name: string
  categoryId: number
  price: number
  pic: string
  detail: string
  status: number
  updateTime: string
  flavors?: DishFlavor[]
}

export interface DishSave {
  id?: number
  name: string
  categoryId: number | string
  price: number | string
  pic: string
  detail: string
  status?: number | string
  flavors: DishFlavor[]
}

// 分页查询
export const pageDish = (params: {
  page: number
  pageSize: number
  name?: string
  categoryId?: number | string
  status?: number | string
}) => request<PageResult<Dish>>({ url: '/admin/dish/page', method: 'get', params })

// 新增
export const addDish = (data: DishSave) => request({ url: '/admin/dish', method: 'post', data })

// 修改
export const updateDish = (data: DishSave) => request({ url: '/admin/dish', method: 'put', data })

// 详情（含口味）
export const getDish = (id: number) => request<Dish>({ url: `/admin/dish/${id}`, method: 'get' })

// 起售/停售
export const setDishStatus = (status: number, id: number) =>
  request({ url: `/admin/dish/status/${status}`, method: 'post', params: { id } })

// 批量删除（ids 逗号分隔）
export const deleteDish = (ids: string) =>
  request({ url: '/admin/dish', method: 'delete', params: { ids } })

// 按分类查询启售菜品（套餐选菜品用）
export const listDishByCategory = (categoryId: number) =>
  request<Dish[]>({ url: '/admin/dish/list', method: 'get', params: { categoryId } })
