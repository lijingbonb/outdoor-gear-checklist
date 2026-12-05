# 户外装备清单 —— 后端 API 服务

Express + Prisma + MySQL。与前端(React SPA,端口 3500)完全分离,通过 HTTP `/api/*` 通信。

## 快速开始

```bash
cd server
npm install

# 1) 配置环境变量
cp .env.example .env
#   编辑 .env,把 DATABASE_URL 改成你的 MySQL,JWT_SECRET 换成长随机串

# 2) 建表(在 MySQL 里创建 4 张表并生成 Prisma 客户端)
npx prisma migrate dev --name init

# 3) 启动(开发,自动重载)
npm run dev            # → http://localhost:3001
```

前置:需要一个可连的 **MySQL** 实例,并先建好一个空库(库名要和 `DATABASE_URL` 里一致)。

## 接口

| 方法 | 路径 | 鉴权 | 说明 |
|---|---|---|---|
| GET | `/api/health` | 否 | 健康检查 |
| POST | `/api/auth/register` | 否 | `{email,password}` → `{token,user}` |
| POST | `/api/auth/login` | 否 | `{email,password}` → `{token,user}` |
| GET | `/api/sync` | 是 | 拉取当前用户全部数据 |
| POST | `/api/sync` | 是 | 推送整份数据(按 UUID upsert + 后写者赢) |

鉴权:请求头带 `Authorization: Bearer <token>`。

## 冒烟测试

```bash
curl -X POST localhost:3001/api/auth/register -H 'Content-Type: application/json' \
  -d '{"email":"a@b.com","password":"123456"}'

TOKEN=<上一步返回的 token>

curl -X POST localhost:3001/api/sync -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"projects":[{"id":"p1","name":"五台山","updatedAt":"2026-07-01T00:00:00Z"}],"categories":[],"equipment":[]}'

curl localhost:3001/api/sync -H "Authorization: Bearer $TOKEN"

npx prisma studio     # 可视化查库
```

## 已知 v1 局限

- 无墓碑(tombstone)→ **删除不跨设备同步**(v2 再补)。
- 无 refresh token → token 7 天过期后需重新登录。
- 不发邮件 → 暂无邮箱验证 / 忘记密码(路线一,后续接事务邮件服务再加)。
