const express = require('express');
const auth = require('../middleware/auth');
const { pushData, pullData, softDelete } = require('../lib/merge');

const router = express.Router();


router.use(auth);


router.get('/', async (req, res, next) => {
  try {
    const data = await pullData(req.userId);
    res.json(data);
  } catch (err) {
    next(err);
  }
});


router.post('/', async (req, res, next) => {
  try {
    await pushData(req.userId, req.body || {});
    const data = await pullData(req.userId);
    res.json(data);
  } catch (err) {
    next(err);
  }
});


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
