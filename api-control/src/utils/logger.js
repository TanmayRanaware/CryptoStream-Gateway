const logger = {
  info: (...args) => {
    console.log(JSON.stringify({
      level: 'info',
      timestamp: new Date().toISOString(),
      message: args.join(' '),
    }));
  },
  error: (...args) => {
    console.error(JSON.stringify({
      level: 'error',
      timestamp: new Date().toISOString(),
      message: args.join(' '),
    }));
  },
  warn: (...args) => {
    console.warn(JSON.stringify({
      level: 'warn',
      timestamp: new Date().toISOString(),
      message: args.join(' '),
    }));
  },
  debug: (...args) => {
    if (process.env.NODE_ENV !== 'production') {
      console.log(JSON.stringify({
        level: 'debug',
        timestamp: new Date().toISOString(),
        message: args.join(' '),
      }));
    }
  },
};

module.exports = logger;

