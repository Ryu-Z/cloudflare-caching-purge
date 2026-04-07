# cloudflare-caching-purge

内部使用的 Cloudflare CDN 缓存清理平台，支持管理员/普通用户权限隔离、左侧导航、数据库化缓存清理配置中心、hostname/prefix 两类 purge、SQLite 审计日志、Docker Compose 启动，以及基于 `playwright-cli` 的前端自动化测试。

## 结论

- 后端使用 Go + SQLite，敏感配置从根目录 `.env` 读取，缓存清理配置、授权关系和用户账号存储在 SQLite。
- [backend/config.yaml](/Users/ryuliu/codex/aws-opensearch-ri/cloudflare-caching-purge/backend/config.yaml) 仅作为首次初始化种子数据来源；`purge_configs` 表已有数据后，以数据库为准。
- 前端使用 Vue 3 + Vite + Pinia + Axios，未登录默认跳转登录页，已登录后根据角色展示左侧导航。
- 前端 E2E 严格使用 `@playwright/cli` 命令流，不依赖 `@playwright/test`。
- 测试默认通过 `MOCK_CLOUDFLARE=true` 走 mock，不会直接请求真实 Cloudflare。

## 技术栈

- 后端：Go 1.25、标准库 HTTP、SQLite
- 前端：Vue 3、Vite、Pinia、Axios
- 数据库：SQLite
- 前端自动化：`@playwright/cli`
- 后端测试：`go test`
- 容器化：Docker、Docker Compose、Nginx

## 目录结构

```text
cloudflare-caching-purge/
├── .env.example
├── docker-compose.yml
├── README.md
├── backend/
│   ├── Dockerfile
│   ├── config.yaml
│   ├── config.example.yaml
│   ├── cmd/server
│   ├── internal/
│   ├── scripts/
│   └── tests/
├── frontend/
│   ├── Dockerfile
│   ├── nginx/
│   ├── src/
│   └── tests/
└── reports/
```

## 环境变量说明

根目录复制 `.env.example` 为 `.env`：

```bash
cp .env.example .env
```

如需初始化种子配置示例，可参考 [backend/config.example.yaml](/Users/ryuliu/codex/aws-opensearch-ri/cloudflare-caching-purge/backend/config.example.yaml)，再按实际域名、Cloudflare Zone ID 和通知配置生成自己的 [backend/config.yaml](/Users/ryuliu/codex/aws-opensearch-ri/cloudflare-caching-purge/backend/config.yaml)。

关键变量：

- `APP_PORT`：后端监听端口，默认 `8080`
- `JWT_SECRET`：JWT 签名密钥
- `ADMIN_USERNAME` / `ADMIN_PASSWORD`：管理员登录账号
- `SQLITE_PATH`：SQLite 文件路径
- `CONFIG_FILE`：初始化种子配置文件路径，默认建议使用 `./backend/config.yaml`
- `MOCK_CLOUDFLARE`：是否启用 mock，测试环境建议保持 `true`
- `MOCK_CLOUDFLARE_FORCE_ERROR`：mock 强制返回失败，便于演练错误路径
- `CLOUDFLARE_API_TOKEN`：真实 Cloudflare Bearer Token
- `CLOUDFLARE_API_BASE_URL`：Cloudflare API 地址
- `LARK_WEBHOOK_URL`：Lark 自定义机器人 webhook 地址，留空则不发送通知
- `LARK_SECRET`：机器人开启签名校验时填写
- `LARK_TITLE`：通知卡片标题
- `LARK_DASHBOARD_URL`：通知卡片上的跳转链接，可选
- `LARK_MENTION_USER_IDS`：逗号分隔的 Lark `user_id` 列表，可选

风险点：

- 生产环境切换 `MOCK_CLOUDFLARE=false` 前，必须确认 Token、Zone ID、出口网络、DNS、证书链、代理策略已经验证。
- 如果后续启动时出现依赖下载失败、API 超时、DNS 解析失败，不要直接假设一定是代理问题，优先检查网络连通性、DNS、出口策略、证书和 HTTP 代理设置。
- 如果判断像是代理问题，可尝试：

```bash
export HTTP_PROXY="http://10.104.225.59:8080"
export HTTPS_PROXY="http://10.104.225.59:8080"
```

同时检查 `NO_PROXY` 是否包含内网地址、Kubernetes Service 网段和常见本地域名。

## 配置模型说明

[backend/config.yaml](/Users/ryuliu/codex/aws-opensearch-ri/cloudflare-caching-purge/backend/config.yaml) 现在使用标准 YAML 写法，但默认只承担“初始化种子数据”的职责。系统启动时：

- 如果 `purge_configs` 为空，则把 `config.yaml` 中的域名、Zone ID、规则导入数据库
- 如果 `purge_configs` 已有数据，则运行期全部以数据库配置中心数据为准
- 服务每次启动都会读取 `config.yaml`，但只有数据库里 `purge_configs` 为空时才会执行导入；不会用文件内容覆盖已有数据库记录
- 管理员账号会通过 `ADMIN_USERNAME` / `ADMIN_PASSWORD` 自动写入 `users` 表并更新密码

数据库中的核心对象：

- `users`：账号信息，`role` 为 `admin` 或 `user`
- `purge_configs`：缓存清理配置，包含 `domain`、`zone_id`、`rule_name`、`rule_label`、`purge_type`
- `purge_config_permissions`：普通用户与缓存清理配置的授权关系

缓存规则结构仍然兼容原有模型：

- `hostname`：映射 Cloudflare `hosts`
- `prefix`：映射 Cloudflare `prefixes`
- `assets.example.com` 当前已将多语言缓存清理合并为一个按钮，对应一条 `prefix` 规则，单次同时清理 `/v3/_i18n` 和 `/i18n/release`
- `notification.lark` 支持 webhook、签名 secret、标题、dashboard 链接和 `mention_user_ids`

角色行为说明：

- 管理员：可查看全部缓存清理配置、左侧“配置中心”、账号管理、配置编辑能力
- 普通用户：只能在控制台看到被授权的缓存清理项，无法进入配置中心

通知行为说明：

- 每次执行缓存清理都会发送一条 Lark 通知
- 清理成功时发送绿色卡片，包含执行人、域名、规则、请求体和 Cloudflare 响应
- 清理失败时发送红色卡片，额外附带错误信息
- 通知发送失败不会影响主流程返回，避免因为 Lark 抖动阻断缓存清理

## 本地开发启动

### 1. 启动后端

```bash
cd backend
go mod download
go run ./cmd/server
```

### 2. 启动前端

```bash
cd frontend
npm install
npm run dev
```

访问：

- 前端：[http://127.0.0.1:5173](http://127.0.0.1:5173)
- 后端健康检查：[http://127.0.0.1:8080/healthz](http://127.0.0.1:8080/healthz)

数据库路径说明：

- 本地在 `backend` 目录直接启动时，默认数据库落在 `backend/data/app.db`
- 使用 `docker-compose` 启动时，数据库持久化到根目录 `data/app.db`

默认账号：

- 用户名：`admin`
- 密码：`admin123`

验证步骤：

```bash
sqlite3 backend/data/app.db '.tables'
sqlite3 backend/data/app.db 'select id,username,role from users;'
sqlite3 backend/data/app.db 'select id,domain,rule_name,purge_type from purge_configs;'
sqlite3 backend/data/app.db 'select config_id,username from purge_config_permissions;'
```

回滚方案：

- 若本次升级前已有旧数据库，建议先备份 `backend/data/app.db`
- 需要回滚时，可恢复 SQLite 文件并切回旧版本代码
- 若只是误改配置，可直接在配置中心修正，或删除对应数据库记录后重启

## Docker 启动方式

风险提示：

- `docker-compose up --build` 会拉取基础镜像并重新构建，生产网络出口、镜像仓库、证书和代理配置需要提前确认。
- 首次构建如果失败，优先排查 Docker daemon 网络、DNS、企业代理、镜像源可达性。

启动命令：

```bash
docker-compose up --build
```

验证命令：

```bash
curl -s http://127.0.0.1:8080/healthz | jq
curl -I http://127.0.0.1:5173
```

回滚方案：

- 本地验证失败时可直接 `docker-compose down`
- 如修改了 `.env` 或数据库内容，恢复到原值或恢复 SQLite 备份后重新启动

## 后端接口

- `POST /api/v1/auth/login`
- `GET /api/v1/auth/me`
- `GET /api/v1/domains`
- `POST /api/v1/purge`
- `GET /api/v1/logs?page=1&pageSize=10`
- `GET /api/v1/configs`
- `POST /api/v1/configs`
- `PUT /api/v1/configs/{id}`
- `DELETE /api/v1/configs/{id}`
- `POST /api/v1/users`
- `PUT /api/v1/users/{id}`
- `DELETE /api/v1/users/{id}`

前端页面说明：

- 左侧导航固定显示“控制台 / 操作日志”
- 仅管理员显示“配置中心”
- 控制台的缓存清理配置改为横向单行卡片，每条配置一行

统一返回结构：

```json
{
  "success": true,
  "message": "ok",
  "data": {}
}
```

## 前端测试执行方式

前端自动化测试使用 `playwright-cli` 命令流，脚本位于 [frontend/tests/cli](/Users/ryuliu/codex/aws-opensearch-ri/cloudflare-caching-purge/frontend/tests/cli)。

安装依赖：

```bash
cd frontend
npm install
npx playwright-cli --help
```

执行全部测试：

```bash
npm run test:e2e
npm run test:e2e:report
```

单独执行：

```bash
npm run test:e2e:login
npm run test:e2e:login:fail
npm run test:e2e:domains
npm run test:e2e:permissions
npm run test:e2e:purge:hostname
npm run test:e2e:purge:prefix
npm run test:e2e:logs
```

前端 HTML 报告位置：

- [frontend/tests/reports/frontend-test-report.html](/Users/ryuliu/codex/aws-opensearch-ri/cloudflare-caching-purge/frontend/tests/reports/frontend-test-report.html)
- [frontend/tests/reports/playwright-cli](/Users/ryuliu/codex/aws-opensearch-ri/cloudflare-caching-purge/frontend/tests/reports/playwright-cli)

## 后端测试执行方式

```bash
cd backend
export GOPROXY="${GOPROXY:-https://goproxy.cn,direct}"
go test ./...
bash scripts/go-test-report.sh
```

后端 HTML 报告位置：

- [reports/go-test-report.html](/Users/ryuliu/codex/aws-opensearch-ri/cloudflare-caching-purge/reports/go-test-report.html)

## 一键测试

项目根目录提供了一键测试脚本：

```bash
bash scripts/test-all.sh
```

脚本会自动执行：

- 后端 `go test ./...`
- 后端 HTML 报告生成
- 前端 `npm run build`
- 启动本地后端 `:8080`
- 启动本地前端 `:5173`
- 前端 `playwright-cli` 全量用例
- 前端 HTML 报告生成

风险点：

- 脚本会临时启动本地 `8080/5173` 端口，执行前确认端口未被其他服务占用
- 如果依赖下载或外网访问失败，优先检查 DNS、证书、出口策略、代理设置

回滚方案：

- 脚本退出时会自动关闭拉起的前后端进程
- 若异常中断，可手动结束对应 `go run ./cmd/server` 和 `vite` 进程

## Lark 通知配置

结论：

- 推荐优先通过环境变量注入 webhook 和 secret，避免把敏感信息写入仓库内配置文件
- 如果生产环境走容器或 Jenkins，建议在任务或 Secret 中注入 `LARK_WEBHOOK_URL`、`LARK_SECRET`

配置示例：

```bash
export LARK_WEBHOOK_URL="https://open.feishu.cn/open-apis/bot/v2/hook/xxxxx"
export LARK_SECRET="your-sign-secret"
export LARK_TITLE="Cloudflare 缓存清理通知"
export LARK_DASHBOARD_URL="https://grafana.example.com/d/cloudflare/cache-purge"
export LARK_MENTION_USER_IDS="ou_xxx,ou_yyy"
```

验证步骤：

1. 启动后端服务
2. 登录前端或直接调用 purge 接口触发一次缓存清理
3. 检查 Lark 群机器人是否收到消息
4. 检查后端日志是否存在 `send purge notification failed` 错误

验证命令：

```bash
curl -s -X POST http://127.0.0.1:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"admin123"}'
```

```bash
curl -s -X POST http://127.0.0.1:8080/api/v1/purge \
  -H 'Content-Type: application/json' \
  -H "Authorization: Bearer <token>" \
  -H "X-Request-Id: purge-test-001" \
  -d '{"domain":"www.example.com","ruleName":"purge-all"}'
```

风险点：

- 机器人 webhook 或 secret 配错时，缓存清理会成功但通知会失败，需要同时看接口返回和后端日志
- 生产环境如果访问 Lark webhook 超时，优先检查出口网络、DNS、代理、证书链和防火墙策略
- 如果调用外部 API 或下载依赖时出现连接失败、超时或 DNS 异常，不要直接假设一定要代理，先检查网络连通性、DNS、证书和出口策略
- 如果判断像是代理问题，可尝试：

```bash
export HTTP_PROXY="http://10.104.225.59:8080"
export HTTPS_PROXY="http://10.104.225.59:8080"
```

同时检查 `NO_PROXY` 是否包含内网地址、Kubernetes Service 网段和常见本地域名。

回滚方案：

- 需要紧急关闭通知时，清空 `LARK_WEBHOOK_URL` 后重启后端即可
- 若本次变更需要回退代码，可恢复 [backend/internal/service/purge_service.go](/Users/ryuliu/codex/aws-opensearch-ri/cloudflare-caching-purge/backend/internal/service/purge_service.go)、[backend/internal/bootstrap/app.go](/Users/ryuliu/codex/aws-opensearch-ri/cloudflare-caching-purge/backend/internal/bootstrap/app.go) 和 [backend/internal/config/config.go](/Users/ryuliu/codex/aws-opensearch-ri/cloudflare-caching-purge/backend/internal/config/config.go) 到变更前版本

## 测试执行记录

最近一次完整验证覆盖：

- 后端接口：
  - `POST /api/v1/auth/login`
  - `GET /api/v1/domains`
  - `POST /api/v1/purge`
  - `GET /api/v1/logs`
- 前端页面驱动场景：
  - 登录成功
  - 登录失败
  - 域名列表展示
  - hostname purge
  - prefix purge
  - 日志页面展示

最近一次生成的报告位置：

- 后端：
  - [reports/go-test-report.html](/Users/ryuliu/codex/aws-opensearch-ri/cloudflare-caching-purge/reports/go-test-report.html)
- 前端：
  - [frontend/tests/reports/frontend-test-report.html](/Users/ryuliu/codex/aws-opensearch-ri/cloudflare-caching-purge/frontend/tests/reports/frontend-test-report.html)
  - [frontend/tests/reports/playwright-cli/20260403-233246/index.html](/Users/ryuliu/codex/aws-opensearch-ri/cloudflare-caching-purge/frontend/tests/reports/playwright-cli/20260403-233246/index.html)

## playwright-cli 常见命令

```bash
npx playwright-cli list
npx playwright-cli close-all
npx playwright-cli kill-all
npx playwright-cli show
npx playwright-cli -s=debug open http://127.0.0.1:5173 --headed
```

## 问题定位思路

### 登录失败

- 检查 `.env` 中 `ADMIN_USERNAME`、`ADMIN_PASSWORD`
- 查看后端日志是否返回 `401`
- 浏览器开发者工具确认 `/api/v1/auth/login` 响应

### 域名规则不显示

- 检查 [backend/config.yaml](/Users/ryuliu/codex/aws-opensearch-ri/cloudflare-caching-purge/backend/config.yaml) 是否存在语法错误
- 验证 `/api/v1/domains` 是否返回正确数据
- 确认前端登录态是否过期

### purge 失败

- 检查 `MOCK_CLOUDFLARE` 是否按预期设置
- 真实环境确认 Zone ID、Token 权限、出口网络、DNS 和代理
- 查看 SQLite 日志表 `purge_logs`

验证命令：

```bash
sqlite3 data/app.db 'select id,operator,domain,rule_name,purge_type,status,created_at from purge_logs order by id desc limit 20;'
```

### 回滚方案

- mock 环境：恢复 `.env` 中的 mock 配置即可
- 真实环境：本项目只负责 purge，请在变更窗口内执行，并提前准备 Cloudflare 控制台人工校验手段
- 代码回滚：恢复 [backend/config.yaml](/Users/ryuliu/codex/aws-opensearch-ri/cloudflare-caching-purge/backend/config.yaml)、根目录 `.env`、对应镜像版本后重新部署
