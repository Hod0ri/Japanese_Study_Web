<script lang="ts" generics="T">
  // 불러오기: promise 가 끝나면 children(값), 실패하면 오류 문구
  import type { Snippet } from 'svelte';
  let { promise, children }: { promise: Promise<T>; children: Snippet<[T]> } = $props();
</script>

{#await promise}
  <div class="center-msg">불러오는 중…</div>
{:then v}
  {@render children(v)}
{:catch e}
  <div class="center-msg">{e?.message || '문제가 생겼어요.'}<br /><a href="#/">홈으로</a></div>
{/await}
