// 订单状态码与中文映射，与后端一致。
export const ORDER_STATUS_TEXT: Record<number, string> = {
  0: '全部',
  1: '待支付',
  2: '待接单',
  3: '待派送',
  4: '派送中',
  5: '已完成',
  6: '已取消',
}
