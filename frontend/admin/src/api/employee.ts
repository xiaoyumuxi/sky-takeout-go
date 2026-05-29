import request from './request'
import type { PageResult } from './types'

export interface Employee {
  id: number
  name: string
  username: string
  phone: string
  sex: string
  idNumber: string
  status: number
  createTime: string
  updateTime: string
}

export interface LoginResult {
  id: number
  userName: string
  name: string
  token: string
}

// 登录
export const login = (data: { username: string; password: string }) =>
  request<LoginResult>({ url: '/admin/employee/login', method: 'post', data })

// 退出登录
export const logout = () => request({ url: '/admin/employee/logout', method: 'post' })

// 分页查询
export const pageEmployee = (params: { page: number; pageSize: number; name?: string }) =>
  request<PageResult<Employee>>({ url: '/admin/employee/page', method: 'get', params })

// 新增
export const addEmployee = (data: Partial<Employee>) =>
  request({ url: '/admin/employee', method: 'post', data })

// 修改
export const updateEmployee = (data: Partial<Employee>) =>
  request({ url: '/admin/employee', method: 'put', data })

// 启用/禁用：status 为目标状态(0/1)，id 作为 query
export const setEmployeeStatus = (status: number, id: number) =>
  request({ url: `/admin/employee/status/${status}`, method: 'post', params: { id } })

// 详情
export const getEmployee = (id: number) =>
  request<Employee>({ url: `/admin/employee/${id}`, method: 'get' })

// 当前登录员工
export const currentEmployee = () =>
  request<Employee>({ url: '/admin/employee/current', method: 'get' })

// 修改密码
export const updatePassword = (data: { oldPassword: string; newPassword: string }) =>
  request({ url: '/admin/employee/password', method: 'put', data })
