const AWS = require('aws-sdk');

const dynamodb = new AWS.DynamoDB.DocumentClient();
const s3 = new AWS.S3();

const TABLE_NAME = process.env.DYNAMODB_TABLE || 'crypto-stream-events';
const BUCKET_NAME = process.env.S3_BUCKET || 'crypto-stream-archive';

/**
 * Lambda handler for post-processing crypto stream events
 * Triggered by Kafka via EventBridge or S3 events
 */
exports.handler = async (event) => {
  console.log('Event received:', JSON.stringify(event, null, 2));

  try {
    const results = [];

    // Handle different event sources
    if (event.Records) {
      // S3 or SQS event
      for (const record of event.Records) {
        if (record.s3) {
          // S3 event
          const result = await processS3Event(record);
          results.push(result);
        } else if (record.body) {
          // SQS event (from Kafka connector)
          const message = JSON.parse(record.body);
          const result = await processMarketData(message);
          results.push(result);
        }
      }
    } else if (event.detail) {
      // EventBridge event
      const result = await processMarketData(event.detail);
      results.push(result);
    } else if (event.symbol) {
      // Direct invocation
      const result = await processMarketData(event);
      results.push(result);
    }

    return {
      statusCode: 200,
      body: JSON.stringify({
        message: 'Processing completed',
        processed: results.length,
        results,
      }),
    };
  } catch (error) {
    console.error('Error processing event:', error);
    return {
      statusCode: 500,
      body: JSON.stringify({
        message: 'Processing failed',
        error: error.message,
      }),
    };
  }
};

/**
 * Process S3 event - aggregate data from archived files
 */
async function processS3Event(record) {
  const bucket = record.s3.bucket.name;
  const key = decodeURIComponent(record.s3.object.key.replace(/\+/g, ' '));

  console.log(`Processing S3 object: ${bucket}/${key}`);

  try {
    const data = await s3.getObject({ Bucket: bucket, Key: key }).promise();
    const content = data.Body.toString('utf-8');
    const lines = content.split('\n').filter(line => line.trim());

    const aggregates = {};
    
    for (const line of lines) {
      try {
        const event = JSON.parse(line);
        if (event.symbol) {
          if (!aggregates[event.symbol]) {
            aggregates[event.symbol] = {
              symbol: event.symbol,
              count: 0,
              totalVolume: 0,
              minPrice: Infinity,
              maxPrice: -Infinity,
            };
          }

          aggregates[event.symbol].count++;
          
          if (event.price) {
            aggregates[event.symbol].minPrice = Math.min(aggregates[event.symbol].minPrice, event.price);
            aggregates[event.symbol].maxPrice = Math.max(aggregates[event.symbol].maxPrice, event.price);
          }

          if (event.size) {
            aggregates[event.symbol].totalVolume += event.size;
          }
        }
      } catch (parseError) {
        console.warn('Failed to parse line:', parseError);
      }
    }

    // Store aggregates in DynamoDB
    for (const [symbol, agg] of Object.entries(aggregates)) {
      await storeToDynamoDB({
        ...agg,
        type: 'aggregate',
        source: key,
        processedAt: Date.now(),
      });
    }

    return {
      bucket,
      key,
      aggregates: Object.keys(aggregates).length,
    };
  } catch (error) {
    console.error(`Error processing S3 object ${key}:`, error);
    throw error;
  }
}

/**
 * Process individual market data event
 */
async function processMarketData(data) {
  console.log('Processing market data:', data);

  // Enrich data
  const enriched = {
    ...data,
    processedAt: Date.now(),
    processedBy: 'lambda-postprocess',
  };

  // Calculate additional metrics
  if (data.type === 'trade' && data.price && data.size) {
    enriched.value = data.price * data.size;
  }

  if (data.type === 'tick' && data.bid && data.ask) {
    enriched.spread = data.ask - data.bid;
    enriched.spreadPercent = ((data.ask - data.bid) / data.bid) * 100;
  }

  // Store in DynamoDB
  await storeToDynamoDB(enriched);

  // Archive to S3 (batch for efficiency in production)
  await archiveToS3(enriched);

  return {
    symbol: data.symbol,
    type: data.type,
    processed: true,
  };
}

/**
 * Store event in DynamoDB
 */
async function storeToDynamoDB(data) {
  const params = {
    TableName: TABLE_NAME,
    Item: {
      pk: `${data.symbol}#${data.type}`,
      sk: data.ts || Date.now(),
      ...data,
      ttl: Math.floor(Date.now() / 1000) + (30 * 24 * 60 * 60), // 30 days TTL
    },
  };

  try {
    await dynamodb.put(params).promise();
    console.log(`Stored to DynamoDB: ${data.symbol}`);
  } catch (error) {
    console.error('DynamoDB error:', error);
    throw error;
  }
}

/**
 * Archive event to S3
 */
async function archiveToS3(data) {
  const date = new Date();
  const key = `events/${date.getFullYear()}/${(date.getMonth() + 1).toString().padStart(2, '0')}/${date.getDate().toString().padStart(2, '0')}/${data.symbol}/${Date.now()}.json`;

  const params = {
    Bucket: BUCKET_NAME,
    Key: key,
    Body: JSON.stringify(data),
    ContentType: 'application/json',
  };

  try {
    await s3.putObject(params).promise();
    console.log(`Archived to S3: ${key}`);
  } catch (error) {
    console.error('S3 error:', error);
    // Don't throw - archiving is not critical
  }
}

