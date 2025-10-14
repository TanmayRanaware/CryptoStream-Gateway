const express = require('express');
const helmet = require('helmet');
const cors = require('cors');
const morgan = require('morgan');
const rateLimit = require('express-rate-limit');
require('dotenv').config();

const config = require('./config');
const logger = require('./utils/logger');
const metricsRouter = require('./routes/metrics');
const symbolsRouter = require('./routes/symbols');
const healthRouter = require('./routes/health');
const adminRouter = require('./routes/admin');
const { initializeRedis } = require('./services/redis');
const { initializeKafka } = require('./services/kafka');
const { initializeMetrics } = require('./services/metrics');

const app = express();

// Middleware
app.use(helmet());
app.use(cors());
app.use(express.json());
app.use(morgan('combined', { stream: { write: msg => logger.info(msg.trim()) } }));

// Rate limiting
const limiter = rateLimit({
  windowMs: 60 * 1000, // 1 minute
  max: 100, // 100 requests per minute
  message: 'Too many requests from this IP',
});
app.use('/api/', limiter);

// Initialize services
(async () => {
  try {
    await initializeRedis();
    await initializeKafka();
    initializeMetrics();
    logger.info('All services initialized');
  } catch (error) {
    logger.error('Failed to initialize services', error);
    process.exit(1);
  }
})();

// Routes
app.use('/health', healthRouter);
app.use('/metrics', metricsRouter);
app.use('/api/symbols', symbolsRouter);
app.use('/api/admin', adminRouter);

// Root endpoint
app.get('/', (req, res) => {
  res.json({
    service: 'CryptoStream Gateway Control API',
    version: '1.0.0',
    status: 'running',
  });
});

// Error handling
app.use((err, req, res, next) => {
  logger.error('Unhandled error', err);
  res.status(err.status || 500).json({
    error: {
      message: err.message || 'Internal Server Error',
      status: err.status || 500,
    },
  });
});

// 404 handler
app.use((req, res) => {
  res.status(404).json({
    error: {
      message: 'Not Found',
      status: 404,
    },
  });
});

// Start server
const PORT = config.port;
const server = app.listen(PORT, () => {
  logger.info(`API Control server listening on port ${PORT}`);
});

// Graceful shutdown
process.on('SIGTERM', () => {
  logger.info('SIGTERM received, shutting down gracefully');
  server.close(() => {
    logger.info('Server closed');
    process.exit(0);
  });
});

module.exports = app;

