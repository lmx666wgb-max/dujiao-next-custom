# 独角数卡定制版

**独角数卡定制版**是基于开源发卡系统 **Dujiao-Next v1.6.1** 二次开发的自建数字商品自动售货程序，支持卡密自动发货、订单管理、支付对接和后台运营，可用 Docker 一键部署在自己的服务器上。本仓库在上游能力之上做了界面定制和体验改造，当前自定义版本为 `v1.6.1-1`。

- 定位：独角数卡（Dujiao-Next）定制版，面向个人与小团队的自建发卡/自动售货系统
- 上游项目：<https://github.com/dujiao-next/dujiao-next>
- 本仓库：`lmx666wgb-max/dujiao-next-custom`
- 当前分支：`custom`

### 版本号规则

核心 3 段跟随上游底座，自定义发布序号放在预发布段：上游 `1.6.1` 的自定义版记作 `v1.6.1-1`，下一次自定义发布是 `v1.6.1-2`；上游升到 `1.6.2` 后重新从 `v1.6.2-1` 开始。这样既跟随上游，又不会和上游标签撞名。

## 本版本主要改动

- **到货提醒**：商品售罄时显示铃铛入口，登录用户点击即可订阅补货提醒；不弹二次确认页，直接显示单行提示。
- **补货邮件**：商品恢复库存后，后台巡检任务通过邮件服务向订阅账号发送一次邮件，成功后标记为已通知，避免重复发送。
- **售罄与有货视觉**：统一为低饱和红色售罄态和低饱和绿色有货态，使用胶囊标签、32px 入口和 44px 点击热区，商品图不再灰化。
- **商品详情购买栏**：移动端购买栏改为悬浮卡片，修复价格截断、页脚遮挡、暗色顶部白边和回顶按钮贴底问题。
- **主题与导航**：新增棱镜光圈主题切换动效，修复公告按钮切换闪烁，统一品牌标志圆角，优化移动端底部导航和安全区间距。
- **移动端体验**：新增购物车飞入、角标落地动画、列表返回定位、滚动恢复，以及订单和钱包分页的统一加载态与空态。
- **商品与店铺能力**：支持商品复制、商品/分类/文章的链接别名自动生成、后台顶栏按钮和店铺配置。
- **后台整理**：移除未使用的合规确认和广告代理模块及其路由、权限和依赖，版本检查与一键升级指向本仓库。

更完整的版本记录见 [版本更新](docs/版本更新.md)。

## 项目底座

- 后端：Go 1.26.5、Gin、GORM
- 数据库：SQLite（默认）或 PostgreSQL
- 队列与缓存：Redis、asynq（邮件巡检任务需要 Redis）
- 前端：Vue 3、Vite、TypeScript、Tailwind CSS
- 后台界面：shadcn-vue、reka-ui
- 部署：单二进制、内嵌前后端资源，默认端口 `8080`

项目结构保持上游的模块化单体设计，业务代码在 `internal/modules/`，前端在 `frontend/user/` 和 `frontend/admin/`，构建入口为 `cmd/server/`。

## 部署要求

- Linux 服务器（Ubuntu 22.04+ 或 Debian 12+ 均可）
- Docker 24+ 和 Docker Compose v2
- 至少 1 核 CPU、1GB 内存
- 已解析到服务器的域名（可选，建议配合 Nginx 和 HTTPS）
- 一个可用的 Redis 实例（到货提醒邮件巡检需要）

## Docker 部署

以下命令默认在项目根目录执行。

### 1. 获取代码

```bash
git clone -b custom ssh://git@ssh.github.com:443/lmx666wgb-max/dujiao-next-custom.git
cd dujiao-next-custom
```

如果服务器使用只读部署密钥，请先把公钥添加到仓库的部署密钥，不要复用本地写权限密钥。

### 2. 准备配置

```bash
cp config.yml.example config.yml
mkdir -p data/db data/uploads data/logs data/redis
```

至少修改以下配置：

```yaml
app:
  secret_key: "替换为随机长字符串"

jwt:
  secret: "替换为随机长字符串"

user_jwt:
  secret: "替换为另一个随机长字符串"

server:
  port: 8080

database:
  driver: sqlite
  dsn: ./db/dujiao.db

redis:
  enabled: true
  host: redis
  port: 6379

queue:
  enabled: true
  host: redis
  port: 6379

web:
  admin_path: "/admin"
```

如果需要补货邮件，再配置：

```yaml
email:
  enabled: true
  host: "smtp.example.com"
  port: 465
  username: "你的邮箱账号"
  password: "你的邮箱授权码"
  from: "你的发件地址"
  from_name: "站点名称"
  use_tls: false
  use_ssl: true
```

`config.yml` 包含密钥和邮箱密码，不要提交到 Git，也不要发给他人。

### 3. 构建镜像

```bash
docker build -t dujiao-next:local .
```

### 4. 启动 Redis 和应用

先创建独立网络：

```bash
docker network create dujiao-next
```

启动 Redis：

```bash
docker run -d \
  --name dujiao-next-redis \
  --network dujiao-next \
  --network-alias redis \
  --restart unless-stopped \
  -v "$PWD/data/redis:/data" \
  redis:7-alpine \
  redis-server --appendonly yes
```

启动应用：

```bash
docker run -d \
  --name dujiao-next \
  --network dujiao-next \
  --restart unless-stopped \
  -p 8080:8080 \
  -v "$PWD/config.yml:/app/config.yml:ro" \
  -v "$PWD/data/db:/app/db" \
  -v "$PWD/data/uploads:/app/uploads" \
  -v "$PWD/data/logs:/app/logs" \
  dujiao-next:local
```

### 5. 检查服务

```bash
docker logs -f dujiao-next
curl http://127.0.0.1:8080/health
```

浏览器访问：

- 前台：`http://服务器IP:8080/`
- 后台：`http://服务器IP:8080/admin/`

后台默认管理员账号和密码由 `config.yml` 的 `bootstrap` 配置决定，首次登录后请立即修改密码。

### 6. 配置反向代理

生产环境建议用 Nginx 或 Caddy 反向代理到 `127.0.0.1:8080`，并配置 HTTPS。不要把数据库、Redis 或 `config.yml` 暴露到公网。

## 升级与备份

升级前先备份数据库和上传文件：

```bash
cp -a data/db "data/db-backup-$(date +%Y%m%d-%H%M)"
cp -a data/uploads "data/uploads-backup-$(date +%Y%m%d-%H%M)"
```

拉取新代码并重新构建：

```bash
git pull --ff-only
docker build -t dujiao-next:local .
docker rm -f dujiao-next
# 按上面的 docker run 命令重新启动
```

数据库升级会在应用启动时自动执行迁移。升级前仍建议保留一份数据库副本。

## 本地开发

后端只启动接口：

```bash
go run ./cmd/server
```

前台热更新：

```bash
cd frontend/user
corepack enable
pnpm install
pnpm run dev
```

后台热更新：

```bash
cd frontend/admin
corepack enable
pnpm install
pnpm run dev
```

前端开发服务器会把 `/api`、`/uploads`、`/sitemap.xml` 和 `/robots.txt` 代理到 `localhost:8080`。

## 常见问题

**页面能打开但接口报错**

先检查访问域名是否在当前站点的允许主机列表中。局域网访问时，`config.yml` 的 `reseller.main_hosts` 需要包含实际访问 IP。

**到货提醒订阅成功但收不到邮件**

检查 `email.enabled` 是否为 `true`、邮件服务器地址和授权码是否正确，并确认 Redis 和后台巡检任务正常运行。邮件只发送一次，发送成功后不会重复发送。

**后台路径不是 `/admin`**

修改 `web.admin_path` 后需要重启应用；后台前端使用运行时路径，不需要重新构建。

## 许可证

本项目基于上游 Dujiao-Next 二次开发，遵循上游的 GPL-3.0 许可证。对外分发修改后的源码时，请同时遵守 GPL-3.0 的相应要求。
