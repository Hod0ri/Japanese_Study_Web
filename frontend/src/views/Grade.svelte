<script lang="ts">
  // 학년별 한자 격자
  import { K } from '../lib/state.svelte';
  import { api, loadProgress } from '../lib/api';
  import type { PathRes } from '../lib/types';
  import Icon from '../components/Icon.svelte';
  import Loading from '../components/Loading.svelte';
  import Legend from './Legend.svelte';
  let { id }: { id: string } = $props();
  const load = loadProgress().then(() => api<PathRes>('GET', '/api/path'));
</script>

<Loading promise={load}>
  {#snippet children(d)}
    {@const grade = d.grades.find((x) => x.grade === Number(id))}
    {#if !grade}
      <div class="center-msg">없는 학년이에요.</div>
    {:else}
      <div class="page narrow">
        <div class="row">
          <a class="iconbtn" href="#/path" aria-label="학습 경로로"><Icon name="back" /></a>
          <h1 style="margin:0;font-size:22px">{grade.grade}학년 {grade.total}자</h1>
        </div>
        <section class="card col">
          <div class="between">
            <b>{grade.learned}자 익힘</b><span class="small muted">
              학습 중 {grade.lessons.flatMap((l) => l.kanji).filter((k) => d.state[k] === 'learning').length}자
            </span>
          </div>
          <div class="bar"><i style="width:{(grade.learned / Math.max(1, grade.total)) * 100}%"></i></div>
          <div style="display:flex;gap:14px;font-size:11px;color:var(--muted)">
            <Legend bg="var(--ink)" label="익힘" /><Legend bg="var(--sakura-soft)" label="학습 중" bd="#E39A88" /><Legend
              bg="#fff"
              label="아직"
              bd="var(--line2)"
            />
          </div>
        </section>
        {#each grade.lessons as l (l.id)}
          <section class="col" style="gap:6px">
            <div class="between">
              <b style="font-size:14px">레슨 {l.no} · {l.title}</b>
              {#if l.status === 'done'}<span class="chip green">학습함</span>{:else if l.status === 'current'}<span class="chip solid">오늘</span>{/if}
            </div>
            <div class="kgrid" lang="ja">
              {#each l.kanji as kid (kid)}{@const k = K(kid)}<a class={d.state[kid]} href="#/kanji/{kid}" aria-label="{k.c} {k.hun[0]}">{k.c}</a>{/each}
            </div>
          </section>
        {/each}
      </div>
    {/if}
  {/snippet}
</Loading>
