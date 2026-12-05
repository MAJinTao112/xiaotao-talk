const { defineConfig } = require('@vue/cli-service')
const fs = require('fs')
const https = require('https')
const path = require('path')
const devProxyTarget = process.env.XIAOTAO_TALK_DEV_PROXY || process.env.KAMA_CHAT_DEV_PROXY || 'https://127.0.0.1:8000'
const isDevelopment = process.env.NODE_ENV === 'development'
// Preserve the browser Host and Origin across Vue CLI's HTTPS proxy.
const proxy = isDevelopment ? {
  target: devProxyTarget,
  agent: new https.Agent({ keepAlive: true }),
  changeOrigin: false,
  secure: false,
} : undefined
const devServer = !isDevelopment ? undefined : {
  host: '0.0.0.0',
  port: 8080,
  client: { webSocketURL: 'auto://0.0.0.0:0/ws' },
  server: {
    type: 'https',
    options: {
      cert: fs.readFileSync(path.resolve(__dirname, '../../certs/server.crt')),
      key: fs.readFileSync(path.resolve(__dirname, '../../certs/server.key')),
    },
  },
  proxy: {
    '/api': {
      ...proxy,
      pathRewrite: { '^/api': '' },
    },
    '/wss': {
      ...proxy,
      ws: true,
    },
  },
}

module.exports = defineConfig({
  transpileDependencies: true,
  lintOnSave: false,
  devServer,
})
