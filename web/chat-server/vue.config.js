const { defineConfig } = require('@vue/cli-service')
const fs = require('fs')
const path = require('path')
const devProxyTarget = process.env.XIAOTAO_TALK_DEV_PROXY || process.env.KAMA_CHAT_DEV_PROXY
const isDevelopment = process.env.NODE_ENV === 'development'
const devServer = !isDevelopment ? undefined : devProxyTarget ? {
  host: '0.0.0.0',
  port: 8080,
  // The host's published port can differ from the port inside Docker.
  client: { webSocketURL: 'auto://0.0.0.0:0/ws' },
  proxy: {
    '/api': {
      target: devProxyTarget,
      changeOrigin: true,
      secure: false,
      pathRewrite: { '^/api': '' },
    },
    '/wss': {
      target: devProxyTarget,
      changeOrigin: true,
      secure: false,
      ws: true,
    },
  },
} : {
  host: '0.0.0.0',
  server: {
    type: 'https',
    options: {
      cert: fs.readFileSync(path.resolve(__dirname, '../../certs/server.crt')),
      key: fs.readFileSync(path.resolve(__dirname, '../../certs/server.key')),
    },
  },
  port: 8080,
}

module.exports = defineConfig({
  transpileDependencies: true,
  lintOnSave: false,
  devServer,
})
