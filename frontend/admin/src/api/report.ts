import request from './request'

// === 工作台 ===

export interface BusinessData {
  turnover: number
  validOrderCount: number
  orderCompletionRate: number
  unitPrice: number
  newUsers: number
}

export interface OrderOverview {
  waitingOrders: number
  deliveredOrders: number
  completedOrders: number
  cancelledOrders: number
  allOrders: number
}

export interface Overview {
  sold: number
  discontinued: number
}

export const getBusinessData = () =>
  request<BusinessData>({ url: '/admin/workspace/businessData', method: 'get' })

export const getOrderOverview = () =>
  request<OrderOverview>({ url: '/admin/workspace/overviewOrders', method: 'get' })

export const getDishOverview = () =>
  request<Overview>({ url: '/admin/workspace/overviewDishes', method: 'get' })

export const getSetmealOverview = () =>
  request<Overview>({ url: '/admin/workspace/overviewSetmeals', method: 'get' })

// === 数据统计 ===

export interface TurnoverReport {
  dateList: string
  turnoverList: string
}

export interface UserReport {
  dateList: string
  totalUserList: string
  newUserList: string
}

export interface OrderReport {
  dateList: string
  orderCountList: string
  validOrderCountList: string
  totalOrderCount: number
  validOrderCount: number
  orderCompletionRate: number
}

export interface Top10Report {
  nameList: string
  numberList: string
}

export const getTurnoverStatistics = (params: { begin: string; end: string }) =>
  request<TurnoverReport>({ url: '/admin/report/turnoverStatistics', method: 'get', params })

export const getUserStatistics = (params: { begin: string; end: string }) =>
  request<UserReport>({ url: '/admin/report/userStatistics', method: 'get', params })

export const getOrderStatistics = (params: { begin: string; end: string }) =>
  request<OrderReport>({ url: '/admin/report/orderStatistics', method: 'get', params })

export const getTop10Statistics = (params: { begin: string; end: string }) =>
  request<Top10Report>({ url: '/admin/report/top10', method: 'get', params })

// 数据导出（下载 xlsx），返回 Blob。
export const exportReportUrl = '/admin/report/export'
