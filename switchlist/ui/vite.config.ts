import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// @ts-expect-error process is a nodejs global
const port = process.env.VITE_PORT ? parseInt(process.env.VITE_PORT) : 1420;

// https://vite.dev/config/
export default defineConfig(async () => ({
  plugins: [react()],

  server: {
    port: port,
    strictPort: false,
    watch: {
      ignored: ["**/node_modules/**"],
    },
  },
}));
