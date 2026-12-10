<script lang="ts">
  // 한자 카드 (본학습·한자 상세 공용)
  import { tick, untrack } from 'svelte';
  import { app } from '../lib/state.svelte';
  import { speak, sentenceKana, okuri, onKana, strokePaths, gradeName } from '../lib/util';
  import Icon from './Icon.svelte';
  import ReadingLabel from './ReadingLabel.svelte';
  import ExampleWord from './ExampleWord.svelte';
  import Sentence from './Sentence.svelte';
  import SpeakBtn from './SpeakBtn.svelte';
  import OnKanaToggle from './OnKanaToggle.svelte';
  import WritePad from './WritePad.svelte';

  import type { Kanji, Reading } from '../lib/types';
  let { k, hideLearned = false, write = null }: { k: Kanji; hideLearned?: boolean; write?: 'trace' | 'write' | null } = $props();

  const TIER: Record<number, string> = { 1: '핵심', 2: '자주', 3: '참고' };
  const rd = $derived(app.progress?.[k.id]?.[3] || null);
  const core = $derived(k.readings.filter((x) => k.core.includes(x.key)));
  const main = $derived(k.readings.filter((x) => x.tier <= 2));
  const rare = $derived(k.readings.filter((x) => x.tier === 3));
  let showRare = $state(false);
  let hide = $state(untrack(() => hideLearned));
  let writeMode = $state(untrack(() => write));
  const padSize = Math.min(280, window.innerWidth - 72);
  const kunAll = $derived(
    k.kun
      .filter((x) => !x.startsWith('-') && !x.endsWith('-'))
      .map(okuri)
      .join('、') || '없음',
  );

  // 획순 애니메이션: 획 경로를 상자에 그리고 하나씩 그어 보인다
  let box: HTMLDivElement;
  let anim = $state<string[] | null>(null); // 그리는 중인 획 경로
  let play = $state(0); // 다시 누르면 처음부터
  let alive = true;
  $effect(() => () => (alive = false));
  async function playStrokes() {
    anim = await strokePaths(k.c);
    play++;
    await tick();
    const paths = [...box.querySelectorAll<SVGPathElement>('svg path')];
    const run = play;
    for (const p of paths) {
      const len = p.getTotalLength();
      p.style.strokeDasharray = String(len);
      p.style.strokeDashoffset = String(len);
    }
    for (const p of paths) {
      if (!alive || run !== play) return;
      const len = p.getTotalLength();
      await p.animate([{ strokeDashoffset: len }, { strokeDashoffset: 0 }], { duration: Math.max(250, len * 9), fill: 'forwards', easing: 'ease-in-out' })
        .finished;
      p.style.strokeDashoffset = '0';
    }
  }
</script>

{#snippet top()}
  <section class="kcard">
    <div class="kbox" class:anim={!!anim} lang="ja" bind:this={box}>
      {k.c}
      {#if anim}
        {#key play}
          <svg viewBox="0 0 109 109" fill="none" stroke="currentColor" stroke-width="4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            {#each anim as d, i (i)}<path {d} />{/each}
          </svg>
        {/key}
      {/if}
    </div>
    <div class="kinfo">
      <div class="hun">
        {k.hun[0]}{#if k.hun.length > 1}<span class="small muted" style="font-weight:400;margin-left:6px">{k.hun.slice(1).join(' / ')}</span>{/if}
      </div>
      <div class="small muted">{k.strokes}획 · {gradeName(k.grade)}{k.jlpt ? ` · N${k.jlpt}` : ''}</div>
      <div class="reads">
        {#each core as x (x.key)}<span class={x.type}><b>{x.type === 'on' ? '음 ' : '훈 '}</b><ReadingLabel {x} /></span>{/each}
      </div>
      {#if k.variant}
        <span class="chip pink" style="align-self:flex-start">
          한국 한자 <span lang="ja" style="font-family:var(--mincho);font-size:15px;margin-left:4px">{k.variant}</span>
        </span>
      {:else}
        <span class="chip green" style="align-self:flex-start">한국 한자와 같은 모양</span>
      {/if}
      <div style="display:flex;gap:6px;flex-wrap:wrap;margin-top:auto">
        <button class="btn ghost small" type="button" onclick={playStrokes}><Icon name="brush" />획순</button>
      </div>
    </div>
  </section>
{/snippet}

{#snippet row(x: Reading)}
  <div class="rrow" class:core={x.tier === 1}>
    <div class="rhead">
      <span class="tier t{x.tier}">{TIER[x.tier]}</span>
      <ReadingLabel {x} />
      <span class="chip {x.type === 'on' ? 'blue' : 'green'}">{x.type === 'on' ? '음독' : '훈독'}</span>
      {#if rd && k.study.includes(x.key)}
        {@const stage = rd[x.key] || 0}
        <span class="dots" title="익힘 {stage}/5" aria-label="익힘 {stage}단계">
          {#each [1, 2, 3, 4, 5] as i (i)}<i class:on={i <= stage}></i>{/each}
        </span>
      {/if}
      <span style="flex:1"></span>
      <button class="iconbtn" type="button" onclick={() => speak(x.ex[0]?.r || x.kana)} aria-label="{x.key} 발음 듣기" style="width:34px;height:34px">▶</button>
    </div>
    {#if x.ex.length}
      <div class="rex">
        {#each x.ex as e (e.t + e.r)}
          <div class="exrow">
            <ExampleWord {k} {e} />
            <span class="ko">
              {#if e.ko}{e.ko}{:else if e.eum}<span class="muted">한자음 {e.eum}</span>{/if}
            </span>
            <button class="iconbtn" type="button" onclick={() => speak(e.r)} aria-label="{e.t} 발음 듣기" style="width:30px;height:30px;font-size:11px">
              ▶
            </button>
          </div>
        {/each}
      </div>
    {/if}
  </div>
{/snippet}

{#snippet reads()}
  <section class="col" style="gap:8px">
    <div class="between">
      <h2 class="sec-h"><span class="jp" lang="ja">読み</span>읽는 법<span class="small muted" style="font-weight:400;margin-left:6px">자주 쓰는 순</span></h2>
      <OnKanaToggle />
    </div>
    {#each main as x (x.key)}{@render row(x)}{/each}
    <button class="btn ghost small" type="button" onclick={() => (showRare = !showRare)}>
      {showRare ? '접기' : `드물게 쓰는 읽기${rare.length ? ` ${rare.length}개` : ''} 보기`}
    </button>
    {#if showRare}
      <div class="col" style="gap:8px">
        {#each rare as x (x.key)}{@render row(x)}{/each}
        <div class="small muted" lang="ja">사전의 모든 읽기 — 음: {k.on.length ? k.on.map(onKana).join('、') : '없음'} / 훈: {kunAll}</div>
      </div>
    {/if}
  </section>
{/snippet}

{#snippet extra()}
  {#if k.extraWords?.length}
    <section class="col" style="gap:6px">
      <h2 class="sec-h"><span class="jp" lang="ja">特別</span>특별한 읽기 · 그 밖의 단어</h2>
      {#each k.extraWords as w (w.t + w.r)}
        <div class="word-row">
          <ruby lang="ja">{w.t}<rt>{w.r}</rt></ruby>
          <span style="flex:1;font-size:13px;min-width:90px">{w.ko}</span>
          {#if w.flag === 'f'}<span class="chip pink">한국어와 뜻이 달라요</span>{/if}
          <button class="iconbtn" type="button" onclick={() => speak(w.r)} aria-label="{w.t} 발음 듣기" style="width:34px;height:34px">▶</button>
        </div>
      {/each}
    </section>
  {/if}
{/snippet}

{#snippet sentences()}
  <section class="card fan sentence-box col" style="gap:4px">
    <div class="between">
      <h2 class="sec-h"><span class="jp" lang="ja">例文</span>예문</h2>
      <button class="btn ghost small" type="button" onclick={() => (hide = !hide)}>{hide ? '후리가나 모두 보기' : '배운 한자 후리가나 숨기기'}</button>
    </div>
    <div class="col" style="gap:12px">
      {#each k.sentences as st, i (i)}
        <div class="col" style="gap:2px">
          <Sentence seg={st.seg} target={k.id} hideLearned={hide} />
          <div class="between"><span class="small muted">{st.ko}</span><SpeakBtn text={sentenceKana(st.seg)} label="문장 듣기" /></div>
        </div>
      {/each}
    </div>
  </section>
{/snippet}

{#snippet writing()}
  <section class="card col" style="gap:10px">
    <div class="between">
      <h2 class="sec-h"><span class="jp" lang="ja">書</span>쓰기 연습</h2>
      <div class="seg">
        <button class="opt" type="button" aria-pressed={writeMode === 'trace'} onclick={() => (writeMode = 'trace')}>따라 쓰기</button>
        <button class="opt" type="button" aria-pressed={writeMode === 'write'} onclick={() => (writeMode = 'write')}>보고 쓰기</button>
      </div>
    </div>
    <div class="col" style="align-items:center;gap:6px">
      {#if writeMode}
        {#key writeMode}<WritePad chars={[k.c]} mode={writeMode} size={padSize} />{/key}
      {:else}
        <span class="small muted">획순을 손으로 익혀 보세요. 따라 쓰기는 흐린 본보기를, 보고 쓰기는 본보기 없이 써요.</span>
      {/if}
    </div>
  </section>
{/snippet}

{#snippet parts()}
  {#if k.parts.length || k.mnemonic}
    <section class="parts">
      {#if k.parts.length}<span class="p" lang="ja">{k.parts.join(' ＋ ')}</span>{/if}
      {#if k.mnemonic}<span style="font-size:13px;line-height:1.5">{k.mnemonic}</span>{/if}
    </section>
  {/if}
{/snippet}

<div class="col" style="gap:12px">
  {@render top()}
  {@render reads()}
  {#if write}
    {@render writing()}{@render extra()}{@render sentences()}{@render parts()}
  {:else}
    {@render extra()}{@render sentences()}{@render writing()}{@render parts()}
  {/if}
</div>
