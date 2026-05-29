import { request, type PageResult } from './request'

// === 用户登录 ===

export interface LoginResult {
  id: number
  openid: string
  token: string
}

// 模拟登录：可传 phone（手机号登录）或 code（微信 code）。
export const login = (data: { phone?: string; code?: string; name?: string }) =>
  request<LoginResult>({ url: '/user/user/login', method: 'POST', data, auth: false })

// === 地址簿 ===

export interface Address {
  id: number
  userId?: number
  consignee: string
  sex: string
  phone: string
  provinceCode?: string
  provinceName?: string
  cityCode?: string
  cityName?: string
  districtCode?: string
  districtName?: string
  detail: string
  label?: string
  isDefault: number
}

export const listAddress = () =>
  request<Address[]>({ url: '/user/addressBook/list', method: 'GET' })

export const getDefaultAddress = () =>
  request<Address>({ url: '/user/addressBook/default', method: 'GET' })

export const getAddress = (id: number) =>
  request<Address>({ url: `/user/addressBook/${id}`, method: 'GET' })

export const addAddress = (data: Partial<Address>) =>
  request({ url: '/user/addressBook', method: 'POST', data })

export const updateAddress = (data: Partial<Address>) =>
  request({ url: '/user/addressBook', method: 'PUT', data })

export const setDefaultAddress = (id: number) =>
  request({ url: '/user/addressBook/default', method: 'PUT', data: { id } })

export const deleteAddress = (id: number) =>
  request({ url: `/user/addressBook/${id}`, method: 'DELETE' })

export type { PageResult }
