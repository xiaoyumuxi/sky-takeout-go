import request from './request'
import type { PageResult } from './types'

export interface OrderDetailItem {
  id: number
  name: string
  image: string
  orderId: number
  dishId: number
  setmealId: number
  dishFlavor: string
  number: number
  amount: number
}

export interface Order {
  id: number
  number: string
  status: number
  userId: number
  addressBookId: number
  orderTime: string
  checkoutTime: string | null
  payMethod: number
  payStatus: number
  amount: number
  remark: string
  phone: string
  address: string
  consignee: string
  cancelReason: string
  rejectionReason: string
  cancelTime: string | null
  estimatedDeliveryTime: string | null
  deliveryStatus: number
  deliveryTime: string | null
  packAmount: number
  tablewareNumber: number
  tablewareStatus: number
  orderDetailList?: OrderDetailItem[]
}

export interface OrderStatistics {
  toBeConfirmed: number
  confirmed: number
  deliveryInProgress: number
}

// 管理端分页查询（条件搜索）
export const pageOrder = (params: {
  page: number
  pageSize: number
  number?: string
  phone?: string
  status?: number
  beginTime?: string
  endTime?: string
}) => request<PageResult<Order>>({ url: '/admin/order/conditionSearch', method: 'get', params })

// 订单详情
export const getOrderDetail = (id: number) =>
  request<Order>({ url: `/admin/order/details/${id}`, method: 'get' })

// 接单
export const confirmOrder = (id: number) =>
  request({ url: '/admin/order/confirm', method: 'put', data: { id } })

// 拒单
export const rejectOrder = (id: number, rejectionReason: string) =>
  request({ url: '/admin/order/rejection', method: 'put', data: { id, rejectionReason } })

// 取消订单
export const cancelOrder = (id: number, cancelReason: string) =>
  request({ url: '/admin/order/cancel', method: 'put', data: { id, cancelReason } })

// 派送
export const deliveryOrder = (id: number) =>
  request({ url: `/admin/order/delivery/${id}`, method: 'put' })

// 完成
export const completeOrder = (id: number) =>
  request({ url: `/admin/order/complete/${id}`, method: 'put' })

// 各状态数量统计（待接单/待派送/派送中）
export const orderStatistics = () =>
  request<OrderStatistics>({ url: '/admin/order/statistics', method: 'get' })
