const express = require('express');
const auth = require('../middleware/auth');
const { pushData, pullData, softDelete } = require('../lib/merge');

const router = express.Router();

// 所有同步接口都需要登录
router.use(auth);

// GET /api/sync —— 拉取当前用户全部数据
router.get('/', async (req, res, next) => {
  try {
    const data = await pullData(req.userId);
    res.json(data);
  } catch (err) {
    next(err);
  }
});

// POST /api/sync —— 推送整份数据(按 UUID upsert + 后写者赢),返回合并后的权威数据
router.post('/', async (req, res, next) => {
  try {
    await pushData(req.userId, req.body || {});
    const data = await pullData(req.userId);
    res.json(data);
  } catch (err) {
    next(err);
  }
});

// POST /api/sync/delete —— 软删除指定 id(置 deletedAt),返回合并后的权威数据
router.post('/delete', async (req, res, next) => {
  try {
    await softDelete(req.userId, req.body || {});
    const data = await pullData(req.userId);
    res.json(data);
  } catch (err) {
    next(err);
  }
});

module.exports = router;
