# sky-takeout-go

苍穹外卖 Go 语言实现，基于 Gin + GORM + PostgreSQL + Redis。

前端基于 Vue 2 + TypeScript（vue-typescript-admin-template）。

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

### 前端启动（开发环境）

```bash
# 需要 Node.js 16+（Node 17+ 需设置 OpenSSL 兼容）
cd frontend/vue
npm install
NODE_OPTIONS=--openssl-legacy-provider npm run serve
```

前端默认代理 `/api` 请求到 `http://localhost:8080`（后端地址），启动后访问 `http://localhost:8082`。

> **注意**: Node.js 17+ 需设置 `NODE_OPTIONS=--openssl-legacy-provider` 环境变量以兼容 webpack 4。

## 项目结构

```
├── main.go                          # 入口
├── db/
│   └── migration.sql                # 数据库建表与种子数据
├── frontend/vue/                    # Vue 2 + TypeScript 前端
├── internal/
│   ├── config/                      # 配置读取
│   ├── controller/                  # 控制器层
│   ├── database/                    # 数据库/Redis 连接
│   ├── dto/                         # 请求参数
│   ├── middleware/                   # 中间件（JWT、日志）
│   ├── model/                       # 数据模型
│   ├── repository/                  # 数据访问层
│   ├── router/                      # 路由注册
│   ├── service/                     # 业务逻辑层
│   ├── utils/                       # 工具包
│   │   ├── errorcode/               # 错误码
│   │   ├── jwt/                     # JWT 工具
│   │   ├── password/                # 密码加密
│   │   ├── response/                # 统一响应
│   │   └── storage/                 # 文件存储
│   ├── vo/                          # 响应结构
│   └── ws/                          # WebSocket
├── http/                            # HTTP 测试文件
└── tests/                           # 集成测试
```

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
go test ./internal/utils/...
```
