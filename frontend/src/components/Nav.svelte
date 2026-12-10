<script lang="ts">
  import { app } from '../lib/state.svelte';
  let { tab }: { tab: string | null } = $props();
</script>

{#snippet item(href: string, k: string, label: string, id: string, extra = false)}
  <a {href} class:on={tab === id} class:extra aria-current={tab === id ? 'page' : null}><span class="k" lang="ja">{k}</span>{label}</a>
{/snippet}

<nav class="nav" aria-label="주 메뉴">
  <a class="brand" href="#/"><span class="logo" lang="ja">漢</span>상용한자 한 세트</a>
  {@render item('#/', '今', '오늘', 'home')}
  {@render item('#/path', '道', '학습 경로', 'path')}
  {@render item('#/exam', '試', '시험', 'exam')}
  {@render item('#/records', '録', '기록', 'records')}
  {#if app.user?.role === 'admin'}{@render item('#/admin', '管', '관리자', 'admin', true)}{/if}
  <div class="spacer extra"></div>
  {@render item('#/settings', '設', '설정', 'settings', true)}
</nav>
