const express = require('express');
const router = express.Router();
const { getClient: getRedisClient } = require('../services/redis');
const { getProducer } = require('../services/kafka');

router.get('/liveness', (req, res) => {
  res.json({ status: 'ok' });
});

router.get('/readiness', async (req, res) => {
  const checks = {};
  let allHealthy = true;

  // Check Redis
  try {
    const redis = getRedisClient();
    await redis.ping();
    checks.redis = 'ok';
  } catch (error) {
    checks.redis = 'error';
    allHealthy = false;
  }

  // Check Kafka
  try {
    getProducer();
    checks.kafka = 'ok';
  } catch (error) {
    checks.kafka = 'error';
    allHealthy = false;
  }

  const status = allHealthy ? 200 : 503;
  res.status(status).json({
    status: allHealthy ? 'ready' : 'not ready',
    checks,
  });
});

module.exports = router;

