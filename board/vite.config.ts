import { fileURLToPath, URL } from "node:url";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

// 计划管理驾驶舱：独立 React 子应用，API 与静态页面由主系统（plan-master）提供。
// 开发/预览时把 /api 代理到主系统，避免跨域；构建产物为纯静态文件。
export default defineConfig({
  plugins: [react()],
  resolve: {
    alias: {
      "@": fileURLToPath(new URL("./", import.meta.url)),
    },
  },
  server: {
    host: "127.0.0.1",
    port: 5174,
    proxy: {
      "/api": { target: "http://localhost:8080", changeOrigin: false },
    },
  },
  preview: {
    host: "127.0.0.1",
    port: 5174,
    proxy: {
      "/api": { target: "http://localhost:8080", changeOrigin: false },
    },
  },
  build: {
    outDir: "dist",
  },
});
