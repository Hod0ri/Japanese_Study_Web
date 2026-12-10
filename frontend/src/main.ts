import { mount } from 'svelte';
import './app.css';
import App from './App.svelte';
import { toast } from './lib/state.svelte';

window.addEventListener('unhandledrejection', (e: PromiseRejectionEvent) => {
  if (e.reason?.message) toast(e.reason.message);
});
mount(App, { target: document.getElementById('app') as HTMLElement });
if ('serviceWorker' in navigator && import.meta.env.PROD) navigator.serviceWorker.register('/sw.js').catch(() => {});
