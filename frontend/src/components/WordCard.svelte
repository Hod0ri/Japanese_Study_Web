<script lang="ts">
  // 단어 카드: 단어(후리가나) · 뜻 · 급수 · 들어 있는 한자 · 예문 · 따라 쓰기
  import { K } from '../lib/state.svelte';
  import type { Word } from '../lib/types';
  import { wordText, sentenceKana } from '../lib/util';
  import Sentence from './Sentence.svelte';
  import SpeakBtn from './SpeakBtn.svelte';
  import WritePad from './WritePad.svelte';
  let { w, write = true }: { w: Word; write?: boolean } = $props();
  const AFF: Record<string, string> = { suf: '다른 말 뒤에 붙어요', pre: '다른 말 앞에 붙어요', mid: '문형' };
  const chars = $derived([...w.t]);
</script>

<div class="col" style="gap:12px">
  <section class="card fan col" style="align-items:center;gap:8px;padding:20px 16px">
    <div style="display:flex;gap:6px;flex-wrap:wrap;justify-content:center">
      <span class="chip blue">N{w.lv}</span>
      {#if w.suru}<span class="chip" lang="ja">＋する 동사로도 써요</span>{/if}
      {#if w.aff}<span class="chip">{AFF[w.aff]}</span>{/if}
    </div>
    <div class="wbig" lang="ja">
      {#if w.kana}{wordText(w)}{:else}<ruby lang="ja">{wordText(w)}<rt>{w.r}</rt></ruby>{/if}
    </div>
    <b style="font-size:18px">{w.ko}</b>
    {#if w.alt.length}<span class="small muted" lang="ja">다른 표기 {w.alt.join(' · ')}</span>{/if}
    <SpeakBtn text={w.r} label="발음 듣기" />
  </section>

  {#if w.ex.length}
    <section class="card fan col" style="gap:10px">
      <h2 class="sec-h"><span class="jp" lang="ja">例文</span>예문</h2>
      {#each w.ex as e, i (i)}
        <div class="col" style="gap:2px">
          <Sentence seg={e.seg} />
          <div class="between"><span class="small muted">{e.ko}</span><SpeakBtn text={sentenceKana(e.seg)} label="문장 듣기" /></div>
        </div>
      {/each}
    </section>
  {/if}

  {#if w.kanji.length}
    <section class="card col" style="gap:8px">
      <h2 class="sec-h"><span class="jp" lang="ja">漢字</span>들어 있는 한자</h2>
      <div style="display:flex;gap:8px;flex-wrap:wrap">
        {#each w.kanji as id (id)}
          {@const k = K(id)}
          <a class="kchip" href="#/kanji/{id}"><span class="c" lang="ja">{k.c}</span><span class="small">{k.hun[0] || ''}</span></a>
        {/each}
      </div>
    </section>
  {/if}

  {#if write && w.writable}
    <section class="card col" style="align-items:center;gap:8px">
      <h2 class="sec-h" style="align-self:flex-start"><span class="jp" lang="ja">書</span>따라 쓰기</h2>
      <WritePad {chars} mode="trace" size={Math.min(130 * chars.length, 420, window.innerWidth - 70)} compact />
    </section>
  {/if}
</div>
