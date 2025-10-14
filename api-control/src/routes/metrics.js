const express = require('express');
const router = express.Router();
const { getRegister } = require('../services/metrics');

router.get('/', async (req, res) => {
  res.set('Content-Type', getRegister().contentType);
  res.end(await getRegister().metrics());
});

module.exports = router;

