import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";
import path from "path";

// https://vite.dev/config/
export default defineConfig({
  plugins: [react(), tailwindcss()],
  // โหลด .env จาก monorepo root เพื่อให้ import.meta.env.VITE_* ใช้งานได้
  envDir: path.resolve(__dirname, ".."),
  resolve: {
    alias: {
      "@": "/src",
    },
  },
  server: {
    host: "0.0.0.0",
    port: 3000,
    // การตั้งค่าสำหรับ Docker และ Nginx Proxy
    hmr: {
      // บอก Browser ว่าให้ต่อ Socket มาที่ Port 80 (Port ของ Nginx)
      clientPort: 80,
    },
    watch: {
      usePolling: true,
    },
  },
});
