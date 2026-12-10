<script lang="ts">
  // 문제 본문
  import { K, W } from '../lib/state.svelte';
  import { wordText } from '../lib/util';
  import { isWordQ } from '../lib/quiz';
  import type { Question, Reading } from '../lib/types';
  import Sentence from './Sentence.svelte';
  import HlWord from './HlWord.svelte';
  import ReadingLabel from './ReadingLabel.svelte';
  let { q, fill = '' }: { q: Question; fill?: string } = $props();
  const wq = $derived(isWordQ(q) ? q : null);
  const kq = $derived(isWordQ(q) ? null : q);
  const w = $derived(wq ? W(wq.word) : null);
  const k = $derived(kq ? K(kq.kanji) : null);
  const reads = $derived(k && kq?.prompt.reads ? kq.prompt.reads.map((key) => k.readings.find((y) => y.key === key)).filter((x): x is Reading => !!x) : []);
  const px = $derived(k && kq?.type === 'pick' ? k.readings.find((y) => y.key === kq.prompt.key) : undefined);
</script>

{#snippet ask(t: string)}<p style="margin:6px 0 0;font-weight:500">{t}</p>{/snippet}

<div class="qcard">
  {#if wq && w}
    <span class="chip" style="align-self:center">N{w.lv} 단어</span>
    {#if wq.type === 'wmeaning'}
      <div class="word wbig" lang="ja">{wordText(w)}</div>
      {@render ask('이 단어의 뜻은?')}
    {:else if wq.type === 'wword'}
      <div class="hun">「{wq.prompt.ko}」</div>
      {@render ask('에 맞는 단어는?')}
    {:else if wq.type === 'wreading'}
      <div class="word wbig" lang="ja">{wordText(w)}</div>
      <span class="muted">{wq.prompt.ko}</span>{@render ask('이 단어의 읽는 법은?')}
    {:else if wq.type === 'wtrace' || wq.type === 'wwrite'}
      <div class="hun">「{wq.prompt.ko}」</div>
      <div class="small" lang="ja" style="text-align:center">{wq.prompt.r}</div>
      {@render ask(wq.type === 'wtrace' ? '단어를 획순대로 따라 써 보세요' : '이 단어를 획순대로 써 보세요')}
    {:else}
      <Sentence seg={wq.prompt.seg || []} cls="sentence" style="margin:0" {fill} /><span class="muted">{wq.prompt.ko}</span>{@render ask(
        '빈칸에 들어갈 단어는?',
      )}
    {/if}
  {:else if kq}
    {#if kq.type === 'meaning'}
      <div class="big" lang="ja">{kq.prompt.c}</div>
      <p style="margin:8px 0 0;font-weight:500">이 한자의 뜻은?</p>
    {:else if kq.type === 'kanji'}
      <div class="hun">「{kq.prompt.hun}」</div>
      {@render ask('에 맞는 한자는?')}
    {:else if kq.type === 'reading'}
      <div class="word" lang="ja"><HlWord word={kq.prompt.word || ''} hl={kq.prompt.hl} /></div>
      <span class="muted">{kq.prompt.ko}</span>{@render ask('이 단어의 읽는 법은?')}
    {:else if kq.type === 'trace' || kq.type === 'write'}
      <div class="hun">「{kq.prompt.hun}」</div>
      {#if reads.length}
        <div class="small" lang="ja" style="display:flex;gap:6px;justify-content:center;flex-wrap:wrap">
          {#each reads as x (x.key)}<span class="chip {x.type === 'on' ? 'blue' : 'green'}"><ReadingLabel {x} /></span>{/each}
        </div>
      {/if}
      {@render ask(kq.type === 'trace' ? '획순대로 따라 써 보세요' : '이 한자를 획순대로 써 보세요')}
    {:else if kq.type === 'pick'}
      <div class="big" lang="ja">{kq.prompt.c}</div>
      <p style="margin:8px 0 0;font-weight:500">
        이 한자를 <b class="pickread" lang="ja">
          {#if px}<ReadingLabel x={px} />{:else}{kq.prompt.key}{/if}
        </b>{kq.prompt.rtype === 'on' ? '(음독)' : '(훈독)'}로 읽는 단어는?
      </p>
    {:else}
      <Sentence seg={kq.prompt.seg || []} cls="sentence" style="margin:0" {fill} /><span class="muted">{kq.prompt.ko}</span>{@render ask(
        '빈칸에 들어갈 한자는?',
      )}
    {/if}
  {/if}
</div>
