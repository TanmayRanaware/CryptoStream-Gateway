import ws from 'k6/ws';
import { check, sleep } from 'k6';
import { Counter, Trend, Gauge } from 'k6/metrics';

// Custom metrics
const wsConnections = new Gauge('ws_connections');
const messagesReceived = new Counter('messages_received');
const connectionErrors = new Counter('connection_errors');
const messageLatency = new Trend('message_latency', true);
const e2eLatency = new Trend('e2e_latency', true);

// Test configuration
export const options = {
  scenarios: {
    // Scenario 1: Ramp up to 50k users
    ramp_to_50k: {
      executor: 'ramping-vus',
      startVUs: 0,
      stages: [
        { duration: '2m', target: 5000 },   // Ramp up to 5k
        { duration: '3m', target: 10000 },  // Ramp up to 10k
        { duration: '5m', target: 25000 },  // Ramp up to 25k
        { duration: '5m', target: 50000 },  // Ramp up to 50k
        { duration: '10m', target: 50000 }, // Stay at 50k
        { duration: '3m', target: 0 },      // Ramp down
      ],
      gracefulRampDown: '30s',
    },
  },
  thresholds: {
    // Success rate should be > 99%
    'checks': ['rate>0.99'],
    
    // 99th percentile latency should be < 100ms
    'e2e_latency': ['p(99)<100'],
    
    // 95th percentile should be < 50ms
    'e2e_latency': ['p(95)<50'],
    
    // Connection errors should be < 1%
    'connection_errors': ['count<500'],
    
    // Message receive rate
    'messages_received': ['count>1000000'],
  },
};

const SYMBOLS = ['BTC-USD', 'ETH-USD', 'SOL-USD', 'DOGE-USD'];
const WS_URL = __ENV.WS_URL || 'ws://localhost:8080/ws';

export default function () {
  // Select a random symbol
  const symbol = SYMBOLS[Math.floor(Math.random() * SYMBOLS.length)];
  const url = `${WS_URL}?symbol=${symbol}`;

  let messagesReceivedCount = 0;
  let connectionSuccessful = false;
  const startTime = Date.now();

  const res = ws.connect(url, {}, function (socket) {
    connectionSuccessful = true;
    wsConnections.add(1);

    socket.on('open', () => {
      console.log(`Connected to ${url}`);
    });

    socket.on('message', (data) => {
      messagesReceivedCount++;
      messagesReceived.add(1);

      try {
        const message = JSON.parse(data);
        
        // Calculate end-to-end latency
        if (message.ts) {
          const latency = Date.now() - message.ts;
          e2eLatency.add(latency);
        }

        // Calculate message processing latency
        const msgLatency = Date.now() - startTime;
        messageLatency.add(msgLatency);

        // Validate message structure
        check(message, {
          'has symbol': (m) => m.symbol !== undefined,
          'has type': (m) => m.type === 'tick' || m.type === 'trade',
          'has timestamp': (m) => m.ts > 0,
          'has version': (m) => m.v === 1,
        });

      } catch (e) {
        console.error('Failed to parse message:', e);
      }
    });

    socket.on('error', (e) => {
      console.error('WebSocket error:', e);
      connectionErrors.add(1);
    });

    socket.on('close', () => {
      wsConnections.add(-1);
      console.log(`Disconnected from ${url}. Received ${messagesReceivedCount} messages`);
    });

    // Keep connection open for 60-120 seconds
    const duration = 60 + Math.random() * 60;
    socket.setTimeout(() => {
      socket.close();
    }, duration * 1000);
  });

  check(res, {
    'connection established': (r) => connectionSuccessful,
  });

  if (!connectionSuccessful) {
    connectionErrors.add(1);
  }

  // Small sleep to prevent tight loop
  sleep(0.1);
}

export function handleSummary(data) {
  return {
    'summary.json': JSON.stringify(data, null, 2),
    'stdout': textSummary(data, { indent: ' ', enableColors: true }),
  };
}

function textSummary(data, options) {
  const indent = options.indent || '';
  const enableColors = options.enableColors || false;

  let summary = '\n';
  summary += `${indent}Test Summary:\n`;
  summary += `${indent}============\n\n`;

  // Scenarios
  for (const [name, scenario] of Object.entries(data.metrics)) {
    if (scenario.type === 'counter') {
      summary += `${indent}${name}: ${scenario.values.count}\n`;
    } else if (scenario.type === 'gauge') {
      summary += `${indent}${name}: ${scenario.values.value}\n`;
    } else if (scenario.type === 'trend') {
      summary += `${indent}${name}:\n`;
      summary += `${indent}  min: ${scenario.values.min.toFixed(2)}ms\n`;
      summary += `${indent}  avg: ${scenario.values.avg.toFixed(2)}ms\n`;
      summary += `${indent}  med: ${scenario.values.med.toFixed(2)}ms\n`;
      summary += `${indent}  max: ${scenario.values.max.toFixed(2)}ms\n`;
      summary += `${indent}  p90: ${scenario.values['p(90)'].toFixed(2)}ms\n`;
      summary += `${indent}  p95: ${scenario.values['p(95)'].toFixed(2)}ms\n`;
      summary += `${indent}  p99: ${scenario.values['p(99)'].toFixed(2)}ms\n`;
    }
  }

  // Checks
  if (data.root_group && data.root_group.checks) {
    summary += `\n${indent}Checks:\n`;
    for (const check of data.root_group.checks) {
      const passRate = ((check.passes / (check.passes + check.fails)) * 100).toFixed(2);
      summary += `${indent}  ✓ ${check.name}: ${passRate}% (${check.passes}/${check.passes + check.fails})\n`;
    }
  }

  return summary;
}

