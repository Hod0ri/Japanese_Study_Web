<script lang="ts">
  // 학습 흐름 화면 위쪽: 닫기 · 단계 표시(또는 제목) · 진행 숫자
  import Icon from './Icon.svelte';
  let {
    steps = null,
    cur = 0,
    title = '',
    counter = '',
    closeLabel = '나가기',
  }: { steps?: string[] | null; cur?: number; title?: string; counter?: string; closeLabel?: string } = $props();
</script>

<header class="flow-head">
  <a class="iconbtn" href="#/" aria-label={closeLabel}><Icon name="close" /></a>
  {#if steps}
    <div class="steps" lang="ja">
      {#each steps as n, i (i)}<div class:done={i < cur} class:cur={i === cur}><span>{n + (i < cur ? ' ✓' : '')}</span><i></i></div>{/each}
    </div>
  {:else}
    <div style="flex:1;text-align:center;font-weight:700">
      <span lang="ja" style="font-family:var(--mincho);color:var(--indigo);margin-right:6px">追加</span>{title}
    </div>
  {/if}
  <span class="small muted" style="min-width:44px;text-align:right">{counter}</span>
</header>
