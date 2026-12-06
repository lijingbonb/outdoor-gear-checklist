# 户外装备清单 —— 后端 API 服务

Go + MySQL。HTTP 和 SQL 基于标准库（`net/http`、`database/sql`），第三方依赖负责 MySQL 驱动、JWT、bcrypt、读取 `.env` 和 PKCS#12 客户端证书。编译出来是一个可执行文件，服务器上不再需要 Node。

六个接口保留原来 Node.js 版（Express + Prisma，见提交 `f4f1c97`）的正常请求协议、错误文案和数据库表结构，前端不用改。密码哈希和登录凭证可沿用；异常请求和事务处理的有意差异见下文。

## 快速开始

前置：Go 1.25 或更新；MySQL 8.0.19 或更新；先建一个空库，字符集 `utf8mb4`。

```bash
cd server
cp .env.example .env     # 改 DATABASE_URL 和 JWT_SECRET

go build -o bin/gear-api ./cmd/gear-api
./bin/gear-api migrate   # 建表
./bin/gear-api           # 启动 → http://localhost:3001
```

`migrate` 在空库上建出 5 张表；遇到老版本已经建好表的库，它只记一笔版本，不改动任何表。

## 命令

| 命令 | 作用 |
|---|---|
| `gear-api`（等同 `gear-api serve`） | 启动 API 服务 |
| `gear-api migrate` | 建表或升级表结构，做完就退出 |
| `gear-api version` | 打印版本号 |

## 配置（`.env`）

| 变量 | 必填 | 说明 |
|---|---|---|
| `DATABASE_URL` | 是 | `mysql://用户:密码@主机:端口/库名`，和 Prisma 时的格式一样；密码里的特殊字符要按 URL 规则转义 |
| `JWT_SECRET` | 是 | 签发登录凭证的密钥。**换掉它，所有用户都会被登出** |
| `PORT` | 否 | 监听端口，默认 `3001` |

两个必填项缺任何一个，服务启动时直接报错退出。已经在环境变量里的值优先于 `.env` 里的。

### MySQL TLS

`DATABASE_URL` 支持原 Prisma 连接串的 `sslcert`（PEM CA）、`sslidentity`（PKCS#12 客户端证书）、`sslpassword` 和 `sslaccept`。`sslrootcert` 是 `sslcert` 的别名。证书路径中的特殊字符需要 URL 编码；相对路径以进程工作目录为基准，迁移时建议使用绝对路径。

| 参数 | 行为 |
|---|---|
| 未设置 TLS 参数 | 明文连接，保持原本地连接行为 |
| `sslmode=disable` / `ssl=false` | 禁用 TLS |
| `sslmode=prefer` | 优先 TLS，不校验证书；服务器不支持时允许明文回退 |
| `sslmode=require` / `ssl=true` | 必须加密，不校验服务器证书 |
| `sslmode=verify-ca` | 校验 CA 链和有效期，不校验主机名 |
| `sslmode=verify-full` | 校验 CA 链、有效期和主机名 |
| `sslaccept=strict` | 强制完整证书校验；不允许明文回退 |
| `sslaccept=accept_invalid_certs` | 允许无效证书，只保证加密 |

只配置证书参数或 `sslaccept` 时也会启用 TLS，默认完整校验；显式允许无效证书时除外。自定义 CA 会加入系统信任根，客户端 PKCS#12 支持旧 RC2、现代 AES 和 PBMAC1 格式。互相矛盾的参数、损坏的证书或错误的证书密码会在启动时失败，不会悄悄降级。

Go 兼容 Windows MySQL 的表名折叠；在 Linux 等区分表名大小写的实例上仍要求使用原 Prisma 表名。

## 接口

| 方法 | 路径 | 鉴权 | 说明 |
|---|---|---|---|
| GET | `/api/health` | 否 | 健康检查，返回 `{"ok":true}` |
| POST | `/api/auth/register` | 否 | `{email,password}` → `{token,user:{id,email}}` |
| POST | `/api/auth/login` | 否 | `{email,password}` → `{token,user:{id,email}}` |
| GET | `/api/sync` | 是 | 拉取当前用户全部未删除的数据 |
| POST | `/api/sync` | 是 | 推送整份数据，返回合并后的数据 |
| POST | `/api/sync/delete` | 是 | 软删除指定的 id，返回删除后的数据 |

鉴权方式：请求头 `Authorization: Bearer <token>`。登录凭证 7 天有效，没有续期，过期后要重新登录。

带请求体的请求要声明 `Content-Type: application/json`，否则请求体不会被读取（和原来 Express 的默认行为一样）。

出错的响应一律是 `{"error":"说明"}`：

| 情况 | 状态码 | `error` |
|---|---|---|
| 注册时邮箱不合法 | 400 | 邮箱格式不正确 |
| 注册时密码不足 6 位 | 400 | 密码至少 6 位 |
| 邮箱已注册 | 409 | 该邮箱已注册 |
| 登录时邮箱或密码的格式不对 | 400 | 邮箱或密码格式不正确 |
| 邮箱不存在，或密码错误 | 401 | 邮箱或密码错误 |
| 没带凭证 | 401 | 未登录 |
| 凭证无效或已过期 | 401 | 登录已失效,请重新登录 |
| 路径或请求方法不存在 | 404 | 接口不存在 |
| 推送的请求体读不了 | 400 / 413 | 说明原因，例如 请求体不是合法的 JSON、请求体过大（上限 5 MB） |

## 同步规则

- 每行数据按 `id` 判断是新增还是更新。推送的 `updatedAt` 不早于库里已有的值才覆盖，时间相等也会覆盖。
- 只能写自己的数据：项目归登录的用户；分类和装备只能挂在本次推送里的、且属于本人的项目下；收藏库按用户归属。动到别人的行会被跳过。
- 删除是打标记：把 `deletedAt` 设为当前时间。之后再推送这一行，不管 `updatedAt` 多新，都不会让它复活。
- 项目的 `createdAt` 只在第一次写入时生效，之后不再变。
- 拉取的结果按 id 排序。原来没有指定排序，MySQL 实际返回的也是这个顺序（对照测试验证过）。

## 字段值转换

有效对象里的字段尽量保留原来的 JavaScript 转换规则。数据库的长度、字符编码和外键约束仍然生效，非法行会使整次事务回滚。常见转换如下：

| 推送的值 | 入库的值 |
|---|---|
| `"1.5"`、`" 2 "`、`"0x10"`、`true`、`[5]` | 1.5、2、16、1、5 |
| `"abc"`、`"Infinity"`、`"undefined"`、对象、`[1,2]`（转不成数字） | `NULL` |
| 缺少、或为 `null` 的名称 | “未命名项目 / 未命名分类 / 未命名装备” |
| 对象当字符串用 | `"[object Object]"` |
| 数组当字符串用 | 逗号连接的各项 |
| 缺少 id | 字符串 `"undefined"` |
| 缺少、或无法解析的时间 | 服务器当前时间 |

这套规则在 `internal/jscompat` 里逐条模拟，每一条都用真实的 Node.js 验证过。

## 和 Node.js 版不一样的地方

正常使用感觉不到，只影响异常请求和运维：

- **一次推送是一个事务**：要么全部生效，要么全部不生效。原来是逐行提交，中途出错会留下写了一半的数据。
- **读不了的请求体返回 400 或 413，并且一行都不写**：JSON 不合法、不是对象或数组、超过 5 MB、数组元素不是对象。原来前三种都是 500。数组元素不是对象时，原来的行为是：`null` 报 500，数字或字符串被当成一行、id 记为 `"undefined"`。
- **一次推送最多 9361 个项目**，超出的返回 400。原来没有这个上限。
- **启动时检查配置**：缺 `JWT_SECRET` 或 `DATABASE_URL` 直接报错退出。原来能启动，但每个请求都失败。
- **两人同时注册同一邮箱**：后到的得到 409。原来偶发 500。
- **未知的路径或请求方法**：返回 JSON 格式的 404。原来是 HTML 页面。
- **新增**：每个请求在日志里记一行（方法、路径、状态码、耗时、用户 id）；收到退出信号时，先处理完手上的请求再退出。

## 测试

```bash
go test ./...      # 单元测试，不需要数据库，包含真实本地 TLS 握手
go vet ./...
```

集成测试会清空表里的数据，所以必须使用独立测试库，且库名里必须带 `test`，否则它拒绝运行。显式指定 `integration` 或 `parity` 标签却缺少所需环境变量时，测试会失败，避免把没跑过的测试误报为通过。

```bash
GEAR_TEST_DATABASE_URL='mysql://用户:密码@主机:3306/库名带_test' \
  go test -tags=integration -count=1 ./internal/api/
```

`internal/parity/` 把同一串请求依次发给 Node.js 旧版和 Go 版，逐步比对状态码和返回内容，并单独检查已记录的差异。准备两个独立测试库：用 `npx prisma db push --skip-generate` 初始化 Node 库，用 `gear-api migrate` 初始化 Go 库。两个后端使用同一个测试用 `JWT_SECRET`，分别监听不同端口。Node 基线使用 24：本地 Node 18.20.8 在旧 bcryptjs 处理未配对 Unicode 代理项密码时会崩溃。

```bash
PARITY_NODE_URL=http://127.0.0.1:3101 \
PARITY_GO_URL=http://127.0.0.1:3102 \
PARITY_JWT_SECRET=local-test-secret \
PARITY_RUN=r1 PARITY_NUM=91001 \
  go test -tags=parity -count=1 -v ./internal/parity
```

第一轮通过后，停止两个后端，对 Prisma 建的库执行一次 `gear-api migrate`，然后交换两个后端的数据库并重启。第二轮设置 `PARITY_RUN=r2`、`PARITY_NUM=91002` 和 `PARITY_PREV_EMAIL=parity-r1-a@example.com`，再运行同一测试。它会先登录第一轮账号并比较已有数据，验证两边创建的密码哈希、数据和登录凭证可以互通。复用测试库再次运行时，要同时更换 `PARITY_RUN` 和 `PARITY_NUM`，避免 ID 冲突。

仓库的 `.github/workflows/backend.yml` 自动执行单元测试、静态检查、真实 MySQL 集成测试、两轮数据库交换对照和 Linux ARM64 构建。

## 目录

```
server/
├── cmd/gear-api/            入口：serve / migrate / version
├── internal/
│   ├── api/                 路由、CORS、登录校验、6 个接口（含集成测试）
│   ├── auth/                凭证的签发与校验、密码哈希
│   ├── config/              读取 .env，转换连接串
│   ├── db/                  连接池、migrate；migrations/0001_init.sql
│   ├── jscompat/            模拟 JavaScript 的隐式类型转换
│   ├── store/               全部 SQL
│   └── parity/              新旧对照测试
├── go.mod
└── .env.example
```

部署和回滚见 [DEPLOY.md](DEPLOY.md)。

## 以后改表结构

在 `internal/db/migrations/` 里新增一个 `0002_名称.sql`，重新编译，在服务器上跑一次 `gear-api migrate`。已经上线过的文件不要改，只新增。
