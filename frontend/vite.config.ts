import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

// While developing, API calls are passed on to the Go server.
export default defineConfig({
  plugins: [react()],
  server: { proxy: { "/api": "http://localhost:8080" } },
});
