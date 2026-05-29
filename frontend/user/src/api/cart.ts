import { request } from './request'

export interface CartItem {
  id: number
  name: string
  image: string
  userId: number
  dishId: number
  setmealId: number
  dishFlavor: string
  number: number
  amount: number
}

// 加入购物车（菜品或套餐二选一）。
export const addCart = (data: { dishId?: number; setmealId?: number; dishFlavor?: string }) =>
  request({ url: '/user/shoppingCart/add', method: 'POST', data })

// 查询购物车列表。
export const listCart = () =>
  request<CartItem[]>({ url: '/user/shoppingCart/list', method: 'GET' })

// 减少数量（减到 0 删除）。
export const subCart = (data: { dishId?: number; setmealId?: number; dishFlavor?: string }) =>
  request({ url: '/user/shoppingCart/sub', method: 'POST', data })

// 清空购物车。
export const cleanCart = () =>
  request({ url: '/user/shoppingCart/clean', method: 'DELETE' })
