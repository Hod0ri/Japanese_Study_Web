<script lang="ts">
  // 한자 상세
  import { app, data, me } from '../lib/state.svelte';
  import { loadProgress } from '../lib/api';
  import Icon from '../components/Icon.svelte';
  import KanjiCard from '../components/KanjiCard.svelte';
  let { id }: { id: string } = $props();
  const load = loadProgress();
  const k = $derived(data.K.get(Number(id)));
  const p = $derived(k ? app.progress?.[k.id] : null);
</script>

{#await load}
  <div class="center-msg">불러오는 중…</div>
{:then}
  {#if !k}
    <div class="center-msg">없는 한자예요.</div>
  {:else}
    <div class="page narrow">
      <div class="row">
        <a class="iconbtn" href={k.theme ? `#/theme/${k.theme}` : `#/path/${k.grade}`} aria-label="뒤로"><Icon name="back" /></a>
        <h1 style="margin:0;font-size:20px"><span lang="ja" style="font-family:var(--mincho)">{k.c}</span> {k.hun[0]}</h1>
        {#if p}<span class="chip" class:pink={p[2]}>뜻 {p[0]}단계 · 읽기 {p[1]}단계{p[2] ? ` · 오답 ${p[2]}회` : ''}</span>{:else}<span class="chip">
            아직 안 배움
          </span>{/if}
      </div>
      <KanjiCard {k} hideLearned={me().furigana === 'hide_learned'} />
      <section class="col" style="gap:6px">
        <h2 class="sec-h">모양이 닮은 한자</h2>
        <div class="kgrid" lang="ja">
          {#each k.similar.filter((sid) => data.K.has(sid)).slice(0, 6) as sid (sid)}<a href="#/kanji/{sid}">{data.K.get(sid)?.c}</a>{/each}
        </div>
      </section>
    </div>
  {/if}
{:catch e}
  <div class="center-msg">{e?.message || '문제가 생겼어요.'}<br /><a href="#/">홈으로</a></div>
{/await}
