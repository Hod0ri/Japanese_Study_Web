<script lang="ts">
  // 시험 탭: 주간 시험 + 모의 시험
  import { me, toast, go } from '../lib/state.svelte';
  import type { ExamHubRes } from '../lib/types';
  import { api } from '../lib/api';
  import { weekLabel, errMsg } from '../lib/util';
  import Say from '../components/Say.svelte';
  import Loading from '../components/Loading.svelte';

  const load = api<ExamHubRes>('GET', '/api/exam').then((d) => {
    opt.scope = d.scopes.thisweek >= 3 ? 'thisweek' : 'all';
    return d;
  });
  type Scope = keyof ExamHubRes['scopes'];
  const opt = $state<{ scope: Scope; count: number; timer: boolean }>({ scope: 'all', count: 20, timer: true });
  const min = $derived(Math.max(3, Math.round(opt.count * 0.3)));
  let busy = $state(false);
  const guest = me().role === 'guest';

  async function startWeekly() {
    busy = true;
    const r = await api<{ id: number }>('POST', '/api/exam/weekly/start');
    go(`#/exam/${r.id}`);
  }
  async function startMock() {
    busy = true;
    try {
      const r = await api<{ id: number }>('POST', '/api/exam/mock/start', { ...opt });
      go(`#/exam/${r.id}`);
    } catch (e) {
      toast(errMsg(e));
      busy = false;
    }
  }
</script>

<Loading promise={load}>
  {#snippet children(d)}
    {@const w = d.weekly}
    {@const scopes: [Scope, string][] = [['thisweek', `이번 주 (${d.scopes.thisweek}자)`], ['lastweek', `지난주 (${d.scopes.lastweek}자)`], ['all', `배운 한자 전체 (${d.scopes.all}자)`], ['wrong', `오답 노트 (${d.scopes.wrong}자)`]]}
    <div class="page narrow">
      <div class="page-title">
        <h1>시험</h1>
        <span class="jp" lang="ja">試験</span>
      </div>
      <Say
        mood="happy"
        text={guest ? '모의 시험은 손님도 볼 수 있어요. 주간 시험은 회원가입 후에 열려요.' : '주간 시험 전에 모의 시험으로 실력을 확인해 봐요!'}
      />

      <section class="card fan" style="display:flex;align-items:center;gap:14px">
        <div class="stamp" lang="ja" style="width:52px;height:52px;font-size:24px">試</div>
        <div class="col" style="flex:1;gap:3px">
          <b>{weekLabel(w.week)} 주간 시험</b>
          <span class="small muted">
            {w.state === 'ineligible'
              ? '이번 주에 10자 이상 배우면 열려요'
              : w.state === 'guest'
                ? '회원가입하면 볼 수 있어요'
                : `이번 주 ${w.scopeCount}자 · 50문항 · 15분 · 토·일만`}
          </span>
        </div>
        {#if w.state === 'closed'}<span class="chip">토요일 열림 D-{w.dday}</span>
        {:else if w.state === 'open'}<button class="btn small" type="button" disabled={busy} onclick={startWeekly}>응시하기</button>
        {:else if w.state === 'running'}<a class="btn small" href="#/exam/{w.examId}">이어서 풀기</a>
        {:else if w.state === 'done'}<a class="btn ghost small" href="#/exam/{w.examId}">{w.grade} · 결과 보기</a>
        {:else if w.state === 'ineligible'}<span class="chip">이번 주 시험 없음</span>
        {:else if w.state === 'guest'}<a class="btn small" href="#/login">회원가입</a>{/if}
      </section>

      <section class="card fan col" style="border:2px solid var(--indigo);gap:12px">
        <div style="display:flex;align-items:baseline;gap:8px">
          <span lang="ja" style="font-family:var(--mincho);font-size:18px;font-weight:800;color:var(--indigo)">模擬</span><b style="font-size:16px">
            모의 주간 시험
          </b>
        </div>
        <span class="small muted" style="margin-top:-6px">주간 시험과 같은 시험지로 언제든, 몇 번이든 풀 수 있어요. 등급은 기록되지 않아요.</span>
        {#if d.scopes.all < 3}<div class="note">세트를 하루 이상 진행하면 모의 시험을 볼 수 있어요.</div>{/if}
        <div class="col" style="gap:6px">
          <b class="small">범위</b>
          <div style="display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:6px">
            {#each scopes as [k, label] (k)}<button
                class="opt"
                type="button"
                aria-pressed={opt.scope === k}
                disabled={d.scopes[k] < 3}
                onclick={() => (opt.scope = k)}
              >
                {label}
              </button>{/each}
          </div>
        </div>
        <div style="display:flex;gap:12px;flex-wrap:wrap">
          <div class="col" style="flex:1;gap:6px;min-width:200px">
            <b class="small">문항 수</b>
            <div class="seg">
              {#each [10, 20, 50] as n (n)}<button class="opt" type="button" aria-pressed={opt.count === n} onclick={() => (opt.count = n)}>
                  {n}문항
                </button>{/each}
            </div>
          </div>
          <div class="col" style="gap:6px">
            <b class="small">시간 제한</b>
            <button class="opt" type="button" role="switch" aria-checked={opt.timer} onclick={() => (opt.timer = !opt.timer)}>
              {opt.timer ? `켜짐 · ${min}분` : '꺼짐'}
            </button>
          </div>
        </div>
        {#if d.runningMock}<a class="btn ghost block" href="#/exam/{d.runningMock}">풀던 모의 시험 이어서 하기</a>{/if}
        <button class="btn block" type="button" disabled={busy || d.scopes[opt.scope] < 3} onclick={startMock}>
          모의 시험 시작 · {opt.count}문항{opt.timer ? ` · ${min}분` : ''}
        </button>
      </section>

      <section class="col" style="gap:6px">
        <b style="font-size:14px">지난 주간 시험</b>
        {#each d.history as x (x.id)}
          <a class="card" href="#/exam/{x.id}" style="display:flex;align-items:center;gap:12px;text-decoration:none;color:var(--ink);padding:8px 12px">
            <div class="stamp" style="width:38px;height:38px;font-size:17px">{x.grade}</div>
            <span style="flex:1">{weekLabel(x.week)}</span><span class="small muted">{x.score} / {x.total}</span>
          </a>
        {:else}
          <span class="small muted">아직 본 주간 시험이 없어요.</span>
        {/each}
      </section>
    </div>
  {/snippet}
</Loading>
