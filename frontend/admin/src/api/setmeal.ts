import request from './request'
import type { PageResult } from './types'

export interface SetmealDish {
  id?: number
  setmealId?: number
  dishId: number
  name: string
  price: number
  copies: number
}

export interface Setmeal {
  id: number
  categoryId: number
  name: string
  price: number
  status: number
  detail: string
  pic: string
  updateTime: string
  setmealDishes?: SetmealDish[]
}

export interface SetmealSave {
  id?: number
  name: string
  categoryId: number | string
  price: number | string
  pic: string
  detail: string
  status?: number | string
  setmealDishes: SetmealDish[]
}

// 分页查询
export const pageSetmeal = (params: {
  page: number
  pageSize: number
  name?: string
  categoryId?: number | string
  status?: number | string
}) => request<PageResult<Setmeal>>({ url: '/admin/setmeal/page', method: 'get', params })

// 新增
export const addSetmeal = (data: SetmealSave) =>
  request({ url: '/admin/setmeal', method: 'post', data })

// 修改
export const updateSetmeal = (data: SetmealSave) =>
  request({ url: '/admin/setmeal', method: 'put', data })

// 详情（含套餐菜品）
export const getSetmeal = (id: number) =>
  request<Setmeal>({ url: `/admin/setmeal/${id}`, method: 'get' })

// 起售/停售
export const setSetmealStatus = (status: number, id: number) =>
  request({ url: `/admin/setmeal/status/${status}`, method: 'post', params: { id } })

// 批量删除（ids 逗号分隔）
export const deleteSetmeal = (ids: string) =>
  request({ url: '/admin/setmeal', method: 'delete', params: { ids } })
