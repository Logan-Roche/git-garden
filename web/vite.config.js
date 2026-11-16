import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

export default defineConfig({
  plugins: [react()],
  // `npm run dev` serves the UI with hot reload and forwards API calls to
  // the Go server, which must be running on its default address.
  server: {
    proxy: { "/api": "http://127.0.0.1:5000" },
  },
  // `npm run build` writes here; main.go embeds this folder in the binary.
  build: { outDir: "dist", emptyOutDir: true },
});
