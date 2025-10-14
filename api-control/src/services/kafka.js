const { Kafka } = require('kafkajs');
const config = require('../config');
const logger = require('../utils/logger');

let producer;
let kafka;

async function initializeKafka() {
  kafka = new Kafka({
    clientId: 'api-control',
    brokers: config.kafkaBrokers,
    retry: {
      initialRetryTime: 100,
      retries: 8,
    },
  });

  producer = kafka.producer();
  await producer.connect();
  logger.info('Kafka producer connected');
  return producer;
}

function getProducer() {
  if (!producer) {
    throw new Error('Kafka producer not initialized');
  }
  return producer;
}

async function sendControlMessage(command, payload) {
  const producer = getProducer();
  
  const message = {
    command,
    payload,
    timestamp: Date.now(),
  };

  await producer.send({
    topic: config.controlTopic,
    messages: [
      {
        key: command,
        value: JSON.stringify(message),
      },
    ],
  });

  logger.info(`Control message sent: ${command}`, payload);
}

async function disconnect() {
  if (producer) {
    await producer.disconnect();
    logger.info('Kafka producer disconnected');
  }
}

module.exports = {
  initializeKafka,
  getProducer,
  sendControlMessage,
  disconnect,
};

