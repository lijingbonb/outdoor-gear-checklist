require('dotenv').config();
const express = require('express');
const cors = require('cors');

const authRoutes = require('./routes/auth');
const syncRoutes = require('./routes/sync');

const app = express();

app.use(cors()); // 开发期允许跨域;生产由 nginx 反代 /api,同源即可
app.use(express.json({ limit: '5mb' })); // 整份数据可能较大

app.get('/api/health', (req, res) => res.json({ ok: true }));

app.use('/api/auth', authRoutes);
app.use('/api/sync', syncRoutes);

// 统一错误处理
// eslint-disable-next-line no-unused-vars
app.use((err, req, res, next) => {
  console.error(err);
  res.status(500).json({ error: '服务器内部错误' });
});

const PORT = process.env.PORT || 3001;
app.listen(PORT, () => {
  console.log(`✅ API 服务已启动: http://localhost:${PORT}`);
});
