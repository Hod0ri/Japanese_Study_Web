<script lang="ts">
  // 예시 단어: 대상 한자와 그 읽기 부분을 강조
  import type { Kanji, ReadEx } from '../lib/types';
  let { k, e }: { k: Kanji; e: ReadEx } = $props();
  const i = $derived(e.t.indexOf(k.c));
</script>

<span class="exw" lang="ja">
  <span class="w">
    {#if i < 0}{e.t}{:else}{e.t.slice(0, i)}<b class="hl">{k.c}</b>{e.t.slice(i + 1)}{/if}
  </span><span class="r">
    {#if e.at}{e.r.slice(0, e.at[0])}<b class="hl">{e.r.slice(e.at[0], e.at[0] + e.at[1])}</b>{e.r.slice(e.at[0] + e.at[1])}{:else}{e.r}{/if}
  </span>
</span>
