module.exports = {
  apps: [
    {
      name: "cvforge",
      script: "docker",
      args: "compose up",
      cwd: __dirname,
      autorestart: true,
      restart_delay: 5000,
      max_restarts: 10,
      kill_timeout: 10000,
      out_file: "./logs/pm2-out.log",
      error_file: "./logs/pm2-error.log",
      merge_logs: true,
      time: true,
    },
  ],
};
