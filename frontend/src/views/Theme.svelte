<script lang="ts">
  // 주제별 한자 (응용 단계)
  import { K } from '../lib/state.svelte';
  import { api, loadProgress } from '../lib/api';
  import type { Kanji, PathRes } from '../lib/types';
  import { gradeName } from '../lib/util';
  import Icon from '../components/Icon.svelte';
  import Loading from '../components/Loading.svelte';
  let { id }: { id: string } = $props();
  const load = loadProgress().then(() => api<PathRes>('GET', '/api/path'));
  async function choose(t: { id: number }) {
    await api('PUT', '/api/me/theme', { theme: t.id });
    location.hash = '#/';
  }
  /** 학년별로 묶기 (나온 순서대로) */
  function byGrade(t: { kanji: number[] }): [number, Kanji[]][] {
    const groups: [number, Kanji[]][] = [];
    for (const kid of t.kanji) {
      const k = K(kid);
      const g = groups.find(([grade]) => grade === k.grade);
      if (g) g[1].push(k);
      else groups.push([k.grade, [k]]);
    }
    return groups;
  }
</script>

<Loading promise={load}>
  {#snippet children(d)}
    {@const t = d.themes.find((x) => x.id === Number(id))}
    {#if !t}
      <div class="center-msg">없는 주제예요.</div>
    {:else}
      {@const unlocked = d.unlock.unlocked}
      {@const isCur = unlocked && d.current === t.id}
      {@const rest = t.kanji.filter((k) => d.state[k] === 'new').length}
      <div class="page narrow">
        <div class="row">
          <a class="iconbtn" href="#/path" aria-label="학습 경로로"><Icon name="back" /></a>
          <h1 style="margin:0;font-size:22px">
            <span lang="ja" style="font-family:var(--mincho);color:var(--indigo)">{t.k}</span>
            {t.title}
            {t.kanji.length}자
          </h1>
        </div>
        <section class="card col">
          <div class="between">
            <b>{t.learned}자 익힘</b><span class="small muted">학습 중 {t.kanji.filter((k) => d.state[k] === 'learning').length}자</span>
          </div>
          <div class="bar"><i style="width:{(t.learned / Math.max(1, t.kanji.length)) * 100}%"></i></div>
          <button class="btn" class:ghost={isCur} type="button" disabled={!unlocked || isCur || !rest} onclick={() => choose(t)}>
            {!unlocked ? '주제별 학습이 열리면 고를 수 있어요' : isCur ? '지금 학습 중인 주제예요' : rest ? '이 주제로 학습하기' : '모두 배웠어요'}
          </button>
        </section>
        {#each byGrade(t) as [g, ks] (g)}
          <section class="col" style="gap:6px">
            <b style="font-size:14px">{gradeName(g)}</b>
            <div class="kgrid" lang="ja">
              {#each ks as k (k.id)}<a class={d.state[k.id]} href="#/kanji/{k.id}" aria-label="{k.c} {k.hun[0]}">{k.c}</a>{/each}
            </div>
          </section>
        {/each}
      </div>
    {/if}
  {/snippet}
</Loading>
