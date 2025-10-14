import ws from 'k6/ws';
import { check, sleep } from 'k6';
import { Counter, Trend } from 'k6/metrics';

// Custom metrics
const messagesReceived = new Counter('messages_received');
const connectionErrors = new Counter('connection_errors');
const e2eLatency = new Trend('e2e_latency', true);

// Spike test: sudden load increase
export const options = {
  scenarios: {
    spike: {
      executor: 'ramping-vus',
      startVUs: 0,
      stages: [
        { duration: '1m', target: 1000 },   // Normal load
        { duration: '10s', target: 10000 }, // Spike!
        { duration: '3m', target: 10000 },  // Stay at spike
        { duration: '1m', target: 1000 },   // Back to normal
        { duration: '1m', target: 0 },      // Ramp down
      ],
      gracefulRampDown: '30s',
    },
  },
  thresholds: {
    'e2e_latency': ['p(99)<150'], // Allow higher latency during spike
    'connection_errors': ['count<100'],
  },
};

const SYMBOLS = ['BTC-USD', 'ETH-USD', 'SOL-USD', 'DOGE-USD'];
const WS_URL = __ENV.WS_URL || 'ws://localhost:8080/ws';

export default function () {
  const symbol = SYMBOLS[Math.floor(Math.random() * SYMBOLS.length)];
  const url = `${WS_URL}?symbol=${symbol}`;

  const res = ws.connect(url, {}, function (socket) {
    socket.on('message', (data) => {
      messagesReceived.add(1);
      try {
        const message = JSON.parse(data);
        if (message.ts) {
          e2eLatency.add(Date.now() - message.ts);
        }
      } catch (e) {
        // Ignore parse errors
      }
    });

    socket.on('error', () => {
      connectionErrors.add(1);
    });

    // Keep connection for 30-60 seconds
    socket.setTimeout(() => {
      socket.close();
    }, (30 + Math.random() * 30) * 1000);
  });

  check(res, { 'connected': (r) => r && r.status === 101 });
  sleep(0.1);
}

