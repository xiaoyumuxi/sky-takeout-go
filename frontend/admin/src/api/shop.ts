import request from './request'

// 查询店铺营业状态：1 营业中，0 打烊中。
export const getShopStatus = () => request<number>({ url: '/admin/shop/status', method: 'get' })

// 设置店铺营业状态。
export const setShopStatus = (status: number) =>
  request({ url: `/admin/shop/${status}`, method: 'put' })
