const redis = require('redis');
const config = require('../config');
const logger = require('../utils/logger');

let client;

async function initializeRedis() {
  client = redis.createClient({
    url: config.redisUrl,
  });

  client.on('error', (err) => logger.error('Redis Client Error', err));
  client.on('connect', () => logger.info('Redis Client Connected'));

  await client.connect();
  return client;
}

function getClient() {
  if (!client) {
    throw new Error('Redis client not initialized');
  }
  return client;
}

async function setControlKey(key, value, ttl = 3600) {
  const client = getClient();
  await client.set(key, JSON.stringify(value), { EX: ttl });
}

async function getControlKey(key) {
  const client = getClient();
  const value = await client.get(key);
  return value ? JSON.parse(value) : null;
}

async function deleteControlKey(key) {
  const client = getClient();
  await client.del(key);
}

async function publishControl(channel, message) {
  const client = getClient();
  await client.publish(channel, JSON.stringify(message));
}

module.exports = {
  initializeRedis,
  getClient,
  setControlKey,
  getControlKey,
  deleteControlKey,
  publishControl,
};

