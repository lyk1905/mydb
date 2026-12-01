# 南巷市集（Beego v2 + Directus 电商网站）

基于 **Go 语言 + Beego v2** 框架构建的电商网站项目，集成 **Directus Headless CMS REST API** 实现商品目录、分类、库存与订单管理，提供完整的服务端渲染（SSR）前端页面与 `/api/v1/*` JSON REST API。

## 仓库环境说明

当前仓库根目录为 `mydb`（Rust 实现的 MySQL 协议兼容数据库，提供 `Dockerfile` 与 `docker/mydb.cnf`，默认端口 `8738`），**仓库原有文件中未包含 Directus 配置**。因此本子项目 `beego-shop/` 自带了完整的 Directus 编排与初始化脚本：

- `docker-compose.yml`：一键启动 Directus 11 与 `beego-shop`（亦可选启用 `mydb` profile 将 MyDB 接入 compose 网络）。
- `directus/schema.sql`：MySQL/MyDB 兼容的 4 张核心表结构（`categories`、`products`、`orders`、`order_items`）。
- `directus/bootstrap.sh`：通过 Directus REST API 自动创建集合、外键关系并灌入示例商品数据。
- **双模式运行**：配置 `DIRECTUS_URL` 后自动连接 Directus REST API；未配置 Directus 时，默认以内置演示数据模式运行，方便本地开箱体验与测试。

## 项目结构

```text
beego-shop/
├── conf/
│   └── app.conf                # Beego 配置（端口、Session、Directus 环境变量映射）
├── controllers/
│   ├── base.go                 # 公共布局、Session 购物车、Flash 消息与错误处理
│   ├── home.go                 # 首页（分类、精选商品、最新上架、Directus 状态）
│   ├── product.go              # 商品列表（分类筛选/搜索/排序/分页）与商品详情
│   ├── cart.go                 # 购物车页面及增删改清空操作（支持表单与 AJAX）
│   ├── checkout.go             # 结账页与下单提交流程
│   ├── order.go                # 订单中心与订单确认详情页
│   └── api.go                  # /api/v1/* RESTful JSON 接口
├── directus/
│   ├── bootstrap.sh            # Directus 集合与示例数据初始化脚本
│   └── schema.sql              # 集合参考 DDL（categories/products/orders/order_items）
├── internal/
│   ├── config/config.go        # 环境变量与 Beego 配置加载
│   ├── directus/
│   │   ├── client.go           # Directus REST API 客户端（静态 Token / 登录自动续期）
│   │   ├── types.go            # 兼容 Directus/MySQL 字段类型的结构定义
│   │   └── client_test.go      # Directus 客户端单元测试（httptest mock）
│   ├── models/models.go        # 领域模型（Category/Product/Cart/Order）
│   └── service/
│       ├── store.go            # Store 接口、运费/价格计算、订单校验与工厂
│       ├── directus_store.go   # Directus 后端适配器
│       ├── demo_store.go       # 内置内存演示存储
│       └── store_test.go       # 业务层单元测试
├── routers/
│   └── router.go               # Beego 路由注册与自定义模板函数
├── static/
│   ├── css/style.css           # 响应式前端样式
│   └── js/app.js               # 数量步进器、AJAX 加入购物袋与 Toast 提示
├── views/                      # Beego HTML 模板（layout/home/products/detail/cart/checkout/orders）
├── app_test.go                 # Beego 全链路集成测试（SSR + Session 购物车 + 结账 + JSON API）
├── docker-compose.yml          # Directus + Beego 容器编排
├── Dockerfile                  # Go 应用镜像构建文件
├── .env.example                # 环境变量模板
├── go.mod / go.sum
└── main.go                     # 程序入口
```

## Directus 集成方式

### 1. 集合映射

| Directus 集合 | 用途 | 关键字段 |
| --- | --- | --- |
| `categories` | 商品分类 | `id`, `name`, `slug`, `description`, `sort`, `status` |
| `products` | 商品与库存 | `id`, `name`, `slug`, `sku`, `category` (M2O), `price`, `compare_price`, `stock`, `summary`, `description`, `material`, `origin`, `image`, `image_url`, `featured`, `status`, `accent_tone` |
| `orders` | 订单主表 | `id`, `order_no`, `customer_name`, `customer_email`, `customer_phone`, `shipping_address`, `payment_method`, `note`, `status`, `subtotal`, `shipping_fee`, `total_amount`, `date_created` |
| `order_items` | 订单明细 | `id`, `order` (M2O), `product` (M2O), `product_slug`, `product_name`, `unit_price`, `quantity`, `subtotal` |

### 2. 认证与容错特性

- **静态 Token**：设置 `DIRECTUS_TOKEN` 时自动附加 `Authorization: Bearer <token>`。
- **账号自动登录**：未设置 `DIRECTUS_TOKEN` 但配置了 `DIRECTUS_EMAIL` + `DIRECTUS_PASSWORD` 时，客户端会自动调用 `POST /auth/login` 获取并缓存访问令牌，并在 `401` 过期时自动重新登录重试。
- **MySQL / Directus 类型兼容**：内置 `FlexID`（兼容自增整数与 UUID）、`FlexFloat`（兼容 MySQL `DECIMAL` 返回的字符串数值）、`FlexBool`（兼容 `0/1` 与布尔值）与 `CategoryRef`（兼容展开对象与外键 ID）。
- **静态资源解析**：优先使用 `image_url`，若商品绑定了 Directus 文件 `image`，自动拼接 `DIRECTUS_PUBLIC_URL/assets/<file_id>`。

## 快速启动

### 方式一：本地直接运行（演示模式，无需提前启动 Directus）

```bash
cd beego-shop
go run .
```

访问：<http://127.0.0.1:8080>

### 方式二：连接已有的 Directus 实例

```bash
cd beego-shop
cp .env.example .env

# 1. 初始化 Directus 集合与示例商品（可选，如已有集合可跳过）
DIRECTUS_URL=http://127.0.0.1:8055 \
DIRECTUS_EMAIL=admin@example.com \
DIRECTUS_PASSWORD=admin-password \
./directus/bootstrap.sh

# 2. 启动 Beego 电商站点并连接 Directus
DIRECTUS_URL=http://127.0.0.1:8055 \
DIRECTUS_TOKEN=your-static-token \
SHOP_DATA_SOURCE=directus \
go run .
```

### 方式三：使用 Docker Compose 一键启动 Directus + Beego

```bash
cd beego-shop
docker compose up -d directus
# 等待 Directus 就绪后初始化集合与种子数据
./directus/bootstrap.sh
# 启动 Beego 电商前端
docker compose up -d --build beego-shop
```

如需在 Compose 中同时拉起本仓库的 MyDB 服务，可使用 `--profile mydb`，并在 `docker-compose.yml` 中将 Directus 的 `DB_CLIENT` 切换为 `mysql`（指向 `mydb:8738`）。

## 主要路由与接口

### Web 页面
- `GET /`：首页（精选推荐、分类入口、最新上架、数据源状态）
- `GET /products`：商品列表（支持 `?q=关键词&category=slug&sort=price_asc|price_desc|newest&page=1`）
- `GET /categories/:slug`：按分类浏览商品
- `GET /products/:slug`：商品详情与同分类推荐
- `GET /cart`、`POST /cart/add|update|remove|clear`：购物车管理
- `GET/POST /checkout`：填写收货信息、服务端核验库存与价格并下单
- `GET /orders`、`GET /orders/:order_no`：订单列表与订单确认页

### JSON API (`/api/v1`)
- `GET /api/v1/health`：服务与 Directus 连通性检查
- `GET /api/v1/categories`：分类列表
- `GET /api/v1/products`、`GET /api/v1/products/:slug`：商品查询与详情
- `GET /api/v1/cart`、`POST /api/v1/cart/items`、`PUT/DELETE /api/v1/cart/items/:product_id`：购物车 API
- `POST /api/v1/orders`、`GET /api/v1/orders/:order_no`：创建与查询订单

## 编译与测试

```bash
cd beego-shop
go build ./...
go vet ./...
go test -v -race ./...
```
