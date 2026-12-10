<script lang="ts">
  // 홈: 오늘의 한 세트, 오늘의 단어 세트, 주간 시험, 학습 경로, 학습 기록
  import { content, go, K, me, W } from '../lib/state.svelte';
  import type { Home, Records, WordHome, Step } from '../lib/types';
  import { api } from '../lib/api';
  import { jpDate, wordText, kanjiChars } from '../lib/util';
  import Icon from '../components/Icon.svelte';
  import Say from '../components/Say.svelte';
  import Heatmap from '../components/Heatmap.svelte';
  import ExtraMenu from '../components/ExtraMenu.svelte';
  import Loading from '../components/Loading.svelte';

  const user = me();
  const load = Promise.all([api<Home>('GET', '/api/home'), api<Records>('GET', '/api/records'), api<WordHome>('GET', '/api/words/home').catch(() => null)]);
  const ORDER: Step[] = ['review', 'lesson', 'preview', 'done'];
  const BTN: Record<Step, string> = { review: '복습부터 시작하기', lesson: '본학습 이어서 하기', preview: '예습 이어서 하기', done: '오늘 세트 결과 보기' };
  const WBTN: Record<WordHome['step'], string> = { review: '단어 복습부터 시작하기', learn: '새 단어 배우기', done: '단어 세트 결과 보기' };
  const words = (ids: number[]) =>
    ids
      .slice(0, 6)
      .map((id) => wordText(W(id)))
      .join('・') + (ids.length > 6 ? '…' : '');
  let picking = $state(false);
  async function pickTarget(n: number) {
    picking = true;
    await api('POST', '/api/today/target', { n });
    go('#/');
  }
</script>

{#snippet tag(i: number, cur: number, empty: boolean)}
  {#if empty}<span class="chip">없음</span>{:else if i < cur}<span class="chip green">완료</span>{:else if i === cur}<span class="chip solid">
      지금
    </span>{:else}<span class="chip">다음</span>{/if}
{/snippet}

{#snippet setRow(i: number, cur: number, label: string, title: string, desc: string, list: string, empty: boolean, kanjiList = true)}
  <div class="set-row">
    <span class="vlabel" lang="ja" style="color:{i === cur ? 'var(--indigo)' : 'var(--muted)'}">{label}</span>
    <div style="flex:1;min-width:0;display:flex;flex-direction:column;gap:3px">
      <b style="font-size:15px">{title}</b>
      <span class="small muted">{desc}</span>
      {#if list}
        {#if kanjiList}<span class="kl" lang="ja">{list}</span>{:else}<span
            class="small"
            lang="ja"
            style="overflow:hidden;text-overflow:ellipsis;white-space:nowrap"
          >
            {list}
          </span>{/if}
      {/if}
    </div>
    {@render tag(i, cur, empty)}
  </div>
{/snippet}

<Loading promise={load}>
  {#snippet children([d, rec, wd])}
    {@const s = d.set}
    {@const cur = ORDER.indexOf(s.step)}
    {@const S = s.sets || { target: 0, done: 0, ask: false }}
    {@const more = S.target > S.done && s.step === 'done'}
    {@const reviewDesc = [
      s.reviewYesterday && `어제 배운 ${s.reviewYesterday}자`,
      s.reviewWrong && `오답 많은 ${s.reviewWrong}자`,
      s.reviewDue && `다시 볼 ${s.reviewDue}자`,
    ]
      .filter(Boolean)
      .join(' + ')}
    {@const e = d.exam}
    {@const p = d.path}
    {@const th = p.stage === 'advanced' && p.theme}
    {@const mood = s.step === 'done' ? 'happy' : 'normal'}
    {@const mtext =
      s.step === 'done'
        ? more
          ? `${S.done}세트 끝! 다음 세트도 가 볼까요?`
          : '오늘 세트 끝! 내일 또 만나요.'
        : d.mascot
          ? `자주 틀린 「${K(d.mascot.kanji).c}」, 오늘은 꼭 맞혀 봐요!`
          : '오늘도 한 세트 해 볼까요?'}
    {@const examText = (
      {
        closed: ['주간 시험 · 토요일 열림', `D-${e.dday}`, `이번 주 배운 ${e.scopeCount}자${e.lastGrade ? ` · 지난주 평가 ${e.lastGrade}` : ''}`],
        open: ['주간 시험이 열렸어요', '응시하기', `이번 주 ${e.scopeCount}자 · 50문항 · 15분`],
        running: ['주간 시험을 푸는 중이에요', '이어서', '제한 시간이 흐르고 있어요'],
        done: [`이번 주 주간 시험 ${e.grade}`, `${e.score} / ${e.total}`, '결과를 다시 볼 수 있어요'],
        ineligible: ['이번 주는 주간 시험이 없어요', '', '한 주에 10자 이상 배우면 열려요'],
        guest: ['주간 시험은 회원만 볼 수 있어요', '', '회원가입하면 지금까지의 기록이 그대로 옮겨져요'],
      } as Record<typeof e.state, string[]>
    )[e.state]}
    {@const examHref = e.state === 'done' || e.state === 'running' ? `#/exam/${e.examId}` : e.state === 'guest' ? '#/login' : '#/exam'}

    <div class="page">
      <div>
        <header class="home-head wave">
          <div style="display:flex;flex-direction:column;gap:6px">
            <span class="date" lang="ja">{jpDate(d.date)}</span>
            <h1>오늘의 한 세트</h1>
            <span style="font-size:13px;opacity:.85">{user.nickname}님 · 복습 · 본학습 · 예습 약 15분</span>
          </div>
          <div style="display:flex;flex-direction:column;align-items:center;gap:4px">
            <div class="stamp" lang="ja" style="width:58px;height:58px;border-color:#E8735E;color:#fff">
              <span style="font-size:11px">連続</span><span style="font-size:20px">{d.streak.n}</span>
            </div>
            <span style="font-size:11px;opacity:.85">{d.streak.freezes ? `프리즈 ${d.streak.freezes}` : '일 연속'}</span>
          </div>
        </header>
        <div class="home-body" style="padding:0 4px">
          <div class="grid-2">
            <div class="col" style="gap:12px">
              {#if S.ask && s.step !== 'done'}
                <!-- 오늘 몇 세트 할지 (설정이 '매일 묻기'일 때, 아직 안 정했으면) -->
                <section class="card col" style="gap:10px;border-color:var(--indigo)">
                  <div class="between"><b style="font-size:16px">오늘은 몇 세트 할까요?</b><span class="small muted">1세트 = 새 한자 5자</span></div>
                  <div style="display:grid;grid-template-columns:repeat(4,1fr);gap:6px">
                    {#each [1, 2, 3, 4] as n (n)}
                      <button
                        class="btn"
                        class:ghost={n !== 1}
                        type="button"
                        disabled={picking}
                        style="flex-direction:column;gap:0;height:56px;padding:0"
                        onclick={() => pickTarget(n)}
                      >
                        <b>{n}세트</b><span style="font-size:11px;opacity:.8">{n * 5}자</span>
                      </button>
                    {/each}
                  </div>
                  <span class="small muted">복습은 하루 한 번, 2세트부터는 본학습 5자씩 이어서 해요. 설정에서 고정할 수 있어요.</span>
                </section>
              {/if}

              <section class="card fan shadow" style="padding:18px 18px 16px">
                {#if S.target}
                  <div style="display:flex;justify-content:flex-end;margin-bottom:6px">
                    <span class="chip {S.done >= S.target ? 'green' : 'blue'}">오늘 {Math.min(S.done, S.target)} / {S.target}세트</span>
                  </div>
                {/if}
                {@render setRow(
                  0,
                  cur,
                  '復習',
                  `① 복습 ${s.review.length}자`,
                  s.review.length ? reviewDesc : '복습할 한자가 아직 없어요',
                  s.review.length ? kanjiChars(s.review, 8) : '',
                  !s.review.length,
                )}
                {@render setRow(
                  1,
                  cur,
                  '本学',
                  s.lesson ? '② 본학습 새 한자 5자' : '② 본학습',
                  s.lesson ? s.lesson.label : '새로 배울 레슨이 없어요',
                  s.lesson ? kanjiChars(s.lesson.kanji) : '',
                  !s.lesson,
                )}
                {@render setRow(
                  2,
                  cur,
                  '予習',
                  s.preview ? '③ 예습 내일 5자 미리 보기' : '③ 예습',
                  s.preview ? s.preview.label : '미리 볼 레슨이 없어요',
                  s.preview ? kanjiChars(s.preview.kanji) : '',
                  !s.preview,
                )}
                {#if more}
                  <div class="col" style="gap:6px;margin-top:12px">
                    <a class="btn block" href="#/extra/lesson">다음 세트 시작 ({S.done + 1} / {S.target})<Icon name="next" /></a>
                    <a class="btn ghost block" href="#/set">첫 세트 결과 보기</a>
                  </div>
                {:else}
                  <a class="btn block" href="#/set" style="margin-top:12px">{BTN[s.step]}<Icon name="next" /></a>
                {/if}
              </section>

              {#if wd && content().words.length}
                <!-- 오늘의 단어 세트 (한자 세트와 따로) -->
                {@const wcur = ['review', 'learn', 'done'].indexOf(wd.step)}
                {@const todo = wd.words.filter((id) => !wd.learned.includes(id))}
                <section class="card fan" style="padding:16px 18px">
                  <div class="between" style="margin-bottom:4px">
                    <h2 style="margin:0">오늘의 단어 세트</h2>
                    <a class="small" href="#/words">{wd.levels.map((l) => `N${l.lv} ${l.learned}/${l.total}`).join(' · ')}</a>
                  </div>
                  {@render setRow(
                    0,
                    wcur,
                    '復習',
                    `① 단어 복습 ${wd.review.length}개`,
                    wd.review.length ? '어제 배운 단어 · 틀린 단어 · 아직 못 익힌 단어' : '복습할 단어가 아직 없어요',
                    wd.review.length ? words(wd.review.map((r) => r.w)) : '',
                    !wd.review.length,
                    false,
                  )}
                  {@render setRow(
                    1,
                    wcur,
                    '単語',
                    `② 새 단어 ${wd.step === 'done' ? wd.learned.length : todo.length}개`,
                    `하루 ${wd.daily}개 · 뜻 · 읽기 · 쓰기`,
                    words(wd.step === 'done' ? wd.learned : todo),
                    !wd.words.length,
                    false,
                  )}
                  <a class="btn block" class:ghost={!(s.step === 'done' || wd.step === 'done')} href="#/wset" style="margin-top:12px">
                    {WBTN[wd.step]}<Icon name="next" />
                  </a>
                </section>
              {/if}

              {#if s.step === 'done' && !more}<ExtraMenu />{/if}
              <Say {mood} text={mtext} />
              {#if user.role === 'guest'}
                <a class="card blue" href="#/login" style="text-decoration:none;color:var(--ink);font-size:13px">
                  손님으로 학습 중이에요. <b>회원가입</b>하면 지금까지의 기록이 그대로 옮겨져요.
                </a>
              {/if}
            </div>

            <div class="col" style="gap:12px">
              <a class="card pink" href={examHref} style="display:flex;align-items:center;gap:14px;text-decoration:none;color:var(--ink)">
                <div
                  lang="ja"
                  style="width:48px;height:48px;border-radius:12px;background:#fff;display:flex;align-items:center;justify-content:center;font-family:var(--mincho);font-size:24px;font-weight:800;color:var(--sakura);flex-shrink:0"
                >
                  試
                </div>
                <div style="flex:1">
                  <div style="font-size:14px;font-weight:700">{examText[0]} <span style="color:var(--sakura)">{examText[1]}</span></div>
                  <div class="small muted">{examText[2]}</div>
                </div>
                <Icon name="next" />
              </a>

              <a class="card" href="#/path" style="text-decoration:none;color:var(--ink);display:flex;flex-direction:column;gap:8px">
                {#if th}
                  <div class="between">
                    <b style="font-size:14px"><span lang="ja" style="color:var(--indigo)">応用</span> 주제별 · {th.title}</b>
                    <span class="small muted">{th.learned} / {th.total}자 익힘</span>
                  </div>
                  <div class="bar"><i style="width:{(th.learned / Math.max(1, th.total)) * 100}%"></i></div>
                  <span class="small muted">학습 경로에서 주제를 바꿀 수 있어요</span>
                {:else}
                  <div class="between">
                    <b style="font-size:14px">
                      <span lang="ja" style="color:var(--indigo)">{p.stage === 'advanced' ? '応用' : '基礎'}</span> 학년별 · {p.grade}학년
                    </b>
                    <span class="small muted">{p.learned} / {p.total}자 익힘</span>
                  </div>
                  <div class="bar"><i style="width:{(p.learned / Math.max(1, p.total)) * 100}%"></i></div>
                  <span class="small muted">
                    {p.stage === 'basic'
                      ? `1·2학년 240자 중 ${p.need}자를 익히고 주간 시험 B 이상을 2번 받으면 주제별 학습이 열려요 (지금 ${p.g12}자)`
                      : '주제별 학습이 열렸어요'}
                  </span>
                {/if}
              </a>

              <section class="card">
                <div class="between">
                  <h2>학습 기록</h2>
                  <span class="small muted">최근 16주</span>
                </div>
                <div class="scroll-x"><Heatmap {rec} /></div>
                <span class="small muted">최고 {d.streak.best}일 연속</span>
              </section>
            </div>
          </div>
        </div>
      </div>
    </div>
  {/snippet}
</Loading>
