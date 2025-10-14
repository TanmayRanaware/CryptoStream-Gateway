const express = require('express');
const { body, param, validationResult } = require('express-validator');
const router = express.Router();
const { authenticateToken } = require('../middleware/auth');
const { setControlKey, getControlKey, publishControl } = require('../services/redis');
const { sendControlMessage } = require('../services/kafka');
const { recordControlCommand } = require('../services/metrics');
const logger = require('../utils/logger');

// Middleware to validate request
const validate = (req, res, next) => {
  const errors = validationResult(req);
  if (!errors.isEmpty()) {
    return res.status(400).json({ errors: errors.array() });
  }
  next();
};

// Pause a symbol
router.post(
  '/:symbol/pause',
  authenticateToken,
  param('symbol').isString().notEmpty(),
  body('reason').optional().isString(),
  validate,
  async (req, res) => {
    try {
      const { symbol } = req.params;
      const { reason } = req.body;

      // Set control key in Redis
      await setControlKey(`control:${symbol}:paused`, {
        paused: true,
        reason: reason || 'Manual pause',
        timestamp: Date.now(),
      });

      // Send control message to Kafka
      await sendControlMessage('pause_symbol', { symbol, reason });

      // Publish to Redis pub/sub
      await publishControl('control', { command: 'pause', symbol, reason });

      recordControlCommand('pause_symbol');

      logger.info(`Symbol paused: ${symbol}`, { reason });

      res.json({
        success: true,
        message: `Symbol ${symbol} paused`,
        symbol,
      });
    } catch (error) {
      logger.error('Error pausing symbol', error);
      res.status(500).json({ error: error.message });
    }
  }
);

// Resume a symbol
router.post(
  '/:symbol/resume',
  authenticateToken,
  param('symbol').isString().notEmpty(),
  validate,
  async (req, res) => {
    try {
      const { symbol } = req.params;

      // Remove control key from Redis
      await setControlKey(`control:${symbol}:paused`, {
        paused: false,
        timestamp: Date.now(),
      });

      // Send control message to Kafka
      await sendControlMessage('resume_symbol', { symbol });

      // Publish to Redis pub/sub
      await publishControl('control', { command: 'resume', symbol });

      recordControlCommand('resume_symbol');

      logger.info(`Symbol resumed: ${symbol}`);

      res.json({
        success: true,
        message: `Symbol ${symbol} resumed`,
        symbol,
      });
    } catch (error) {
      logger.error('Error resuming symbol', error);
      res.status(500).json({ error: error.message });
    }
  }
);

// Get symbol status
router.get('/:symbol/status', param('symbol').isString().notEmpty(), validate, async (req, res) => {
  try {
    const { symbol } = req.params;
    const status = await getControlKey(`control:${symbol}:paused`);

    res.json({
      symbol,
      paused: status ? status.paused : false,
      status: status || { paused: false },
    });
  } catch (error) {
    logger.error('Error getting symbol status', error);
    res.status(500).json({ error: error.message });
  }
});

// Get latest market data for a symbol
router.get('/:symbol/latest', param('symbol').isString().notEmpty(), validate, async (req, res) => {
  try {
    const { symbol } = req.params;
    const data = await getControlKey(`market:${symbol}:latest`);

    if (!data) {
      return res.status(404).json({ error: 'No data found for symbol' });
    }

    res.json({
      symbol,
      data: JSON.parse(data),
    });
  } catch (error) {
    logger.error('Error getting latest data', error);
    res.status(500).json({ error: error.message });
  }
});

module.exports = router;

