# sky-takeout-go

苍穹外卖 Go 语言实现，基于 Gin + GORM + PostgreSQL + Redis。

- 管理端前端：Vue 3 + Vite + Element Plus + TypeScript（`frontend/admin`）
- 用户端前端：uni-app(Vue3) 微信小程序 + TypeScript（`frontend/user`）

## 技术栈

- **框架**: Gin
- **ORM**: GORM
- **数据库**: PostgreSQL 17
- **缓存**: Redis 7
- **认证**: JWT
- **WebSocket**: gorilla/websocket

## 快速启动

### 环境要求

- Go 1.26+
- PostgreSQL 17
- Redis 7

### 本地开发

```bash
# 1. 创建数据库
createdb sky_takeout_go

# 2. 初始化表结构和种子数据
psql -d sky_takeout_go -f db/migration.sql

# 3. 配置环境变量（可选，全部有默认值）
cp .env.example .env

# 4. 启动服务
go run main.go
```

服务启动后访问 `http://localhost:8080`。

默认管理员账号: `admin` / `123456`

### Docker Compose 一键启动

```bash
docker compose up -d
```

### 前端启动（管理端，开发环境）

```bash
# 需要 Node.js 18+
cd frontend/admin
npm install
npm run dev
```

管理端开发服务器监听 `http://localhost:8082`，并将 `/admin`、`/images`、`/ws` 代理到后端 `http://localhost:8080`。启动前请确保后端服务已运行。

详见 `frontend/admin/README.md`。

### 前端启动（用户端，开发环境）

```bash
# 需要 Node.js 18+
cd frontend/user
npm install
npm run dev:h5            # 浏览器联调，监听 8083
# 或编译微信小程序：npm run dev:mp-weixin，再用微信开发者工具导入 dist/dev/mp-weixin
```

用户端（uni-app 微信小程序）H5 模式监听 `http://localhost:8083`，代理 `/user`、`/images` 到后端。详见 `frontend/user/README.md`。

## 项目结构

按功能/领域分包（package-by-feature）。每个领域包内自带模型、数据访问、业务逻辑与 HTTP 接口；横切基础设施统一收敛到 `platform`，依赖装配集中在 `server`。

```
├── main.go                          # 入口：加载配置 → 连接 → 装配 server → 运行
├── db/
│   └── migration.sql                # 数据库建表与种子数据
├── frontend/admin/                  # Vue 3 + Vite + Element Plus 管理端
├── frontend/user/                   # uni-app(Vue3) 微信小程序用户端
├── internal/
│   ├── platform/                    # 横切基础设施（无业务逻辑）
│   │   ├── config/                  # 配置读取（显式 Load，非全局单例）
│   │   ├── database/                # PostgreSQL / Redis 连接（返回 error，注入使用）
│   │   ├── web/                     # 统一响应、错误码、分页、中间件、JSON 兼容类型
│   │   ├── auth/                    # JWT 签发/解析 + 鉴权中间件
│   │   ├── password/                # bcrypt 密码加密
│   │   ├── storage/                 # 文件存储抽象（Local / S3）
│   │   └── ws/                      # WebSocket Hub
│   ├── employee/                    # 员工领域
│   ├── category/                    # 分类领域
│   ├── dish/                        # 菜品领域
│   ├── setmeal/                     # 套餐领域
│   ├── cart/                        # 购物车领域
│   ├── user/                        # 用户与地址簿领域
│   ├── order/                       # 订单领域
│   ├── shop/                        # 店铺状态领域
│   ├── report/                      # 数据统计领域
│   ├── message/                     # 系统消息（占位）
│   ├── common/                      # 通用文件上传/下载
│   ├── server/                      # 依赖装配 + 路由注册（组合根）
│   └── test/                        # 集成测试辅助
├── http/                            # HTTP 测试文件
└── tests/                           # 集成测试
```

每个领域包通常包含：
- `<domain>.go`：领域模型 + 请求/响应类型
- `store.go`：数据访问（`*gorm.DB`，方法首参 `context.Context`）
- `service.go`：业务逻辑（依赖通过小接口在消费方定义）
- `handler.go`：gin 处理函数
- `routes.go`：路由注册

## 环境变量

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `POSTGRES_DSN` | `host=127.0.0.1 ... dbname=sky_takeout_go` | 数据库连接串 |
| `JWT_SECRET` | `sky-takeout-dev-secret` | JWT 签名密钥 |
| `EMPLOYEE_DEFAULT_PASSWORD` | `123456` | 新增员工默认密码 |
| `REDIS_ADDR` | `127.0.0.1:6379` | Redis 地址 |
| `REDIS_PASSWORD` | 空 | Redis 密码 |
| `REDIS_DB` | `0` | Redis 数据库编号 |
| `UPLOAD_DIR` | `./uploads` | 文件上传目录 |
| `IMAGE_BASE_URL` | `http://localhost:8080/images` | 图片访问基础 URL |

## API 概览

### 管理端 `/admin/*`

- 员工管理：登录、分页、新增、修改、状态、删除、改密
- 分类管理：新增、分页、修改、状态、删除、按类型查询
- 菜品管理：新增、分页、详情、修改、删除、批量删除、启售/停售
- 套餐管理：新增、分页、详情、修改、删除、批量删除、启售/停售
- 订单管理：分页、详情、接单、拒单、取消、派送、完成、统计
- 数据统计：今日概览、营业额、用户、订单统计、销量排名 Top10、经营报表（时段分析/支付方式/优惠统计/分类销量/菜品排名）
- 店铺状态：设置/查询营业状态
- 文件上传/下载：通用文件上传下载
- 系统消息：分页、未读数、已读标记
- Excel 导出：运营数据报表导出

### 用户端 `/user/*`

- 用户登录（微信模拟）
- 地址簿 CRUD
- 菜品/套餐浏览
- 购物车
- 下单、支付、取消、催单、再来一单

### WebSocket `/ws/:clientId`

- 管理端订单来单提醒（type=1）
- 用户端催单提醒（type=2）

## 运行测试

```bash
# 单元测试（无需数据库）
go test ./internal/platform/...

# 集成测试（需 PostgreSQL + Redis）
go test -tags=integration ./tests/...
```
