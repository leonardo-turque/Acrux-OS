import react from "@vitejs/plugin-react";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { defineConfig, loadEnv } from "vite";

const frontendDir = dirname(fileURLToPath(import.meta.url));
const projectRoot = resolve(frontendDir, "..");

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, projectRoot, "");
  const frontendPort = Number.parseInt(env.FRONTEND_PORT ?? "5173", 10) || 5173;
  const apiHost = env.API_HOST ?? "localhost";
  const apiPort = env.API_PORT ?? env.BACKEND_PORT ?? "8080";
  const apiTarget = `http://${apiHost}:${apiPort}`;

  return {
    envDir: projectRoot,
    plugins: [react()],
    server: {
      port: frontendPort,
      proxy: {
        "/api": {
          target: apiTarget,
          changeOrigin: true
        },
        "/health": {
          target: apiTarget,
          changeOrigin: true
        }
      }
    },
    test: {
      environment: "jsdom",
      setupFiles: "./src/test/setup.ts"
    }
  };
});
