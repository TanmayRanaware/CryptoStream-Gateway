import ws from 'k6/ws';
import { check, sleep } from 'k6';
import { Counter, Trend } from 'k6/metrics';

// Custom metrics
const messagesReceived = new Counter('messages_received');
const connectionErrors = new Counter('connection_errors');
const e2eLatency = new Trend('e2e_latency', true);

// Stress test: gradually increase load beyond capacity
export const options = {
  scenarios: {
    stress: {
      executor: 'ramping-vus',
      startVUs: 0,
      stages: [
        { duration: '2m', target: 10000 },
        { duration: '3m', target: 20000 },
        { duration: '3m', target: 30000 },
        { duration: '3m', target: 40000 },
        { duration: '3m', target: 50000 },
        { duration: '3m', target: 60000 }, // Beyond capacity
        { duration: '3m', target: 70000 }, // Even more
        { duration: '5m', target: 0 },     // Ramp down
      ],
      gracefulRampDown: '1m',
    },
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
        // Ignore
      }
    });

    socket.on('error', () => {
      connectionErrors.add(1);
    });

    socket.setTimeout(() => {
      socket.close();
    }, (60 + Math.random() * 60) * 1000);
  });

  check(res, { 'connected': (r) => r && r.status === 101 });
  sleep(0.1);
}

