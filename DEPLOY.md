# 部署文档（户外装备清单）

本项目是一个**纯静态单页应用（SPA）**：构建后只产出 `dist/` 里的静态文件（`index.html` + `bundle.js`），不需要任何后端或数据库，丢给任意 Web 服务器即可访问。

> ⚠️ 数据存在浏览器本地 `localStorage`，**按设备/浏览器各存各的，不会跨设备同步**。
> 跨设备搬运请用应用内「数据 → 导出 JSON / 导入」。如需真正多端同步，需要另外接后端（不在本项目范围）。

---

## 一、本地构建

```bash
# 安装依赖（首次）
npm install

# 生产构建 —— 产物输出到 dist/
npm run build
```

构建完成后 `dist/` 目录：

| 文件 | 说明 | 体积 |
|------|------|------|
| `index.html` | 入口页面 | ~0.5 KB |
| `bundle.js` | 打包后的全部代码（已压缩） | ~726 KB（gzip 后 ≈ 208 KB） |
| `bundle.js.LICENSE.txt` | 第三方依赖许可声明 | ~2 KB |

> 本地预览开发版：`npm run dev`，访问 `http://localhost:3500/`（仅开发用，不要用于生产）。

---

## 二、部署方式（任选其一）

### 方式 A：nginx（推荐，适合自己的 VPS / 云服务器）

1. 上传 `dist/` 到服务器：
   ```bash
   scp -r dist/* 用户名@服务器IP:/var/www/gear-checklist/
   ```

2. 新建站点配置 `/etc/nginx/conf.d/gear.conf`：
   ```nginx
   server {
       listen 80;
       server_name 你的域名或服务器IP;
       root /var/www/gear-checklist;
       index index.html;

       # 开启 gzip：bundle.js 726K → 约 208K
       gzip on;
       gzip_types application/javascript text/css text/html;
       gzip_min_length 1024;

       # 静态资源长缓存（文件名变化才更新）
       location ~* \.(js|css)$ {
           expires 7d;
           add_header Cache-Control "public";
       }

       # SPA 兜底：未知路径回退到 index.html
       location / {
           try_files $uri $uri/ /index.html;
       }
   }
   ```

3. 校验并重载：
   ```bash
   nginx -t && systemctl reload nginx
   ```

4. （建议）上 HTTPS：
   ```bash
   certbot --nginx -d 你的域名
   ```

### 方式 B：Caddy（自动 HTTPS，最省心）

`/etc/caddy/Caddyfile`：
```
你的域名 {
    root * /var/www/gear-checklist
    encode gzip
    try_files {path} /index.html
    file_server
}
```
```bash
systemctl reload caddy
```

### 方式 C：快速本机/内网测试

```bash
cd dist
npx serve            # 或 npx http-server -p 8080
```
手机和电脑连同一局域网时，手机浏览器访问 `http://电脑IP:端口/` 即可测试移动端。

### 方式 D：托管平台（无需自己的服务器）

把 `dist/` 目录直接拖拽 / 关联仓库发布到：
- **Netlify**：拖 `dist/` 到部署区，或设置 Build command `npm run build`、Publish directory `dist`
- **Vercel**：Framework 选 Other，Output Directory 填 `dist`
- **GitHub Pages**：把 `dist/` 内容推到 `gh-pages` 分支

---

## 三、更新上线

改完代码后重新构建并覆盖即可：
```bash
npm run build
scp -r dist/* 用户名@服务器IP:/var/www/gear-checklist/
```
> 当前 `bundle.js` 文件名固定（未加内容哈希），更新后让用户**强制刷新（Ctrl/Cmd+Shift+R）**即可加载新版本；若已按方式 A 配了 `expires 7d`，可临时把缓存时间调短，或后续给打包加 `[contenthash]` 文件名实现自动失效。

---

## 四、移动端 / 多端说明

- 已适配响应式：桌面三栏布局；手机单栏 + 汉堡菜单（项目切换、分类管理），列表下方显示统计/饼图。
- 编辑交互为**单击即编辑**，触屏（安卓/iOS 浏览器）可正常使用。
- 已在 `index.html` 设置 `viewport`，支持各尺寸屏幕。
- 浏览器要求：Chrome/Edge 90+、Firefox 88+、Safari 14+。

---

## 五、技术栈速览

- React 19 + Webpack 5 + Babel 7
- Tailwind CSS 3（浅色高级单色 / OpenAI 风）
- Recharts（饼图）、lucide-react（图标）、sonner（Toast）
- 数据持久化：浏览器 `localStorage`
- 开发端口：`3500`（见 `webpack.config.js`）

最后更新：2026-06-29
