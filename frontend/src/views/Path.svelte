<script lang="ts">
  // 학습 경로: 기초(학년별) → 응용(주제별)
  import { api } from '../lib/api';
  import type { PathRes } from '../lib/types';
  import Loading from '../components/Loading.svelte';
  import PathTabs from './PathTabs.svelte';
  const load = api<PathRes>('GET', '/api/path');
</script>

<Loading promise={load}>
  {#snippet children(d)}
    {@const u = d.unlock}
    <div class="page narrow">
      <PathTabs on="kanji" />
      <section class="stage-col">
        <div style="display:flex;flex-direction:column;align-items:center">
          <span class="vl" lang="ja">基礎</span><span style="flex:1;width:2px;background:var(--indigo);margin-top:8px"></span>
        </div>
        <div class="col" style="flex:1">
          <span class="small muted">학년별</span>
          {#each d.grades as g (g.grade)}
            {@const cur = g.lessons.find((l) => l.status === 'current')}
            {@const allDone = g.lessons.every((l) => l.status === 'done')}
            <a
              class="card fan"
              href="#/path/{g.grade}"
              style="text-decoration:none;color:var(--ink);display:flex;flex-direction:column;gap:8px;border:{cur
                ? '2px solid var(--indigo)'
                : '1px solid var(--line)'}"
            >
              <div class="between">
                <b>{g.grade}학년 · {g.total}자</b>
                {#if cur}<span class="chip solid">진행 중</span>{:else if allDone}<span class="chip green">레슨 완료</span>{:else}<span class="chip">
                    다음
                  </span>{/if}
              </div>
              <div class="bar"><i style="width:{(g.learned / Math.max(1, g.total)) * 100}%"></i></div>
              <span class="small muted">{g.learned}자 익힘{cur ? ` · 레슨 ${cur.no} / ${g.lessons.length}` : ''}</span>
            </a>
          {/each}
        </div>
      </section>
      <section class="card blue col">
        <b style="color:var(--indigo)">{u.unlocked ? '주제별 학습이 열렸어요' : '주제별 학습 열림 조건'}</b>
        <span style="font-size:13px">1·2학년 240자 중 {u.need}자 익히기 (지금 {u.learned}자)</span>
        <div class="bar" style="background:#fff"><i style="width:{Math.min(100, (u.learned / u.need) * 100)}%"></i></div>
        <span style="font-size:13px">주간 시험 B 이상 {u.needPasses}번 (지금 {u.passes}번)</span>
      </section>
      <section class="stage-col">
        <span class="vl" lang="ja" style="color:{u.unlocked ? 'var(--indigo)' : 'var(--faint)'}">応用</span>
        <div class="col" style="flex:1">
          <span class="small muted">{u.unlocked ? '주제별 · 주제를 눌러 고르세요' : '주제별'}</span>
          <div style="display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:6px">
            {#each d.themes.filter((t) => t.kanji.length) as t (t.id)}
              <a
                class="theme-tile"
                href="#/theme/{t.id}"
                style="text-decoration:none;color:var(--ink);{u.unlocked && t.id === d.current ? 'border:2px solid var(--indigo)' : ''}"
              >
                <span class="jp" lang="ja">{t.k}</span><span class="col" style="gap:0">
                  {t.title}<span class="small muted">{t.learned} / {t.kanji.length}자</span>
                </span>
              </a>
            {/each}
          </div>
        </div>
      </section>
    </div>
  {/snippet}
</Loading>
