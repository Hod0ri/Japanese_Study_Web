<script lang="ts">
  // 오늘의 세트: 복습 → 본학습(카드 + 확인 퀴즈) → 예습 → 완료
  import { K, me, go } from '../lib/state.svelte';
  import { api, loadProgress } from '../lib/api';
  import { speak, kanjiChars, errMsg } from '../lib/util';
  import { TYPE_LABEL, whyChip } from '../lib/quiz';
  import type { QResult, Step, StepRes, Summary, Today } from '../lib/types';
  import FlowHead from '../components/FlowHead.svelte';
  import Quiz from '../components/Quiz.svelte';
  import KanjiCard from '../components/KanjiCard.svelte';
  import ReadingLabel from '../components/ReadingLabel.svelte';
  import Mascot from '../components/Mascot.svelte';
  import ExtraMenu from '../components/ExtraMenu.svelte';

  const STEPS = ['一 復習', '二 本学習', '三 予習'];
  const STEP_IDX: Record<Step, number> = { review: 0, lesson: 1, preview: 2, done: 3 };
  const user = me();

  let t = $state<Today | null>(null); // 오늘의 세트
  let sum = $state<Summary | null>(null); // 완료 요약
  let err = $state('');
  let saving = $state(false);
  let counter = $state('');
  // 본학습: 카드 i번째 / 확인 퀴즈
  let i = $state(0);
  let quiz = $state(false);

  async function reload() {
    try {
      const r = await api<Today>('GET', '/api/today');
      t = r;
      i = 0;
      quiz = false;
      saving = false;
      counter = '';
      if (r.step === 'done') {
        if (!r.summary) return go('#/');
        sum = r.summary;
      }
    } catch (e) {
      err = errMsg(e);
    }
  }
  loadProgress()
    .then(reload)
    .catch((e) => (err = errMsg(e)));

  // 저장 실패 시 오류 화면을 띄우고 null 을 돌려준다 (저장 중 화면에 멈추지 않게)
  async function post(step: Exclude<Step, 'done'>, results: QResult[]) {
    saving = true;
    try {
      return await api<StepRes>('POST', '/api/today/step', { step, results });
    } catch (e) {
      err = errMsg(e);
      saving = false;
      return null;
    }
  }
  const progress = (j: number, n: number) => (counter = `${Math.min(j + 1, n)} / ${n}`);

  const hideLearned = user.furigana === 'hide_learned';
  const L = $derived(t?.lesson);
  const k = $derived(L && t?.step === 'lesson' ? K(L.kanji[i]) : null);
  $effect(() => {
    if (k && !quiz && user.autoplay) speak(k.readings[0]?.ex[0]?.r || k.c);
  });

  function move(d: number) {
    if (!L) return;
    if (d > 0 && i === L.kanji.length - 1) {
      quiz = true;
      counter = '';
    } else i = Math.max(0, i + d);
    window.scrollTo(0, 0);
  }
  function onKey(e: KeyboardEvent) {
    if (!k || quiz || (e.target as HTMLElement | null)?.tagName === 'INPUT') return;
    if (e.key === 'ArrowRight') move(1);
    if (e.key === 'ArrowLeft' && i > 0) move(-1);
  }
  async function finishPreview(e: MouseEvent) {
    (e.currentTarget as HTMLButtonElement).disabled = true;
    const r = await post('preview', []);
    if (!r) return;
    if (!r.summary) return reload();
    sum = r.summary;
    if (t) t = { ...t, step: 'done' };
    saving = false;
  }
</script>

<svelte:window onkeydown={onKey} />

<div class="flow">
  {#if err}
    <div class="center-msg">{err}<br /><a href="#/">홈으로</a></div>
  {:else if !t}
    <div class="center-msg">불러오는 중…</div>
  {:else if saving}
    <FlowHead steps={STEPS} cur={STEP_IDX[t.step]} closeLabel="세트 나가기" />
    <div class="center-msg">저장하는 중…</div>
  {:else if t.step === 'review'}
    <!-- ① 복습 -->
    <FlowHead steps={STEPS} cur={0} {counter} closeLabel="세트 나가기" />
    <div style="display:flex;flex-direction:column;flex:1">
      <Quiz
        questions={t.reviewQuestions}
        storeKey="set:{t.date}:review"
        onProgress={progress}
        chips={(q) => [whyChip(q), { cls: '', text: TYPE_LABEL[q.type] || '' }]}
        onDone={async (results) => {
          if (await post('review', results)) reload();
        }}
      />
    </div>
  {:else if t.step === 'lesson' && !quiz && L && k}
    <!-- ② 본학습 카드 -->
    <FlowHead steps={STEPS} cur={1} counter="{i + 1} / {L.kanji.length}" closeLabel="세트 나가기" />
    <div class="small muted" style="text-align:center">{L.label}</div>
    {#key k.id}<KanjiCard {k} {hideLearned} write="trace" />{/key}
    <div
      style="display:grid;grid-template-columns:1fr 2fr;gap:8px;margin-top:auto;position:sticky;bottom:0;padding-bottom:env(safe-area-inset-bottom);background:var(--bg)"
    >
      <button class="btn ghost" type="button" disabled={i === 0} onclick={() => move(-1)}>이전</button>
      <button class="btn" type="button" onclick={() => move(1)}>{i === L.kanji.length - 1 ? '확인 퀴즈 풀기' : '다음 한자'}</button>
    </div>
  {:else if t.step === 'lesson' && L}
    <!-- ② 본학습 확인 퀴즈 -->
    <FlowHead steps={STEPS} cur={1} {counter} closeLabel="세트 나가기" />
    <div style="text-align:center"><span class="chip blue">확인 퀴즈</span></div>
    <div style="display:flex;flex-direction:column;flex:1">
      <Quiz
        questions={t.lessonQuiz}
        storeKey="set:{t.date}:lesson"
        onProgress={progress}
        onDone={async (results) => {
          if (await post('lesson', results)) reload();
        }}
      />
    </div>
  {:else if t.step === 'preview' && t.preview}
    <!-- ③ 예습 -->
    {@const P = t.preview}
    <FlowHead steps={STEPS} cur={2} closeLabel="세트 나가기" />
    <div style="display:flex;gap:14px;align-items:flex-start;padding:4px">
      <h1 lang="ja" style="margin:0;writing-mode:vertical-rl;font-family:var(--mincho);font-size:26px;font-weight:800;letter-spacing:6px;color:var(--indigo)">
        明日の漢字
      </h1>
      <div class="col" style="gap:6px;padding-top:4px">
        <b style="font-size:20px">내일 배울 한자</b>
        <span class="small muted" style="line-height:1.5">외우려 하지 말고 얼굴만 익혀 두세요. 내일 본학습에서 다시 만나요.</span>
        <span class="chip pink" style="align-self:flex-start">{P.label}</span>
      </div>
    </div>
    <div class="col">
      {#each P.kanji as id (id)}
        {@const pk = K(id)}
        {@const core = pk.readings.filter((x) => pk.core.includes(x.key))}
        <div class="card fan" style="display:flex;align-items:center;gap:14px;padding:10px 14px">
          <span
            lang="ja"
            style="width:60px;height:60px;flex-shrink:0;border-radius:8px;background:var(--bg);display:flex;align-items:center;justify-content:center;font-family:var(--mincho);font-size:40px;font-weight:800"
          >
            {pk.c}
          </span>
          <div class="col" style="flex:1;gap:2px;min-width:0">
            <b style="font-size:16px">{pk.hun.join(' / ')}</b>
            <span class="small" style="display:flex;gap:6px;flex-wrap:wrap">
              {#each core as x (x.key)}<span class="chip {x.type === 'on' ? 'blue' : 'green'}"><ReadingLabel {x} /></span>{/each}
            </span>
          </div>
          <button
            class="iconbtn"
            type="button"
            onclick={() => speak(core[0]?.ex[0]?.r || pk.c)}
            aria-label="{pk.c} 발음 듣기"
            style="border:1px solid var(--line);border-radius:50%;color:var(--indigo)"
          >
            ▶
          </button>
        </div>
      {/each}
    </div>
    <button class="btn block" type="button" style="margin-top:auto" onclick={finishPreview}>오늘의 세트 완료</button>
  {:else if sum}
    <!-- 완료 -->
    {@const m = Math.floor(sum.seconds / 60)}
    <div class="wave" style="margin:-6px -16px 0;padding:28px 16px;display:flex;flex-direction:column;align-items:center;gap:12px">
      <div class="row" style="gap:20px">
        <Mascot mood="happy" size={80} />
        <div
          class="stamp"
          lang="ja"
          style="width:104px;height:104px;background:var(--bg);border:4px solid var(--shu);box-shadow:inset 0 0 0 3px var(--bg),inset 0 0 0 5px var(--shu);font-size:54px;transform:rotate(-12deg)"
        >
          済
        </div>
      </div>
      <h1 style="margin:0;font-size:22px">오늘의 세트 완료</h1>
      <span style="font-size:13px;opacity:.9">{m ? m + '분 ' : ''}{sum.seconds % 60}초 · {sum.streak}일 연속 학습</span>
    </div>
    <section class="card fan" style="padding:6px 16px">
      {#each [['復習', '복습', sum.reviewTotal ? `${sum.reviewCorrect} / ${sum.reviewTotal} 정답` : '없음'], ['本学', `본학습 ${sum.lesson ? kanjiChars(sum.lesson.kanji) : ''}`, sum.lesson ? '5자 학습' : '없음'], ['予習', `예습 ${sum.preview ? kanjiChars(sum.preview.kanji) : ''}`, sum.preview ? '5자 미리 봄' : '없음']] as [a, b, c], j (j)}
        <div class="between" style="padding:12px 0;border-bottom:{j < 2 ? '1px solid var(--soft)' : 'none'}">
          <span lang="ja" style="width:40px;font-family:var(--mincho);font-weight:800;color:var(--indigo)">{a}</span>
          <span lang="ja" style="flex:1;font-size:14px">{b}</span><b style="font-size:14px">{c}</b>
        </div>
      {/each}
    </section>
    {#if sum.badges?.length}<section class="card blue"><b>새 배지를 받았어요: </b>{sum.badges.map((b) => b.name).join(', ')}</section>{/if}
    {#if sum.tomorrow.length}
      <section class="card pink col">
        <b style="font-size:13px;color:var(--sakura)">내일 복습에 들어갈 한자</b>
        <div style="display:flex;gap:6px;flex-wrap:wrap">
          {#each sum.tomorrow as x (x.k)}
            <span
              lang="ja"
              style="width:36px;height:36px;border-radius:8px;background:#fff;display:flex;align-items:center;justify-content:center;font-family:var(--mincho);font-size:20px;font-weight:800;color:{x.why ===
              'wrong'
                ? 'var(--sakura)'
                : 'var(--indigo)'}"
            >
              {K(x.k).c}
            </span>
          {/each}
        </div>
        <span class="small muted">오늘 배운 한자는 남색, 오늘 틀린 한자는 분홍색</span>
      </section>
    {/if}
    <ExtraMenu />
    <a class="btn ghost block" href="#/" style="margin-top:auto">홈으로</a>
  {/if}
</div>
