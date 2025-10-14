module.exports = {
  port: process.env.PORT || 3000,
  redisUrl: process.env.REDIS_URL || 'redis://localhost:6379',
  kafkaBrokers: (process.env.KAFKA_BROKERS || 'localhost:9092').split(','),
  controlTopic: process.env.CONTROL_TOPIC || 'control',
  jwtSecret: process.env.JWT_SECRET || 'your-secret-key',
  requireAuth: process.env.REQUIRE_AUTH === 'true',
  nodeEnv: process.env.NODE_ENV || 'development',
};

