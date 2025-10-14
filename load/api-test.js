import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate, Trend } from 'k6/metrics';

// Custom metrics
const errorRate = new Rate('errors');
const apiLatency = new Trend('api_latency', true);

export const options = {
  scenarios: {
    api_load: {
      executor: 'ramping-vus',
      startVUs: 0,
      stages: [
        { duration: '1m', target: 50 },
        { duration: '3m', target: 100 },
        { duration: '2m', target: 0 },
      ],
    },
  },
  thresholds: {
    'http_req_duration': ['p(95)<500'],
    'errors': ['rate<0.01'],
  },
};

const API_BASE_URL = __ENV.API_URL || 'http://localhost:3000';
const SYMBOLS = ['BTC-USD', 'ETH-USD', 'SOL-USD', 'DOGE-USD'];

export default function () {
  const symbol = SYMBOLS[Math.floor(Math.random() * SYMBOLS.length)];

  // Test 1: Get symbol status
  {
    const start = Date.now();
    const res = http.get(`${API_BASE_URL}/api/symbols/${symbol}/status`);
    apiLatency.add(Date.now() - start);

    const success = check(res, {
      'status is 200': (r) => r.status === 200,
      'has symbol': (r) => JSON.parse(r.body).symbol === symbol,
    });
    errorRate.add(!success);
  }

  sleep(1);

  // Test 2: Get latest market data
  {
    const start = Date.now();
    const res = http.get(`${API_BASE_URL}/api/symbols/${symbol}/latest`);
    apiLatency.add(Date.now() - start);

    const success = check(res, {
      'status is 200 or 404': (r) => r.status === 200 || r.status === 404,
    });
    errorRate.add(!success);
  }

  sleep(1);

  // Test 3: Health check
  {
    const start = Date.now();
    const res = http.get(`${API_BASE_URL}/health/liveness`);
    apiLatency.add(Date.now() - start);

    const success = check(res, {
      'status is 200': (r) => r.status === 200,
    });
    errorRate.add(!success);
  }

  sleep(2);

  // Test 4: Pause/Resume (requires auth in production)
  if (Math.random() < 0.1) { // Only 10% of requests
    const action = Math.random() < 0.5 ? 'pause' : 'resume';
    const payload = action === 'pause' ? JSON.stringify({ reason: 'Load test' }) : null;
    
    const params = {
      headers: {
        'Content-Type': 'application/json',
      },
    };

    const start = Date.now();
    const res = http.post(`${API_BASE_URL}/api/symbols/${symbol}/${action}`, payload, params);
    apiLatency.add(Date.now() - start);

    // May fail if auth is required - that's okay
    check(res, {
      'status is 200 or 401': (r) => r.status === 200 || r.status === 401,
    });
  }

  sleep(3);
}

export function handleSummary(data) {
  return {
    'api-summary.json': JSON.stringify(data, null, 2),
  };
}

