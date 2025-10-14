const express = require('express');
const { body, validationResult } = require('express-validator');
const router = express.Router();
const { generateToken } = require('../middleware/auth');
const logger = require('../utils/logger');

// Validate request
const validate = (req, res, next) => {
  const errors = validationResult(req);
  if (!errors.isEmpty()) {
    return res.status(400).json({ errors: errors.array() });
  }
  next();
};

// Generate JWT token (for testing/demo purposes)
router.post(
  '/token',
  body('username').isString().notEmpty(),
  body('password').isString().notEmpty(),
  validate,
  (req, res) => {
    const { username, password } = req.body;

    // In production, validate against a database
    if (username === 'admin' && password === 'admin123') {
      const token = generateToken({ username, role: 'admin' });
      
      logger.info(`Token generated for user: ${username}`);
      
      res.json({
        success: true,
        token,
        expiresIn: '24h',
      });
    } else {
      res.status(401).json({ error: 'Invalid credentials' });
    }
  }
);

// Get system stats
router.get('/stats', (req, res) => {
  res.json({
    uptime: process.uptime(),
    memory: process.memoryUsage(),
    version: process.version,
    env: process.env.NODE_ENV,
  });
});

module.exports = router;

