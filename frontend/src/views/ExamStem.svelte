<script lang="ts">
  import HlWord from '../components/HlWord.svelte';
  import type { ExamItem } from '../lib/types';
  let { it }: { it: ExamItem } = $props();
  const BLANK = '（\u3000）'; // 빈칸 (전각 공백)
</script>

{#if it.type === 'meaning'}<span class="s-big" lang="ja">{it.prompt.c}</span>
{:else if it.type === 'reading'}<span class="s-big" lang="ja"><HlWord word={it.prompt.word || ''} hl={it.prompt.hl} /></span>
{:else if it.type === 'kanji'}<span style="font-size:18px;font-weight:700">「{it.prompt.hun}」</span>
{:else}<span class="s-sent" lang="ja">
    {#each it.prompt.seg || [] as seg, i (i)}{#if seg.blank}{BLANK}{:else if seg.r}<ruby>{seg.t}<rt>{seg.r}</rt></ruby>{:else}{seg.t}{/if}{/each}
  </span>{/if}
