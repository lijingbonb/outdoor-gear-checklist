const jwt = require('jsonwebtoken');

// 校验请求头 Authorization: Bearer <token>
// 通过则把 userId 挂到 req 上;失败返回 401
module.exports = function auth(req, res, next) {
  const header = req.headers.authorization || '';
  const token = header.startsWith('Bearer ') ? header.slice(7) : null;
  if (!token) {
    return res.status(401).json({ error: '未登录' });
  }
  try {
    const payload = jwt.verify(token, process.env.JWT_SECRET);
    req.userId = payload.userId;
    next();
  } catch (err) {
    return res.status(401).json({ error: '登录已失效,请重新登录' });
  }
};
