<script lang="ts">
  // 기록: 스트릭, 학습 달력, 학년별 익힘, 주간 시험 추이, 배지, 오답 노트
  import { data } from '../lib/state.svelte';
  import { api } from '../lib/api';
  import type { Records } from '../lib/types';
  import { weekLabel, gradeName } from '../lib/util';
  import Icon from '../components/Icon.svelte';
  import Mascot from '../components/Mascot.svelte';
  import Heatmap from '../components/Heatmap.svelte';
  import Loading from '../components/Loading.svelte';
  const load = api<Records>('GET', '/api/records');
  const BADGE_K: Record<string, string> = {
    grade1: '一',
    grade2: '二',
    advanced: '応',
    streak7: '七',
    streak30: '月',
    streak100: '百',
    first_s: '秀',
    a4: '優',
  };
  // 배지 순서는 서버 목록 순서(JSON 객체 키 순서가 바뀌어도 같게)
  const ORDER = ['grade1', 'grade2', 'advanced', 'streak7', 'streak30', 'streak100', 'first_s', 'a4'];
</script>

<Loading promise={load}>
  {#snippet children(r)}
    {@const have = new Set(r.badges.map((b) => b.id))}
    <div class="page">
      <div class="between">
        <div class="page-title">
          <h1>기록</h1>
          <span class="jp" lang="ja">記録</span>
        </div>
        <a class="iconbtn" href="#/settings" aria-label="설정"><Icon name="gear" /></a>
      </div>
      <div class="grid-2">
        <div class="col" style="gap:12px">
          <section class="card" style="display:grid;grid-template-columns:repeat(3,1fr);text-align:center">
            {#each [[`${r.streak.n}일`, '연속 학습'], [`${r.streak.best}일`, '최고 기록'], [`${r.streak.freezes}개`, '프리즈']] as [a, b], i (i)}
              <div style="border-left:{i ? '1px solid var(--line)' : 'none'}">
                <div style="font-size:20px;font-weight:700">{a}</div>
                <div class="small muted">{b}</div>
              </div>
            {/each}
          </section>
          <section class="card col">
            <div class="between">
              <h2>학습 달력</h2>
              <span class="small muted">최근 16주</span>
            </div>
            <div class="scroll-x"><Heatmap rec={r} /></div>
            <div style="display:flex;gap:10px;font-size:11px;color:var(--muted);flex-wrap:wrap">
              <span>진할수록 많이 학습</span><span>하늘색 점선 = 프리즈 사용</span>
            </div>
          </section>
          <section class="card col">
            <h2>학년별 익힌 한자</h2>
            {#each r.learned as g (g.grade)}
              <div style="display:grid;grid-template-columns:56px 1fr 72px;align-items:center;gap:10px;font-size:13px">
                <span>{gradeName(g.grade)}</span>
                <div class="bar"><i style="width:{(g.n / g.total) * 100}%"></i></div>
                <span class="muted" style="text-align:right">{g.n} / {g.total}</span>
              </div>
            {/each}
          </section>
          <section class="card col">
            <h2>주간 시험</h2>
            {#each r.exams as x (x.id)}
              <a href="#/exam/{x.id}" style="display:flex;align-items:center;gap:12px;text-decoration:none;color:var(--ink)">
                <div class="stamp" style="width:34px;height:34px;font-size:16px">{x.grade}</div>
                <span style="flex:1">{weekLabel(x.week)}</span><span class="small muted">{x.score} / {x.total}</span>
              </a>
            {:else}
              <span class="small muted">아직 본 주간 시험이 없어요.</span>
            {/each}
          </section>
        </div>
        <div class="col" style="gap:12px">
          <section class="card col">
            <h2>배지</h2>
            <div class="badges">
              {#each ORDER.filter((id) => r.allBadges[id]) as id (id)}
                <div class="badge" class:off={!have.has(id)}>
                  <div class="stamp" lang="ja" style="width:40px;height:40px;font-size:18px">{BADGE_K[id]}</div>
                  {r.allBadges[id]}
                </div>
              {/each}
            </div>
          </section>
          <section class="card col">
            <div class="between">
              <h2>오답 노트</h2>
              <span class="small muted">복습에 자동으로 나와요</span>
            </div>
            {#if r.wrong.length}
              <div style="display:grid;grid-template-columns:repeat(auto-fill,minmax(64px,1fr));gap:6px">
                {#each r.wrong as w (w.k)}
                  <a
                    href="#/kanji/{w.k}"
                    style="border:1px solid var(--line);border-radius:10px;padding:6px;text-align:center;text-decoration:none;color:var(--ink)"
                  >
                    <div lang="ja" style="font-family:var(--mincho);font-size:24px;font-weight:800">{data.K.get(w.k)?.c}</div>
                    <div class="small" style="color:var(--sakura)">오답 {w.n}회</div>
                  </a>
                {/each}
              </div>
            {:else}
              <div class="row"><Mascot mood="happy" size={40} /><span class="small muted">아직 틀린 한자가 없어요.</span></div>
            {/if}
          </section>
        </div>
      </div>
    </div>
  {/snippet}
</Loading>
