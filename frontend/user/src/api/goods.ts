import { request } from './request'

// === 分类 ===
export interface Category {
  id: number
  type: number
  name: string
  sort: number
  status: number
}
export const listCategory = (type?: number) =>
  request<Category[]>({ url: '/user/category/list', method: 'GET', data: type ? { type } : {} })

// === 菜品 ===
export interface DishFlavor {
  id?: number
  name: string
  list: string
}
export interface Dish {
  id: number
  name: string
  categoryId: number
  price: number
  pic: string
  detail: string
  status: number
  flavors?: DishFlavor[]
}
export const listDish = (categoryId: number) =>
  request<Dish[]>({ url: '/user/dish/list', method: 'GET', data: { categoryId } })

// === 套餐 ===
export interface SetmealDish {
  id?: number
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
  setmealDishes?: SetmealDish[]
}
export const listSetmeal = (categoryId: number) =>
  request<Setmeal[]>({ url: '/user/setmeal/list', method: 'GET', data: { categoryId } })

export const getSetmealDishes = (id: number) =>
  request<Setmeal>({ url: `/user/setmeal/dish/${id}`, method: 'GET' })

// === 店铺状态 ===
export const getShopStatus = () => request<number>({ url: '/user/shop/status', method: 'GET' })
