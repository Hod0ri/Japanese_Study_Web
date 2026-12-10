<script lang="ts">
  import { wordText } from '../lib/util';
  import type { Word, KState } from '../lib/types';
  let { w, st }: { w: Word; st: KState } = $props();
</script>

<a class="wrow" href="#/word/{w.id}">
  <span class="wt" lang="ja">{wordText(w)}</span>
  <span class="wr" lang="ja">{w.kana ? '' : w.r}</span>
  <span class="wk">{w.ko}</span>
  {#if st === 'learned'}<span class="chip green">익힘</span>{:else if st === 'learning'}<span class="chip blue">학습 중</span>{/if}
</a>
