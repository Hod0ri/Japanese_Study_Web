<script lang="ts">
  // JLPT 단어 목록 (급수별)
  import { app, content } from '../lib/state.svelte';
  import type { KState, Word } from '../lib/types';
  import { loadWordProgress } from '../lib/api';
  import WordRow from '../components/WordRow.svelte';
  import PathTabs from './PathTabs.svelte';
  let { id = '' }: { id?: string } = $props();
  const levels = [...new Set(content().words.map((w) => w.lv))].sort((a, b) => b - a);
  const lv = $derived(Number(id) || levels[0]);
  const all = $derived(content().words.filter((w) => w.lv === lv));
  const load = loadWordProgress();
  const FILTERS: ['all' | KState, string][] = [
    ['all', '전체'],
    ['new', '아직'],
    ['learning', '학습 중'],
    ['learned', '익힘'],
  ];
  let filter = $state<'all' | KState>('all');
  let query = $state('');
  const P = $derived(app.wprogress || {});
  const stateOf = (w: Word): KState => (P[w.id]?.[4] ? 'learned' : P[w.id] ? 'learning' : 'new');
  const counts = $derived.by(() => {
    const c: Record<'all' | KState, number> = { all: all.length, learned: 0, learning: 0, new: 0 };
    for (const w of all) c[stateOf(w)]++;
    return c;
  });
  const items = $derived.by(() => {
    const qy = query.trim();
    return all.filter((w) => (filter === 'all' || stateOf(w) === filter) && (!qy || w.t.includes(qy) || w.r.includes(qy) || w.ko.includes(qy)));
  });
</script>

{#await load}
  <div class="center-msg">불러오는 중…</div>
{:then}
  <div class="page col" style="gap:12px">
    <PathTabs on="words" />
    <div style="display:flex;gap:6px">
      {#each levels as l (l)}<a class="chip" class:solid={l === lv} href="#/words/{l}" style="text-decoration:none;font-size:14px;padding:6px 14px">
          N{l}
        </a>{/each}
    </div>
    <section class="card col" style="gap:8px">
      <div class="between"><b>JLPT N{lv}</b><span class="small muted">{counts.learned} / {all.length}개 익힘</span></div>
      <div class="bar"><i style="width:{(counts.learned / Math.max(1, all.length)) * 100}%"></i></div>
      <span class="small muted">낮은 급수부터, 이미 익힌 한자로 된 단어와 자주 쓰는 단어를 먼저 배워요.</span>
    </section>
    <input
      type="search"
      placeholder="단어·읽기·뜻으로 찾기"
      aria-label="단어 찾기"
      bind:value={query}
      style="height:42px;padding:0 12px;border:1px solid var(--line2);border-radius:10px;background:var(--surface);font-size:15px"
    />
    <div class="seg">
      {#each FILTERS as [k, label] (k)}
        <button class="opt" type="button" aria-pressed={k === filter} onclick={() => (filter = k)}>{label} {counts[k]}</button>
      {/each}
    </div>
    <div class="wlist">
      {#each items as w (w.id)}<WordRow {w} st={stateOf(w)} />{:else}<div class="small muted" style="padding:16px;text-align:center">
          해당하는 단어가 없어요.
        </div>{/each}
    </div>
  </div>
{:catch e}
  <div class="center-msg">{e?.message || '문제가 생겼어요.'}<br /><a href="#/">홈으로</a></div>
{/await}
