# Lambda Post-Processor

AWS Lambda function for post-processing crypto stream events.

## Features

- Process events from Kafka (via SQS connector)
- Aggregate data from S3 archives
- Store processed events in DynamoDB
- Archive to S3 with lifecycle policies

## Deployment

### Using SAM

```bash
# Build
sam build

# Deploy
sam deploy --guided
```

### Using Serverless Framework

```bash
# Install dependencies
npm install

# Deploy
serverless deploy

# Deploy to specific stage
serverless deploy --stage prod --region us-west-2
```

### Manual Deployment

```bash
# Install dependencies
npm install --production

# Package
npm run package

# Upload function.zip to Lambda via AWS Console or CLI
aws lambda update-function-code \
  --function-name cryptostream-postprocess \
  --zip-file fileb://function.zip
```

## Local Testing

```bash
# Install AWS SAM CLI
# https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/install-sam-cli.html

# Invoke locally
sam local invoke PostProcessFunction --event test-event.json
```

## Environment Variables

- `DYNAMODB_TABLE`: DynamoDB table name for storing events
- `S3_BUCKET`: S3 bucket for archiving events

## Event Sources

1. **SQS Queue**: Kafka events via Kafka Connect SQS Sink
2. **S3 Events**: Triggered when new files are uploaded to archive bucket
3. **Direct Invocation**: For testing or batch processing

## Architecture

```
Kafka → Kafka Connect → SQS → Lambda → DynamoDB
                                     → S3
```

