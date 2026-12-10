<script lang="ts">
  // 추가 학습을 끝낸 뒤 화면
  import Mascot from '../components/Mascot.svelte';
  import ExtraMenu from '../components/ExtraMenu.svelte';
  let { line, sub = '' }: { line: string; sub?: string } = $props();
</script>

<div class="col" style="align-items:center;gap:12px;padding:28px 0">
  <Mascot mood="happy" size={72} />
  <h1 style="margin:0;font-size:20px">{line}</h1>
  {#if sub}<span class="small muted">{sub}</span>{/if}
</div>
<ExtraMenu />
<a class="btn ghost block" href="#/" style="margin-top:auto">홈으로</a>
