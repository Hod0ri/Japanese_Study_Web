<script lang="ts">
  // 시험지 응시(답은 2초마다 자동 저장, 시간이 끝나면 자동 제출)와 채점 결과
  import { onDestroy } from 'svelte';
  import { data, toast } from '../lib/state.svelte';
  import { errMsg } from '../lib/util';
  import type { Area, Exam } from '../lib/types';
  import { api } from '../lib/api';
  import Icon from '../components/Icon.svelte';
  import Mascot from '../components/Mascot.svelte';
  import ExamStem from './ExamStem.svelte';
  import PaperHead from './PaperHead.svelte';
  import PaperSide from './PaperSide.svelte';

  let { id }: { id: string } = $props();
  const GRADE_JP: Record<string, string> = { S: '秀', A: '優', B: '良', C: '可', D: '再' };

  let ex = $state<Exam | null>(null);
  let err = $state('');
  let answers = $state<Record<string, number>>({});
  let left = $state<number | null>(null); // 남은 시간(ms)
  let finished = false;
  let submitting = $state(false);
  let showWrong = $state(false);
  let dirty = false;
  let saving: Promise<unknown> | null = null;
  let saveTimer = 0;
  let tickTimer = 0;

  const first = () =>
    api<Exam>('GET', `/api/exam/${id}`)
      .then(start)
      .catch((e) => (err = errMsg(e)));
  first();

  function start(r: Exam) {
    ex = r;
    if (r.status !== 'open') return;
    answers = { ...r.answers };
    const offset = r.serverNow - Date.now();
    saveTimer = window.setInterval(save, 2000);
    if (r.deadline) {
      const update = () => {
        const ms = r.deadline - (Date.now() + offset);
        left = Math.max(0, ms);
        if (ms <= 0) submit(true);
      };
      update();
      tickTimer = window.setInterval(update, 1000);
    }
  }
  function save() {
    if (!ex || !dirty || finished) return;
    dirty = false;
    saving = api('PUT', `/api/exam/${ex.id}/answers`, { answers: $state.snapshot(answers) }).catch(() => {
      dirty = true;
    });
  }
  function stop() {
    clearInterval(tickTimer);
    clearInterval(saveTimer);
  }
  // 화면을 떠나면 마지막 답을 저장한다
  onDestroy(() => {
    stop();
    save();
  });

  function choose(no: number, ci: number) {
    answers[no] = ci;
    dirty = true;
  }
  async function submit(auto: boolean) {
    if (!ex || finished) return;
    const rest = ex.total - Object.keys(answers).length;
    if (!auto && rest > 0 && !confirm(`아직 답하지 않은 문항이 ${rest}개 있어요. 제출할까요?`)) return;
    finished = true;
    submitting = true;
    stop();
    if (auto) toast('시간이 끝나 자동으로 제출했어요.');
    await saving;
    try {
      ex = await api<Exam>('POST', `/api/exam/${ex.id}/submit`, { answers: $state.snapshot(answers) });
      window.scrollTo(0, 0);
    } catch (e) {
      err = errMsg(e);
    }
    submitting = false;
  }
  const mmss = (ms: number) => `${String(Math.floor(ms / 60e3)).padStart(2, '0')}:${String(Math.floor((ms % 60e3) / 1000)).padStart(2, '0')}`;
</script>

{#if err}
  <div class="center-msg">{err}<br /><a href="#/exam">시험으로</a></div>
{:else if !ex}
  <div class="center-msg">불러오는 중…</div>
{:else if ex.status === 'open'}
  {@const total = ex.total}
  <!-- 시험지 -->
  <div class="desk">
    <header class="exam-bar">
      <a class="iconbtn" href="#/exam" aria-label="나가기 (답은 저장돼요)"><Icon name="close" /></a>
      <span class="timer" class:low={left != null && left < 60e3}>
        <Icon name="clock" /><span>{ex.deadline ? (left == null ? '—' : mmss(left)) : '시간 제한 없음'}</span>
      </span>
      <span style="flex:1;text-align:center;font-size:12px;opacity:.8">{Object.keys(answers).length} / {ex.total} 답함</span>
      <button class="btn" type="button" disabled={submitting} onclick={() => submit(false)}>제출</button>
    </header>
    <div class="paper-wrap">
      <article class="paper">
        <div class="paper-body">
          <PaperHead {ex}>
            {#snippet score()}<td style="text-align:right;color:var(--muted)">/ {total}</td>{/snippet}
          </PaperHead>
          {#each ex.sections.filter((s) => s.from) as s (s.sec)}
            <section class="col" style="gap:4px">
              <div class="sec-title"><span class="jp" lang="ja">{s.jp}</span><span class="ko">{s.ko} ({s.from}–{s.to}번)</span></div>
              <div class="qs">
                {#each ex.items.filter((it) => it.sec === s.sec) as it (it.no)}
                  <div class="q">
                    <div class="stem"><span class="no">{it.no}.</span><ExamStem {it} /></div>
                    {#if it.type === 'cloze' || it.type === 'reading'}<span class="s-ko">{it.prompt.ko}</span>{/if}
                    <div class="bubbles">
                      {#each it.choices as c, ci (ci)}
                        <button
                          class="bub"
                          type="button"
                          aria-pressed={answers[it.no] === ci}
                          aria-label="{it.no}번 {ci + 1}번 {c}"
                          onclick={() => choose(it.no, ci)}
                        >
                          <span class="o">{ci + 1}</span><span
                            class={it.type === 'reading' ? 'kana' : it.type === 'meaning' ? '' : 'ja'}
                            lang={it.type === 'meaning' ? 'ko' : 'ja'}
                          >
                            {c}
                          </span>
                        </button>
                      {/each}
                    </div>
                  </div>
                {/each}
              </div>
            </section>
          {/each}
          <button class="btn block" type="button" style="background:var(--shu)" disabled={submitting} onclick={() => submit(false)}>답안 제출</button>
        </div>
        <PaperSide {ex} />
      </article>
    </div>
  </div>
{:else if ex.result}
  <!-- 채점 결과 -->
  {@const r = ex.result}
  {@const exr = ex}
  {@const lowest: Area | undefined = r.areas.filter((a) => a.total).sort((a, b) => a.score / a.total - b.score / b.total)[0]}
  {@const mood = ['S', 'A', 'B'].includes(r.grade) ? 'happy' : r.grade === 'D' ? 'sad' : 'normal'}
  <div class="desk">
    <header class="exam-bar">
      <a class="iconbtn" href="#/exam" aria-label="닫기"><Icon name="close" /></a><b style="flex:1">채점 결과</b><Mascot {mood} size={40} />
    </header>
    <div class="paper-wrap">
      <article class="paper">
        <div class="paper-body">
          <div class="grade-stamp" role="img" aria-label="등급 {r.grade}"><b>{r.grade}</b><span lang="ja">{GRADE_JP[r.grade]}</span></div>
          <PaperHead {ex}>
            {#snippet score()}<td style="text-align:right;white-space:nowrap;padding:0 8px">
                <span class="pen" style="font-size:34px;line-height:1">{r.score}</span><span class="muted"> / {r.total}</span>
              </td>{/snippet}
          </PaperHead>
          <table class="area">
            <tbody>
              <tr><th style="text-align:left">영역</th><th>점수</th><th>정답률</th></tr>
              {#each r.areas.filter((a) => a.total) as a (a.sec)}
                <tr>
                  <td><span lang="ja" style="font-family:var(--mincho);font-weight:800">{['一', '二', '三'][a.sec - 1]}</span> {a.label}</td>
                  <td style="text-align:center">{a.score} / {a.total}</td>
                  <td style="text-align:center;font-weight:600;color:{a === lowest && a.score < a.total ? 'var(--shu)' : 'inherit'}">
                    {Math.round((a.score / a.total) * 100)}%
                  </td>
                </tr>
              {/each}
            </tbody>
          </table>
          <div class="col" style="gap:6px">
            <b class="small">답안 채점</b>
            <div class="marks">
              {#each r.marks as m (m.no)}
                <div class={m.ok ? 'ok' : 'ng'}>
                  {m.no}{#if !m.ok}<span>
                      <svg
                        width="26"
                        height="26"
                        viewBox="0 0 24 24"
                        fill="none"
                        stroke="#C2412D"
                        stroke-width="2.4"
                        stroke-linecap="round"
                        stroke-linejoin="round"
                        aria-label="오답"
                        role="img"
                      >
                        <path d="M4 12l5 6L20 4" />
                      </svg>
                    </span>{/if}
                </div>
              {/each}
            </div>
          </div>
          {#if r.wrong.length}
            <div class="row" style="flex-wrap:wrap;gap:8px">
              <b class="small">틀린 한자</b>
              {#each r.wrong.slice(0, 10) as k (k)}
                <a
                  href="#/kanji/{k}"
                  lang="ja"
                  style="width:34px;height:34px;border:1px solid #BDB5A8;display:flex;align-items:center;justify-content:center;font-family:var(--mincho);font-size:20px;font-weight:800;text-decoration:none;color:var(--ink)"
                >
                  {data.K.get(k)?.c}
                </a>
              {/each}
            </div>
          {/if}
          {#if r.prev}<span class="small muted">지난주 {r.prev.grade} ({r.prev.score}점) → 이번 주 {r.grade} ({r.score}점)</span>{/if}
          {#if r.comment}<p class="pen" style="margin:0;font-size:22px;line-height:1.25;transform:rotate(-1.2deg)">{r.comment}</p>{/if}
          <span class="small muted">
            {ex.kind === 'mock' ? '모의 시험 결과는 기록과 등급에 반영되지 않아요.' : '틀린 한자는 다음 주 월~수요일 복습 맨 앞에 나와요.'}
          </span>
          {#if showWrong}
            <div class="col" style="gap:8px">
              {#each exr.items.filter((it) => exr.answers[it.no] !== it.answer) as it (it.no)}
                <div class="q" style="border-bottom:1px dashed var(--line2)">
                  <div class="stem"><span class="no">{it.no}.</span><ExamStem {it} /></div>
                  <div style="font-size:13px;padding-left:36px">
                    <span style="color:var(--green);font-weight:700">정답 {it.choices[it.answer]}</span>
                    {#if ex.answers[it.no] != null}<span style="color:var(--sakura);margin-left:10px">고른 답 {it.choices[ex.answers[it.no]]}</span>{:else}<span
                        class="muted"
                        style="margin-left:10px"
                      >
                        미응답
                      </span>{/if}
                    <a href="#/kanji/{it.kanji}" style="margin-left:10px">한자 보기</a>
                  </div>
                </div>
              {/each}
            </div>
          {/if}
          <div style="display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:8px;font-family:var(--sans)">
            <button class="btn ghost" type="button" onclick={() => (showWrong = !showWrong)}>{showWrong ? '틀린 문제 접기' : '틀린 문제 보기'}</button>
            <a class="btn" href="#/exam">확인</a>
          </div>
        </div>
        <PaperSide {ex} />
      </article>
    </div>
  </div>
{/if}
