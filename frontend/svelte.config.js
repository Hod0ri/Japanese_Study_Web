import { vitePreprocess } from '@sveltejs/vite-plugin-svelte';

// <script lang="ts"> 를 Vite가 처리한다 (타입 검사는 npm run check)
export default { preprocess: vitePreprocess() };
