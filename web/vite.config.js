import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

// /api 代理到网关（默认 127.0.0.1:10010），可用环境变量覆盖
const gateway = process.env.VITE_GATEWAY_URL || 'http://127.0.0.1:10010';

export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    host: true,
    proxy: {
      '/api': {
        target: gateway,
        changeOrigin: true,
      },
    },
  },
});
