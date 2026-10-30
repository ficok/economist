import react from '@vitejs/plugin-react'
import path from 'path';
import { defineConfig } from 'vite'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react()],
  // allows frontend code to make requests to api paths without hardcoding the api origin
  // this is a dev convenience and should not be used in production
  server: {
    proxy: {
      "/api": {
        target: "http://localhost:8080",
        changeOrigin: true,
      },
    },
  },
  resolve: {
    alias: {
      "@": path.resolve(__dirname, "./src")
    }
  }
});
