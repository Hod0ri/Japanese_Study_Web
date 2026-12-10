import { defineConfig } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';

// 개발: npm run dev → http://localhost:5173 (API는 Go 서버 :8080 으로 넘긴다)
export default defineConfig({
  plugins: [svelte()],
  server: { proxy: { '/api': 'http://localhost:8080' } },
  build: { outDir: 'dist', emptyOutDir: true, target: 'es2020', chunkSizeWarningLimit: 600 },
});
