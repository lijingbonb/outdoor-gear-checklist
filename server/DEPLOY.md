# 后端部署与回滚

后端是一个可执行文件，读当前目录下的 `.env`，监听 `PORT`（默认 3001）。接口说明见 [README.md](README.md)。

下面以现有的服务器为例：MySQL 跑在 Docker 容器 `gear-mysql` 里，库叫 `gear_checklist`，后端由 pm2 管理、名字是 `gear-api`，nginx 把 `/api/` 转给后端。

## 1. 构建（在开发机上）

```bash
cd server
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath \
  -ldflags "-s -w -X main.version=$(git rev-parse --short HEAD)" \
  -o bin/gear-api-linux-arm64 ./cmd/gear-api
```

服务器是 ARM64，所以用 `GOARCH=arm64`（在服务器上 `uname -m` 看到 `aarch64` 就是）。x86 机器换成 `GOARCH=amd64`。`CGO_ENABLED=0` 让它不依赖服务器上的任何库。

## 2. 从 Node.js 版切换（现有服务器）

线上文件先都别删，回滚要用。

### 2.1 备份数据库

```bash
docker exec gear-mysql sh -c 'exec mysqldump -uroot -p"$MYSQL_ROOT_PASSWORD" --single-transaction gear_checklist' \
  | gzip > /root/gear_checklist-$(date +%F-%H%M).sql.gz
```

### 2.2 上传

```bash
scp server/bin/gear-api-linux-arm64 <服务器>:/root/outdoor-gear-checklist/server/bin/gear-api
ssh <服务器> chmod +x /root/outdoor-gear-checklist/server/bin/gear-api
```

### 2.3 不影响线上，先试跑

沿用 `server/.env` 里的数据库账号和 **`JWT_SECRET`**；密钥必须保持不变，否则所有用户都会被登出。若连接串配置了 TLS，先检查 `sslcert` / `sslidentity` 的路径：Go 从进程工作目录解析相对路径，可能与原 Prisma 的目录不同，建议改为绝对路径。证书参数默认启用完整校验，具体模式和参数冲突规则见 [README.md](README.md#mysql-tls)。

```bash
cd /root/outdoor-gear-checklist/server

./bin/gear-api migrate            # 应输出：数据库已有所需的表，记为版本 1，现有表未改动
./bin/gear-api version

PORT=3003 ./bin/gear-api          # 和线上的 3002 并行，先确认没问题，Ctrl+C 停止
```

另开一个窗口验证：

```bash
curl -s localhost:3003/api/health                      # {"ok":true}

curl -s -X POST localhost:3003/api/auth/login \
  -H 'Content-Type: application/json' -d '{"email":"你的账号","password":"你的密码"}'
curl -s localhost:3003/api/sync -H "Authorization: Bearer <上面返回的 token>"
```

用浏览器里现有的登录状态也可以：开发者工具 → Application → Local Storage 里有一项 `token`，拿它去请求 3003 的 `/api/sync`，能拿到数据就说明旧凭证在新版本里照样有效。

### 2.4 切换

```bash
pm2 delete gear-api
cd /root/outdoor-gear-checklist/server
pm2 start bin/gear-api --name gear-api --interpreter none
pm2 save
```

`--interpreter none` 是告诉 pm2 这是个可执行文件，不要用 Node 去跑它。名字沿用 `gear-api`，所以之前保存的 pm2 开机自启不用重做。

### 2.5 验证

```bash
curl -s localhost:3002/api/health                      # 后端本身
curl -s http://<服务器>/api/health                      # 经过 nginx
pm2 logs gear-api --lines 20                           # 每个请求一行
```

然后在浏览器里登录一次，确认数据都在。

## 3. 回滚

```bash
pm2 delete gear-api
cd /root/outdoor-gear-checklist/server
pm2 start src/index.js --name gear-api
pm2 save
```

前提是服务器上旧版的文件（`src/`、`node_modules/`、`package.json`）还在。所以切换时不要删它们；确认新版本稳定运行几天之后再清理。

数据不用回滚，两个版本读写的是同一套表：

- Go 版没有改任何现有的表，只多建了一张记录版本的 `schema_migrations`，Node 版不认识它，互不影响。
- Go 版写入的数据，Node 版照样能读；登录凭证和密码哈希两边通用。

## 4. nginx

不需要改，`/api/` 指向 `127.0.0.1:3002` 保持原样。

有一处值得顺手补上：nginx 默认只允许 1 MB 的请求体，而后端允许 5 MB。数据多的用户一次推送可能被 nginx 挡下（413）。在 `location /api/` 里加一行：

```nginx
location /api/ {
    client_max_body_size 6m;
    proxy_pass http://127.0.0.1:3002;
    proxy_set_header Host $host;
    proxy_set_header X-Real-IP $remote_addr;
}
```

然后 `nginx -t && systemctl reload nginx`。

## 5. 新服务器首次部署

1. 装 MySQL 8.0.19 或更新，建库和账号（必须是 `utf8mb4`，否则中文乱码）：

   ```sql
   CREATE DATABASE gear_checklist CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
   CREATE USER 'gear'@'%' IDENTIFIED BY '<数据库密码>';
   GRANT ALL PRIVILEGES ON gear_checklist.* TO 'gear'@'%';
   ```

2. 把 `bin/gear-api` 和 `.env`（照着 `.env.example` 填）放到同一个目录，`JWT_SECRET` 用 `openssl rand -hex 32` 生成。
3. 在那个目录里执行 `./gear-api migrate`，再按 2.4 的写法用 pm2 启动。
4. nginx 照第 4 节配置，并把端口改成后端实际监听的。

## 6. 上线前检查

- **`.env` 里的 `JWT_SECRET` 没有变。**
- **每一个对外的域名**（包括走 HTTPS 的那个）在 nginx 里都有 `/api/` 的转发。少一个，那个域名下的登录和同步就会失败。
- **MySQL 的 3306 端口没有对公网开放。** 后端和 MySQL 在同一台机器上，用不到对外暴露；容器端口映射写成 `127.0.0.1:3306:3306`，或者用防火墙挡住。
- `pm2 save` 执行过，服务器重启后服务会自己起来。
