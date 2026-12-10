<script lang="ts">
  // 예문 조각 → 루비. hideLearned면 배운 한자만으로 된 조각의 후리가나를 숨긴다. fill: 빈칸에 채울 답
  import { isLearned } from '../lib/util';
  import type { Seg } from '../lib/types';
  let {
    seg,
    target = 0,
    hideLearned = false,
    fill = '',
    cls = '',
    style = '',
  }: { seg: Seg[]; target?: number; hideLearned?: boolean; fill?: string; cls?: string; style?: string } = $props();
  const hide = (s: Seg) => hideLearned && s.k?.length && s.k.every(isLearned) && !(target && s.k.includes(target));
  const tgt = (s: Seg) => (target && s.k?.includes(target)) || s.hl;
</script>

<p class="ja {cls}" lang="ja" {style}>
  {#each seg as s, i (i)}{#if s.blank}<span class="blank" class:filled={!!fill}>{fill || '　'}</span>{:else if !s.r}{#if s.hl}<b class="whl">
          {s.t}
        </b>{:else}{s.t}{/if}{:else}<ruby class:hide-rt={hide(s)} class:tgt={tgt(s)}>{s.t}<rt>{s.r}</rt></ruby>{/if}{/each}
</p>
