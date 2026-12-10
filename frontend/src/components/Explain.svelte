<script lang="ts">
  // 정답 풀이: 읽기 문제는 이 단어에서 쓴 읽기와 이 한자의 다른 핵심 읽기를 함께 보여 준다
  import { K, W } from '../lib/state.svelte';
  import { wordText } from '../lib/util';
  import { isWordQ } from '../lib/quiz';
  import type { Question } from '../lib/types';
  import ReadingLabel from './ReadingLabel.svelte';
  import ExampleWord from './ExampleWord.svelte';
  let { q }: { q: Question } = $props();
  const w = $derived(isWordQ(q) ? W(q.word) : null);
  const k = $derived(isWordQ(q) ? null : K(q.kanji));
  const coreReads = $derived(k ? k.readings.filter((x) => k.core.includes(x.key)) : []);
  const isRead = $derived(q.type === 'reading' || q.type === 'pick');
  const x = $derived(k && isRead ? k.readings.find((y) => y.key === q.card.slice(2)) : undefined);
  const word = $derived(isWordQ(q) ? '' : q.type === 'reading' ? q.prompt.word : q.choices[q.answer]);
  const e = $derived(x ? x.ex.find((z) => z.t === word) : undefined);
  const others = $derived.by(() => {
    const notes = q.notes;
    if (q.type !== 'pick' || !notes) return '';
    return q.choices
      .map((t, i) => (i === q.answer ? '' : `${t}(${notes[i].r})`))
      .filter(Boolean)
      .join('  ');
  });
</script>

<div class="col" style="gap:3px">
  {#if w}
    <div>
      <span lang="ja" style="font-size:16px">
        {#if w.kana}{wordText(w)}{:else}<ruby lang="ja">{wordText(w)}<rt>{w.r}</rt></ruby>{/if}
      </span> <b>{w.ko}</b>
    </div>
    {#if w.alt.length}<div class="small muted" lang="ja">다른 표기: {w.alt.join(' · ')}</div>{/if}
  {:else if k}
    {#if isRead}
      {#if e && x}
        <div>
          <ExampleWord {k} {e} /> <span>{e.ko || (e.eum ? `한자음 ${e.eum}` : '')}</span> —
          <b lang="ja">{x.type === 'on' ? '음독 ' : '훈독 '}<ReadingLabel {x} /></b>
        </div>
      {/if}
      {#if others}<div class="small" lang="ja">{others}</div>{/if}
    {:else}
      <div>{k.c} {k.hun.join(' / ')}</div>
    {/if}
    <div class="small muted" lang="ja">
      {k.c}의 핵심 읽기: {#each coreReads as r, i (r.key)}{i ? ' · ' : ''}<ReadingLabel x={r} />{/each}
    </div>
  {/if}
</div>
