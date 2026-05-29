# 苍穹外卖管理端（Vue 3）

苍穹外卖管理端前端，基于 Vue 3 + Vite + Element Plus + TypeScript 重写，对接 `sky-takeout-go` 后端的 `/admin/*` 接口。

## 技术栈

- **框架**：Vue 3.5（`<script setup>` + Composition API）
- **构建**：Vite 6
- **UI**：Element Plus 2.9
- **状态**：Pinia
- **路由**：Vue Router 4
- **图表**：ECharts 5
- **HTTP**：axios
- **语言**：TypeScript

## 功能模块

| 模块 | 路由 | 对接接口 |
|------|------|---------|
| 登录 | `/login` | `/admin/employee/login` |
| 工作台 | `/dashboard` | `/admin/workspace/*` + WebSocket 来单/催单提醒 |
| 订单管理 | `/order` | `/admin/order/*` |
| 分类管理 | `/category` | `/admin/category/*` |
| 菜品管理 | `/dish` | `/admin/dish/*` |
| 套餐管理 | `/setmeal` | `/admin/setmeal/*` |
| 数据统计 | `/statistics` | `/admin/report/*`（图表 + Excel 导出） |
| 员工管理 | `/employee` | `/admin/employee/*` |
| 通知中心 | `/inform` | `/admin/messages/*` |

## 本地开发

```bash
cd frontend/admin
npm install
npm run dev
```

开发服务器监听 `http://localhost:8082`，并将 `/admin`、`/images`、`/ws` 代理到后端 `http://localhost:8080`（见 `vite.config.ts`）。

启动前请确保后端服务已运行（项目根目录 `go run .`）。

默认管理员账号：`admin` / `123456`。

## 构建

```bash
npm run build      # 类型检查 + 生产构建，输出到 dist/
npm run preview    # 预览构建产物
npm run type-check # 仅类型检查
```

## 目录结构

```
src/
├── api/            # 各模块接口封装 + axios 实例(request.ts)
├── components/     # 通用组件（分页、空状态、图片上传、图表、标题栏）
├── composables/    # 组合式函数（useOrderSocket：WebSocket 实时提醒）
├── layout/         # 布局（侧边栏 + 顶栏 + 修改密码/营业状态）
├── router/         # 路由与登录守卫
├── stores/         # Pinia（user：登录态持久化）
├── styles/         # 全局样式与主题变量
├── utils/          # 工具（时间/金额格式化、订单状态映射、日期范围）
└── views/          # 各业务页面
```
