const promClient = require('prom-client');

const register = new promClient.Registry();

const httpRequestDuration = new promClient.Histogram({
  name: 'api_control_http_request_duration_seconds',
  help: 'Duration of HTTP requests in seconds',
  labelNames: ['method', 'route', 'status'],
  registers: [register],
});

const httpRequestTotal = new promClient.Counter({
  name: 'api_control_http_requests_total',
  help: 'Total number of HTTP requests',
  labelNames: ['method', 'route', 'status'],
  registers: [register],
});

const controlCommandsSent = new promClient.Counter({
  name: 'api_control_commands_sent_total',
  help: 'Total number of control commands sent',
  labelNames: ['command'],
  registers: [register],
});

function initializeMetrics() {
  promClient.collectDefaultMetrics({ register });
}

function recordHttpRequest(method, route, status, duration) {
  httpRequestTotal.inc({ method, route, status });
  httpRequestDuration.observe({ method, route, status }, duration);
}

function recordControlCommand(command) {
  controlCommandsSent.inc({ command });
}

function getRegister() {
  return register;
}

module.exports = {
  initializeMetrics,
  recordHttpRequest,
  recordControlCommand,
  getRegister,
};

