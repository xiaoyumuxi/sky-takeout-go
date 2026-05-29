import { request, type PageResult } from './request'

export interface OrderDetailItem {
  id: number
  name: string
  image: string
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
  amount: number
  orderTime: string
  address: string
  consignee: string
  phone: string
  remark: string
  payMethod: number
  payStatus: number
  estimatedDeliveryTime: string | null
  orderDetailList?: OrderDetailItem[]
}

export interface SubmitResult {
  id: number
  orderAmount: number
  orderNumber: string
  orderTime: string
}

// 提交订单。
export const submitOrder = (data: {
  addressBookId: number
  payMethod: number
  remark?: string
  packAmount?: number
  tablewareNumber?: number
  tablewareStatus?: number
  estimatedDeliveryTime?: string
}) => request<SubmitResult>({ url: '/user/order/submit', method: 'POST', data })

// 模拟支付。
export const payOrder = (data: { orderNumber: string; payMethod: number }) =>
  request({ url: '/user/order/payment', method: 'POST', data })

// 历史订单分页。
export const pageOrder = (params: { page: number; pageSize: number; status?: number }) =>
  request<PageResult<Order>>({ url: '/user/order/historyOrders', method: 'GET', data: params })

// 订单详情。
export const getOrderDetail = (id: number) =>
  request<Order>({ url: `/user/order/orderDetail/${id}`, method: 'GET' })

// 取消订单。
export const cancelOrder = (id: number) =>
  request({ url: `/user/order/cancel/${id}`, method: 'PUT' })

// 催单。
export const remindOrder = (id: number) =>
  request({ url: `/user/order/reminder/${id}`, method: 'GET' })

// 再来一单。
export const againOrder = (id: number) =>
  request({ url: `/user/order/repetition/${id}`, method: 'POST' })
