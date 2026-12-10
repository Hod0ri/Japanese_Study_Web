<script lang="ts">
  // 읽기 표시: 음독은 가타카나(설정에 따라 히라가나), 훈독은 어간 + ·오쿠리가나
  import { onKana } from '../lib/util';
  import type { Reading } from '../lib/types';
  let { x }: { x: Reading } = $props();
</script>

<span class="rl" lang="ja">
  {x.type === 'on' ? onKana(x.key) : x.key}{#if x.okuri}<span class="okuri">·{x.okuri.split('·')[0]}</span>{/if}
</span>
