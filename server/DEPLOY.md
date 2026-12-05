# 后端部署指南(给服务器上的 AI 照做)

## 目标
把 `server/`(Express + Prisma + MySQL 的 API)部署到本服务器上线:
数据库用**现有的 Docker MySQL 容器**,后端常驻运行,通过 nginx 反向代理以 `/api/*` 对外,和前端静态站(`../dist/`)同源。

## 环境
- 代码:本项目,后端在 `server/` 目录,前端构建产物在 `../dist/`。
- 已有:Docker 里跑着 **MySQL**(本次要用)和 **Redis**(v1 用不到,见文末)。
- 需要:宿主机有 **Node.js 18+**(没有就装,或用 node 容器跑后端)。

---

## 步骤

### 1. 在 Docker MySQL 里建库 + 账号(必须 utf8mb4,否则中文乱码)
先 `docker ps` 找到 MySQL 容器名(记为 `<MYSQL>`),用 root 建库:
```bash
docker exec -i <MYSQL> mysql -uroot -p'<ROOT_PASS>' -e "
CREATE DATABASE IF NOT EXISTS gear_checklist CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE USER IF NOT EXISTS 'gear'@'%' IDENTIFIED BY '<DB_PASS>';
GRANT ALL PRIVILEGES ON gear_checklist.* TO 'gear'@'%';
FLUSH PRIVILEGES;"
```

### 2. 配置 server/.env
```bash
cd server
cp .env.example .env
```
编辑 `.env`:
- `JWT_SECRET` —— 长随机串,用 `openssl rand -hex 32` 生成一个填进去。
- `PORT=3001`
- `DATABASE_URL` —— **取决于后端怎么跑**,二选一:
  - **后端跑在宿主机**(pm2/node):要求 MySQL 容器把 3306 发布到宿主(`docker ps` 里能看到 `0.0.0.0:3306->3306`):
    `DATABASE_URL="mysql://gear:<DB_PASS>@127.0.0.1:3306/gear_checklist"`
  - **后端也做成容器**:把它接进 MySQL 所在的 docker 网络,host 用 MySQL 的**容器名/服务名**:
    `DATABASE_URL="mysql://gear:<DB_PASS>@<MYSQL>:3306/gear_checklist"`

### 3. 装依赖 + 建表
```bash
npm install
npx prisma migrate dev --name init     # 首次:生成迁移并在库里建出 4 张表
# 若在非交互/CI 环境报错,改用: npx prisma db push
```

### 4. 常驻运行(二选一)
- **pm2(最省事)**:
  ```bash
  npm i -g pm2
  pm2 start src/index.js --name gear-api
  pm2 save && pm2 startup      # 开机自启
  ```
- **Docker**:用 `node:20-alpine` 写个 Dockerfile(`CMD ["node","src/index.js"]`),`--env-file .env`,和 MySQL 同网络,映射 3001。

### 5. nginx 反向代理(前端 + API 同源)
```nginx
server {
    listen 80;
    server_name 你的域名;

    root /绝对路径/outdoor-gear-checklist/dist;   # 前端静态产物
    index index.html;

    location /api/ {
        proxy_pass http://127.0.0.1:3001;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
    location / {
        try_files $uri $uri/ /index.html;          # SPA 兜底
    }
}
```
建议顺手上 HTTPS:`certbot --nginx -d 你的域名`。

### 6. 验证
```bash
curl -s localhost:3001/api/health      # 应返回 {"ok":true}
curl -s -X POST localhost:3001/api/auth/register \
  -H 'Content-Type: application/json' -d '{"email":"a@b.com","password":"123456"}'
# 拿返回的 token,再测 GET/POST /api/sync
```

---

## 接口一览
| 方法 | 路径 | 鉴权 | 说明 |
|---|---|---|---|
| GET | `/api/health` | 否 | 健康检查 |
| POST | `/api/auth/register` | 否 | `{email,password}` → `{token,user}` |
| POST | `/api/auth/login` | 否 | 同上 |
| GET | `/api/sync` | 是(Bearer) | 拉取该用户全部数据 |
| POST | `/api/sync` | 是(Bearer) | 推送整份数据(按 UUID upsert + 后写者赢) |

## Redis
v1 **用不到**,不用配。将来可用于:JWT 吊销黑名单、登录限流(防爆破)、会话缓存。要用时再加。

## 安全红线
- **绝不把 MySQL 3306 暴露公网**,只在宿主/容器网络内连。
- `JWT_SECRET` 必须强随机,且 `.env` 不进版本库(已在 `.gitignore`)。
- 上 HTTPS。
