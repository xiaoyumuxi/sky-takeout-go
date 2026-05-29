# 苍穹外卖用户端（uni-app · Vue3）

苍穹外卖用户点餐端，基于 uni-app(Vue3) + Pinia + TypeScript，编译为微信小程序，对接 `sky-takeout-go` 后端的 `/user/*` 接口。同一套代码也可编译为 H5 用于浏览器联调。

## 技术栈

- **框架**：uni-app（Vue 3 + `<script setup>`）
- **构建**：Vite 5
- **状态**：Pinia
- **语言**：TypeScript
- **目标平台**：微信小程序（mp-weixin）/ H5

## 页面

| 页面 | 路径 | 说明 |
|------|------|------|
| 点餐 | `pages/index/index` | 分类导航 + 菜品/套餐 + 口味选择 + 购物车（tabBar） |
| 订单 | `pages/historyOrder/historyOrder` | 历史订单 + 催单/再来一单/取消（tabBar） |
| 我的 | `pages/my/my` | 用户信息 + 订单/地址入口 + 退出（tabBar） |
| 登录 | `pages/login/login` | 手机号 / 一键体验登录 |
| 确认订单 | `pages/order/order` | 选地址 + 备注 + 提交 |
| 支付 | `pages/pay/pay` | 模拟支付 |
| 下单成功 | `pages/success/success` | 结果页 |
| 订单详情 | `pages/details/details` | 订单详情 / 套餐详情（按 `type` 区分） |
| 地址管理 | `pages/address/address` | 列表 + 设默认 + 删除 + 选地址回传 |
| 地址编辑 | `pages/addOrEditAddress/addOrEditAddress` | 新增/编辑地址 |

## 本地开发

### H5（浏览器联调，最快）

```bash
cd frontend/user
npm install
npm run dev:h5
```

H5 开发服务器监听 `http://localhost:8083`，并将 `/user`、`/images` 代理到后端 `http://localhost:8080`（见 `src/manifest.json`）。

### 微信小程序

```bash
npm run dev:mp-weixin     # 监听编译，输出到 dist/dev/mp-weixin
npm run build:mp-weixin   # 生产构建，输出到 dist/build/mp-weixin
```

用微信开发者工具「导入项目」，选择 `dist/dev/mp-weixin`（或 `dist/build/mp-weixin`）目录。

> 小程序无法用相对路径访问后端，`src/api/config.ts` 中非 H5 平台使用 `http://localhost:8080`；
> 开发阶段请在微信开发者工具勾选「不校验合法域名」，正式发布需在小程序后台配置 request 合法域名。

启动前请确保后端服务已运行（项目根目录 `go run .`）。

## 目录结构

```
src/
├── api/        # 各模块接口封装 + uni.request 实例(request.ts) + 基础地址(config.ts)
├── stores/     # Pinia（user 登录态、cart 购物车）
├── utils/      # 工具（订单状态映射）
├── pages/      # 各页面（含点餐页的 FlavorPopup 口味弹层）
├── App.vue     # 全局样式与生命周期
├── main.ts     # createSSRApp 入口
├── manifest.json  # uni-app 应用配置（含 H5 代理、mp-weixin appid）
├── pages.json     # 页面与 tabBar 注册
└── uni.scss       # 全局主题变量
```
