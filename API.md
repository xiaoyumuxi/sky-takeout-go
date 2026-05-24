# Sky Takeout API 文档

## 通用约定

### 基础 URL

```
开发环境: http://localhost:8080
```

### 统一响应格式

所有接口返回标准三段式 JSON：

```json
{
  "code": 1,
  "msg": "success",
  "data": {}
}
```

| 字段 | 说明 |
|------|------|
| `code` | 1 = 成功，其他 = 错误码（见错误码表） |
| `msg` | 提示信息 |
| `data` | 响应数据，可为 null |

### 分页响应

```json
{
  "code": 1,
  "msg": "success",
  "data": {
    "total": 100,
    "records": []
  }
}
```

### 认证

- **管理端**: `Authorization: <JWT token>` — 使用 `/admin/employee/login` 获取
- **用户端**: `Authorization: <JWT token>` — 使用 `/user/user/login` 获取
- Token 有效期: 24 小时

### HTTP 方法约定

| 方法 | 用途 |
|------|------|
| GET | 查询 |
| POST | 新增、登录、退出、状态变更、上传 |
| PUT | 修改、状态切换 |
| DELETE | 删除 |

---

## 错误码

| 范围 | 说明 |
|------|------|
| 1xxx | 通用错误 |
| 2xxx | 员工模块 |
| 3xxx | 分类模块 |
| 4xxx | 菜品模块 |
| 5xxx | 套餐模块 |
| 6xxx | 订单模块 |
| 7xxx | 用户模块 |

### 通用 (1xxx)

| 错误码 | 说明 |
|--------|------|
| 1000 | 未知错误 |
| 1001 | 参数错误 |
| 1002 | 未登录 |
| 1003 | 登录状态已失效 |
| 1004 | 无权限 |
| 1005 | 资源不存在 |
| 1006 | 数据重复 |
| 1007 | 系统繁忙 |
| 1008 | 数据异常 |

### 员工 (2xxx)

| 错误码 | 说明 |
|--------|------|
| 2001 | 员工不存在 |
| 2002 | 当前账号已禁用 |
| 2003 | 密码错误 |
| 2004 | 用户名已存在 |
| 2005 | 不允许操作自己的账号 |
| 2007 | 原密码错误 |

### 分类 (3xxx)

| 错误码 | 说明 |
|--------|------|
| 3001 | 分类不存在 |
| 3003 | 分类名称已存在 |
| 3004 | 分类关联了菜品 |
| 3005 | 分类关联了套餐 |

### 订单 (6xxx)

| 错误码 | 说明 |
|--------|------|
| 6001 | 订单不存在 |
| 6002 | 购物车为空 |
| 6003 | 订单状态不允许操作 |
| 6004 | 无权操作此订单 |
| 6005 | 地址信息有误 |

---

## 1. 员工管理 `/admin/employee`

### 1.1 员工登录

```
POST /admin/employee/login
```

**请求体**

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| username | string | 是 | 用户名 |
| password | string | 是 | 密码 |

**响应**

| 字段 | 类型 | 说明 |
|------|------|------|
| data.id | int64 | 员工 ID |
| data.userName | string | 用户名 |
| data.name | string | 姓名 |
| data.token | string | JWT 令牌 |

默认管理员: `admin` / `123456`

---

### 1.2 员工分页查询

```
GET /admin/employee/page
Authorization: Bearer <token>
```

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| name | string | 否 | 员工姓名模糊搜索 |
| page | int | 否 | 页码，默认 1 |
| pageSize | int | 否 | 每页条数，默认 10 |

**响应**: `PageResult`，records 为 `EmployeeVO[]`

---

### 1.3 新增员工

```
POST /admin/employee
Authorization: Bearer <token>
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| username | string | 是 | 用户名（唯一） |
| name | string | 是 | 姓名 |
| phone | string | 否 | 手机号（1开头的11位数字） |
| sex | string | 否 | 性别："男"/"女" |
| idNumber | string | 否 | 身份证号（18位） |

密码默认为 `123456`（可通过 `EMPLOYEE_DEFAULT_PASSWORD` 环境变量配置）。

---

### 1.4 当前登录员工信息

```
GET /admin/employee/current
Authorization: Bearer <token>
```

**响应**: `EmployeeVO`

---

### 1.5 按 ID 查询员工

```
GET /admin/employee/:id
Authorization: Bearer <token>
```

---

### 1.6 修改员工

```
PUT /admin/employee
Authorization: Bearer <token>
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| id | int64 | 是 | 员工 ID |
| username | string | 是 | 用户名（不可与其他人重复） |
| name | string | 是 | 姓名 |
| phone | string | 否 | 手机号 |
| sex | string | 否 | 性别 |
| idNumber | string | 否 | 身份证号 |

---

### 1.7 设置员工状态

```
POST /admin/employee/status/:status?id=<id>
Authorization: Bearer <token>
```

| 参数 | 位置 | 说明 |
|------|------|------|
| status | path | 0=禁用, 1=启用 |
| id | query | 员工 ID |

特殊限制：不能禁用当前登录账号和超级管理员。

---

### 1.8 切换员工状态

```
PUT /admin/employee/status/:id
Authorization: Bearer <token>
```

自动切换：禁用↔启用。

---

### 1.9 删除员工

```
DELETE /admin/employee/delete/:id
Authorization: Bearer <token>
```

限制：不能删除自己，不能删除超级管理员。

---

### 1.10 修改密码

```
PUT /admin/employee/password
Authorization: Bearer <token>
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| oldPassword | string | 是 | 原密码 |
| newPassword | string | 是 | 新密码（6-15位非空字符） |

别名路由: `PUT /admin/employee/fixpwd`, `PUT /admin/employee/editPassword`

---

### 1.11 退出登录

```
POST /admin/employee/logout
Authorization: Bearer <token>
```

清除 Redis 中的 token 缓存。

---

## 2. 分类管理 `/admin/category`

### 2.1 分类分页查询

```
GET /admin/category/page
Authorization: Bearer <token>
```

| 参数 | 类型 | 说明 |
|------|------|------|
| name | string | 分类名称模糊搜索 |
| type | int | 1=菜品分类, 2=套餐分类 |
| page | int | 页码，默认 1 |
| pageSize | int | 每页条数，默认 10 |

**响应**: `PageResult`，records 为 `CategoryVO[]`

---

### 2.2 按类型查询分类列表

```
GET /admin/category/list?type=<type>
Authorization: Bearer <token>
```

**响应**: `CategoryVO[]`

---

### 2.3 新增分类

```
POST /admin/category
Authorization: Bearer <token>
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| name | string | 是 | 分类名称（唯一） |
| type | int | 是 | 1=菜品分类, 2=套餐分类 |
| sort | int | 是 | 排序值（>=0） |

---

### 2.4 按 ID 查询分类

```
GET /admin/category/:id
Authorization: Bearer <token>
```

---

### 2.5 修改分类

```
PUT /admin/category
Authorization: Bearer <token>
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| id | int64 | 是 | 分类 ID |
| name | string | 是 | 分类名称 |
| type | int | 是 | 分类类型 |
| sort | int | 是 | 排序值 |

---

### 2.6 设置分类状态

```
POST /admin/category/status/:status?id=<id>
Authorization: Bearer <token>
```

### 2.7 切换分类状态

```
PUT /admin/category/status/:value
Authorization: Bearer <token>
```

### 2.8 删除分类

```
DELETE /admin/category/:id
Authorization: Bearer <token>
```

限制：分类关联了菜品或套餐时不可删除。

---

## 3. 菜品管理 `/admin/dish`

### 3.1 菜品分页查询

```
GET /admin/dish/page
Authorization: Bearer <token>
```

| 参数 | 类型 | 说明 |
|------|------|------|
| name | string | 菜品名称模糊搜索 |
| categoryId | int | 分类 ID |
| status | int | 0=停售, 1=启售 |
| page | int | 页码 |
| pageSize | int | 每页条数 |

**响应**: `PageResult`，records 为 `DishVO[]`

---

### 3.2 按分类查询菜品

```
GET /admin/dish/list?categoryId=<id>
Authorization: Bearer <token>
```

**响应**: `DishVO[]`

---

### 3.3 新增菜品

```
POST /admin/dish
Authorization: Bearer <token>
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| name | string | 是 | 菜品名称 |
| categoryId | int | 是 | 分类 ID |
| price | float64 | 是 | 价格 |
| pic | string | 否 | 图片 URL |
| detail | string | 否 | 菜品描述 |
| status | int | 否 | 状态 |
| flavors | array | 否 | 口味列表 `[{"name":"辣度","list":"[\"不辣\",\"微辣\"]"}]` |

---

### 3.4 按 ID 查询菜品

```
GET /admin/dish/:id
Authorization: Bearer <token>
```

**响应**: `DishVO`（包含 flavors）

---

### 3.5 修改菜品

```
PUT /admin/dish
Authorization: Bearer <token>
```

同新增菜品参数，额外需要 `id`。

---

### 3.6 设置/切换菜品状态

```
POST /admin/dish/status/:status?id=<id>
PUT /admin/dish/status/:value
Authorization: Bearer <token>
```

### 3.7 删除菜品

```
DELETE /admin/dish?ids=<id1,id2,id3>
Authorization: Bearer <token>
```

支持批量删除（逗号分隔 ID）。限制：关联了套餐的菜品不可删除。

---

## 4. 套餐管理 `/admin/setmeal`

### 4.1 套餐分页查询

```
GET /admin/setmeal/page
Authorization: Bearer <token>
```

| 参数 | 类型 | 说明 |
|------|------|------|
| name | string | 套餐名称模糊搜索 |
| categoryId | int | 分类 ID |
| status | int | 0=停售, 1=启售 |
| page | int | 页码 |
| pageSize | int | 每页条数 |

**响应**: `PageResult`，records 为 `SetmealVO[]`

---

### 4.2 按分类查询套餐

```
GET /admin/setmeal/list?categoryId=<id>
Authorization: Bearer <token>
```

**响应**: `SetmealVO[]`

---

### 4.3 新增套餐

```
POST /admin/setmeal
Authorization: Bearer <token>
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| name | string | 是 | 套餐名称 |
| categoryId | int | 是 | 分类 ID |
| price | float64 | 是 | 套餐价格 |
| pic | string | 否 | 图片 URL |
| detail | string | 否 | 描述 |
| status | int | 否 | 状态 |
| setmealDishes | array | 是 | 套餐菜品 `[{"dishId":1,"name":"鱼香肉丝","price":28.0,"copies":1}]` |

---

### 4.4 按 ID 查询套餐

```
GET /admin/setmeal/:id
Authorization: Bearer <token>
```

**响应**: `SetmealVO`（包含 setmealDishes）

---

### 4.5 修改套餐

```
PUT /admin/setmeal
Authorization: Bearer <token>
```

参数同新增，额外需要 `id`。

---

### 4.6 设置/切换套餐状态

```
POST /admin/setmeal/status/:status?id=<id>
PUT /admin/setmeal/status/:value
Authorization: Bearer <token>
```

### 4.7 删除套餐

```
DELETE /admin/setmeal?ids=<id1,id2,id3>
Authorization: Bearer <token>
```

支持批量删除（逗号分隔 ID）。

---

## 5. 店铺管理 `/admin/shop`

### 5.1 查询营业状态

```
GET /admin/shop/status
Authorization: Bearer <token>
```

**响应**: `data` = 营业状态码（0=打烊, 1=营业）

### 5.2 设置营业状态

```
PUT /admin/shop/:status
Authorization: Bearer <token>
```

---

## 6. 工作台数据 `/admin/workspace`

### 6.1 今日业务数据

```
GET /admin/workspace/businessData
Authorization: Bearer <token>
```

**响应**: `BusinessDataVO`

| 字段 | 类型 | 说明 |
|------|------|------|
| turnover | float64 | 今日营业额 |
| validOrderCount | int64 | 有效订单数 |
| orderCompletionRate | float64 | 订单完成率 |
| unitPrice | float64 | 客单价（营业额/有效订单） |
| newUsers | int64 | 新增用户数 |

### 6.2 订单概览

```
GET /admin/workspace/overviewOrders
```

| 字段 | 说明 |
|------|------|
| waitingOrders | 待接单 |
| deliveredOrders | 待派送 |
| completedOrders | 已完成 |
| cancelledOrders | 已取消 |
| allOrders | 全部订单 |

### 6.3 菜品概览

```
GET /admin/workspace/overviewDishes
```

| 字段 | 说明 |
|------|------|
| sold | 启售菜品数 |
| discontinued | 停售菜品数 |

### 6.4 套餐概览

```
GET /admin/workspace/overviewSetmeals
```

| 字段 | 说明 |
|------|------|
| sold | 启售套餐数 |
| discontinued | 停售套餐数 |

---

## 7. 数据统计 `/admin/report`

### 7.1 营业额统计

```
GET /admin/report/turnoverStatistics?begin=2024-01-01&end=2024-01-31
Authorization: Bearer <token>
```

**响应**: `TurnoverReportVO`

| 字段 | 说明 |
|------|------|
| dateList | 日期列表，逗号分隔 |
| turnoverList | 对应日期营业额，逗号分隔 |

### 7.2 用户统计

```
GET /admin/report/userStatistics?begin=2024-01-01&end=2024-01-31
```

**响应**: `UserReportVO`

| 字段 | 说明 |
|------|------|
| dateList | 日期列表 |
| newUserList | 每日新增用户数 |
| totalUserList | 每日累计用户数 |

### 7.3 订单统计

```
GET /admin/report/orderStatistics?begin=2024-01-01&end=2024-01-31
```

**响应**: `OrderReportVO`

| 字段 | 说明 |
|------|------|
| dateList | 日期列表 |
| orderCountList | 每日订单数 |
| validOrderCountList | 每日有效订单数 |
| totalOrderCount | 总订单数 |
| validOrderCount | 总有效订单数 |
| orderCompletionRate | 订单完成率 |

### 7.4 销量排名 Top10

```
GET /admin/report/top10Statistics?begin=2024-01-01&end=2024-01-31
```

**响应**: `Top10ReportVO`

| 字段 | 说明 |
|------|------|
| nameList | 商品名称，逗号分隔 |
| numberList | 对应销量，逗号分隔 |

### 7.5 导出运营报表

```
GET /admin/report/export
Authorization: Bearer <token>
```

**响应**: Excel 文件下载（.xlsx），包含今日营业额、订单概览、菜品/套餐概览。

### 7.6 经营报表（Chart/报表）

管理端经营报表接口，供前端 `chart/index.vue` 使用。

#### 7.6.1 单日金额汇总

```
GET /admin/report/amountCollect/:date
```

| 参数 | 类型 | 说明 |
|------|------|------|
| date | path | 日期 (YYYY-MM-DD) |

**响应**: `AmountCollectVO` — `{totalAmount, paidAmount, unpaidAmount, personCount}`

#### 7.6.2 时段汇总

```
GET /admin/report/dayCollect/:start/:end
```

| 参数 | 说明 |
|------|------|
| start | 开始日期 |
| end | 结束日期 |

**响应**: `DayCollectVO[]` — 每日金额/订单统计列表

#### 7.6.3 小时维度统计

```
GET /admin/report/hourCollect/:type/:date
```

| 参数 | 说明 |
|------|------|
| type | 1=金额, 2=订单数 |
| date | 日期 |

#### 7.6.4 时段金额汇总

```
GET /admin/report/dayAmountCollect/:type/:start/:end
```

| 参数 | 说明 |
|------|------|
| type | 1=金额, 2=订单数 |
| start/end | 日期范围 |

#### 7.6.5 支付方式统计（单日）

```
GET /admin/report/payTypeCollect/:date
```

**响应**: `PayTypeItemVO[]` — `{payMethod, count, amount}`

#### 7.6.6 支付方式统计（时段）

```
GET /admin/report/datePayTypeCollect/:start/:end
```

#### 7.6.7 优惠统计（单日）

```
GET /admin/report/privilegeCollect/:date
```

**响应**: `PrivilegeVO[]` — 各优惠类型使用次数与金额

#### 7.6.8 优惠统计（时段）

```
GET /admin/report/privilegeByDate/:start/:end
```

#### 7.6.9 分类销量（单日）

```
GET /admin/report/categoryCollect/:type/:date
```

| 参数 | 说明 |
|------|------|
| type | 1=菜品, 2=套餐 |

#### 7.6.10 分类销量（时段）

```
GET /admin/report/dateCategoryCollect/:type/:start/:end
```

#### 7.6.11 菜品销量排名（单日）

```
GET /admin/report/currentDishRank/:date
```

**响应**: `DishSalesRanking[]` — `{name, number}`

#### 7.6.12 菜品销量排名（时段）

```
GET /admin/report/dishRankForDate/:start/:end
```

### 7.7 路由别名

| 别名 | 等价路由 | 说明 |
|------|----------|------|
| `GET /admin/report/ordersStatistics` | `/admin/report/orderStatistics` | 订单统计别名 |
| `GET /admin/report/top10` | `/admin/report/top10Statistics` | Top10 别名 |
| `GET /admin/report/dataOverView` | `/admin/workspace/businessData` | 数据概览别名 |

---

## 8. 文件上传 `/admin/common`

### 8.1 文件上传（multipart）

```
POST /admin/common/upload
Authorization: Bearer <token>
Content-Type: multipart/form-data
```

| 字段 | 类型 | 说明 |
|------|------|------|
| file | file | 图片文件（支持 jpg/png/gif/bmp/webp），最大 10MB |

**响应**: `{"url": "http://localhost:8080/images/xxx.jpg"}`

### 8.2 文件下载

```
GET /admin/common/download?filename=xxx.jpg
Authorization: Bearer <token>
```

下载已上传的文件（管理端）。

### 8.3 Base64 图片上传

```
POST /admin/common/upload/base64
Authorization: Bearer <token>
```

| 字段 | 类型 | 说明 |
|------|------|------|
| file | string | `data:image/png;base64,...` 格式 |

**响应**: `{"url": "..."}`

---

## 9. 用户端 `/user`

### 9.1 用户登录

```
POST /user/user/login
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| code | string | 否 | 微信登录 code |
| openid | string | 否 | 微信 openid（模拟登录使用） |
| phone | string | 否 | 手机号 |
| name | string | 否 | 昵称 |
| avatar | string | 否 | 头像 |

**响应**: `UserLoginVO` → `{id, openid, token}`

---

### 9.2 地址簿 `/user/addressBook`

所有地址簿接口需要用户 JWT。

#### 新增地址

```
POST /user/addressBook
```

| 字段 | 类型 | 说明 |
|------|------|------|
| consignee | string | 收货人 |
| sex | string | 性别 |
| phone | string | 手机号 |
| provinceCode / provinceName | string | 省编码/名称 |
| cityCode / cityName | string | 城市编码/名称 |
| districtCode / districtName | string | 区县编码/名称 |
| detail | string | 详细地址 |
| label | string | 标签（家/公司/学校） |
| isDefault | int | 是否默认地址 |

#### 地址列表

```
GET /user/addressBook/list
```

**响应**: `AddressBookVO[]`

#### 默认地址

```
GET /user/addressBook/default
```

#### 设置默认地址

```
PUT /user/addressBook/default
```

请求体包含 `id` 字段。

#### 按 ID 查询

```
GET /user/addressBook/:id
```

#### 修改地址

```
PUT /user/addressBook
```

#### 删除地址

```
DELETE /user/addressBook/:id
```

---

### 9.3 用户端菜品浏览

```
GET /user/dish/list?categoryId=<id>
Authorization: Bearer <user_token>
```

**响应**: `DishVO[]`（仅返回启售的菜品）

---

### 9.4 用户端套餐浏览

```
GET /user/setmeal/list?categoryId=<id>
Authorization: Bearer <user_token>
```

**响应**: `SetmealVO[]`（仅返回启售的套餐）

### 9.5 用户端文件下载

```
GET /user/common/download?filename=xxx.jpg
Authorization: Bearer <user_token>
```

### 9.6 店铺信息

```
GET /user/shop/status
Authorization: Bearer <user_token>
```

获取店铺营业状态。

```
GET /user/shop/phone
Authorization: Bearer <user_token>
```

获取店铺联系电话。

---

## 10. 购物车 `/user/shoppingCart`

所有购物车接口需要用户 JWT。

### 10.1 添加购物车

```
POST /user/shoppingCart/add
```

| 字段 | 类型 | 说明 |
|------|------|------|
| dishId | int | 菜品 ID（菜品和套餐二选一） |
| setmealId | int | 套餐 ID |
| dishFlavor | string | 口味 |
| number | int | 数量 |

### 10.2 查询购物车

```
GET /user/shoppingCart/list
```

**响应**: `ShoppingCartVO[]`

### 10.3 清空购物车

```
DELETE /user/shoppingCart/clean
```

### 10.4 减少数量

```
POST /user/shoppingCart/sub
```

参数同添加，数量减 1，数量为 0 时自动删除。

### 10.5 修改数量

```
PUT /user/shoppingCart
```

| 字段 | 说明 |
|------|------|
| id | 购物车项 ID |
| number | 新数量 |

### 10.6 删除购物车项

```
DELETE /user/shoppingCart/:id
```

---

## 11. 订单 `/user/order`

### 11.1 提交订单

```
POST /user/order/submit
Authorization: Bearer <user_token>
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| addressBookId | int64 | 是 | 地址 ID |
| payMethod | int | 是 | 支付方式 |
| remark | string | 否 | 备注 |
| estimatedDeliveryTime | string | 否 | 预计送达时间 |
| deliveryStatus | int | 否 | 配送状态 |
| packAmount | float64 | 否 | 包装费 |
| tablewareNumber | int | 否 | 餐具数量 |
| tablewareStatus | int | 否 | 餐具状态 |

**响应**: `OrderSubmitVO` → `{id, orderAmount, orderNumber, orderTime}`

---

### 11.2 支付

```
POST /user/order/payment
```

| 字段 | 类型 | 说明 |
|------|------|------|
| orderNumber | string | 订单号 |
| payMethod | int | 支付方式 |

---

### 11.3 用户订单列表

```
GET /user/order/list?page=1&pageSize=10&status=<status>
Authorization: Bearer <user_token>
```

**响应**: `PageResult`，records 为 `OrderVO[]`

---

### 11.4 用户订单详情

```
GET /user/order/orderDetail/:id
Authorization: Bearer <user_token>
```

**响应**: `OrderVO`（包含 orderDetailList）

---

### 11.5 用户取消订单

```
PUT /user/order/cancel
Authorization: Bearer <user_token>
```

| 字段 | 类型 | 说明 |
|------|------|------|
| id | int64 | 订单 ID |
| cancelReason | string | 取消原因 |

---

### 11.6 催单

```
POST /user/order/remind
Authorization: Bearer <user_token>
```

| 字段 | 类型 | 说明 |
|------|------|------|
| id | int64 | 订单 ID |

通过 WebSocket 推送提醒到管理端。

---

### 11.7 再来一单

```
POST /user/order/again
Authorization: Bearer <user_token>
```

| 字段 | 类型 | 说明 |
|------|------|------|
| id | int64 | 订单 ID |

将订单中的菜品重新加入购物车。

---

## 12. 管理端订单 `/admin/order`

### 12.1 订单分页查询

```
GET /admin/order/conditionSearch
Authorization: Bearer <token>
```

| 参数 | 类型 | 说明 |
|------|------|------|
| page / pageSize | int | 分页 |
| number | string | 订单号 |
| phone | string | 客户手机号 |
| status | int | 订单状态 |
| beginTime / endTime | string | 时间范围 |

**响应**: `PageResult`，records 为 `OrderVO[]`

---

### 12.2 订单详情

```
GET /admin/order/details/:id
Authorization: Bearer <token>
```

**响应**: `OrderVO`（包含详情）

---

### 12.3 订单状态流转

所有操作为 `PUT`，需要 JWT。

| 操作 | 端点 | 请求体 |
|------|------|--------|
| 接单 | `/admin/order/confirm` | `{"id": 1}` |
| 拒单 | `/admin/order/reject` | `{"id": 1, "rejectionReason": "库存不足"}` |
| 拒单（别名） | `/admin/order/rejection` | `{"id": 1, "rejectionReason": "..."}` |
| 取消 | `/admin/order/cancel` | `{"id": 1, "cancelReason": "..."}` |
| 派送 | `/admin/order/delivery/:id` | 无 |
| 完成 | `/admin/order/complete/:id` | 无 |

---

### 12.4 订单统计

```
GET /admin/order/statistics
Authorization: Bearer <token>
```

**响应**: `OrderStatisticsVO`

| 字段 | 说明 |
|------|------|
| toBeConfirmed | 待接单数 |
| confirmed | 已接单数 |
| deliveryInProgress | 派送中数 |

---

## 13. 系统消息 `/admin/messages`

管理端系统消息（订单提醒、催单记录），需要管理端 JWT。

### 13.1 消息分页查询

```
GET /admin/messages/page
Authorization: Bearer <token>
```

| 参数 | 说明 |
|------|------|
| page / pageSize | 分页参数 |

### 13.2 未读消息数

```
GET /admin/messages/countUnread
Authorization: Bearer <token>
```

**响应**: `{"code": 1, "msg": "success", "data": 5}`

### 13.3 标记已读

```
PUT /admin/messages/:id
Authorization: Bearer <token>
```

### 13.4 批量标记已读

```
PUT /admin/messages/batch
Authorization: Bearer <token>
```

| 字段 | 类型 | 说明 |
|------|------|------|
| ids | int[] | 消息 ID 数组 |

---

## 14. WebSocket 实时通知

```
ws://localhost:8080/ws/:clientId
```

### 消息格式

```json
{"type": 1, "orderId": 123}
```

| type | 说明 |
|------|------|
| 1 | 新订单提醒（下单时推送） |
| 2 | 催单提醒（催单时推送） |

### 心跳

- 服务端：每 54 秒发送 Ping
- 客户端：60 秒无响应则断开

---

## 15. 其他

### 健康检查

```
GET /ping
```

**响应**: `{"code": 1, "msg": "success", "data": "pong"}`

### 静态文件

```
GET /images/<filename>
```

访问上传的图片文件。

---

## 订单状态码

| 状态码 | 说明 |
|--------|------|
| 1 | 待付款 |
| 2 | 待接单 |
| 3 | 已接单/待派送 |
| 4 | 派送中 |
| 5 | 已完成 |
| 6 | 已取消 |

## 支付状态

| 状态码 | 说明 |
|--------|------|
| 0 | 未支付 |
| 1 | 已支付 |
