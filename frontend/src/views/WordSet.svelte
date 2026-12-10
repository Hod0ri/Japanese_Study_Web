<script lang="ts">
  // 오늘의 단어 세트: ① 복습 → ② 새 단어(카드 + 확인 퀴즈) → 완료
  import { me, W } from '../lib/state.svelte';
  import { api, loadWordProgress } from '../lib/api';
  import { speak, wordText, errMsg } from '../lib/util';
  import { TYPE_LABEL, whyChip } from '../lib/quiz';
  import type { WordToday } from '../lib/types';
  import FlowHead from '../components/FlowHead.svelte';
  import Quiz from '../components/Quiz.svelte';
  import WordCard from '../components/WordCard.svelte';
  import Mascot from '../components/Mascot.svelte';
  import Icon from '../components/Icon.svelte';

  const STEPS = ['一 復習', '二 新しい単語'];
  const STEP_IDX: Record<WordToday['step'], number> = { review: 0, learn: 1, done: 2 };
  const user = me();
  let t = $state<WordToday | null>(null);
  let err = $state('');
  let saving = $state(false);
  let counter = $state('');
  let i = $state(0);
  let quiz = $state(false);

  function show(r: WordToday) {
    t = r;
    i = 0;
    quiz = false;
    saving = false;
    counter = '';
    if (r.step === 'done') loadWordProgress().catch(() => {});
  }
  api<WordToday>('GET', '/api/words/today')
    .then(show)
    .catch((e) => (err = errMsg(e)));

  async function post(body: object) {
    saving = true;
    try {
      show(await api<WordToday>('POST', '/api/words/step', body));
    } catch (e) {
      err = errMsg(e);
    }
  }
  async function more(e: MouseEvent) {
    (e.currentTarget as HTMLButtonElement).disabled = true;
    try {
      show(await api<WordToday>('POST', '/api/words/more'));
    } catch (x) {
      err = errMsg(x);
    }
  }
  const progress = (j: number, n: number) => (counter = `${Math.min(j + 1, n)} / ${n}`);

  const ids = $derived(t?.todo || []);
  const w = $derived(t?.step === 'learn' && !quiz ? W(ids[i]) : null);
  $effect(() => {
    if (w && user.autoplay) speak(w.r);
  });
  function move(d: number) {
    if (d > 0 && i === ids.length - 1) quiz = true;
    else i = Math.max(0, i + d);
    window.scrollTo(0, 0);
  }
</script>

<div class="flow">
  {#if err}
    <div class="center-msg">{err}<br /><a href="#/">홈으로</a></div>
  {:else if !t}
    <div class="center-msg">불러오는 중…</div>
  {:else if saving}
    <FlowHead steps={STEPS} cur={STEP_IDX[t.step]} closeLabel="단어 세트 나가기" />
    <div class="center-msg">저장하는 중…</div>
  {:else if t.step === 'review'}
    <FlowHead steps={STEPS} cur={0} {counter} closeLabel="단어 세트 나가기" />
    <div style="display:flex;flex-direction:column;flex:1">
      <Quiz
        questions={t.reviewQuestions}
        storeKey="wset:{t.date}:review"
        onProgress={progress}
        chips={(q) => [whyChip(q, { yesterday: '어제 배움' }), { cls: '', text: TYPE_LABEL[q.type] || '' }]}
        onDone={(results) => post({ step: 'review', results })}
      />
    </div>
  {:else if t.step === 'learn' && !quiz && w}
    <FlowHead steps={STEPS} cur={1} counter="{i + 1} / {ids.length}" closeLabel="단어 세트 나가기" />
    {#key w.id}<WordCard {w} />{/key}
    <div
      style="display:grid;grid-template-columns:1fr 2fr;gap:8px;margin-top:auto;position:sticky;bottom:0;padding-bottom:env(safe-area-inset-bottom);background:var(--bg)"
    >
      <button class="btn ghost" type="button" disabled={i === 0} onclick={() => move(-1)}>이전</button>
      <button class="btn" type="button" onclick={() => move(1)}>{i === ids.length - 1 ? '확인 퀴즈 풀기' : '다음 단어'}</button>
    </div>
  {:else if t.step === 'learn'}
    <FlowHead steps={STEPS} cur={1} {counter} closeLabel="단어 세트 나가기" />
    <div style="text-align:center"><span class="chip blue">확인 퀴즈</span></div>
    <div style="display:flex;flex-direction:column;flex:1">
      <Quiz
        questions={t.learnQuiz}
        storeKey="wset:{t.date}:learn:{ids.join(',')}"
        onProgress={progress}
        chips={(q) => [{ cls: '', text: TYPE_LABEL[q.type] || '' }]}
        onDone={(results) => post({ step: 'learn', words: ids, results })}
      />
    </div>
  {:else}
    {@const s = t.summary || { reviewCorrect: 0, reviewTotal: 0, learned: t.learned }}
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
      <h1 style="margin:0;font-size:22px">오늘의 단어 세트 완료</h1>
    </div>
    <section class="card fan" style="padding:6px 16px">
      <div class="between" style="padding:12px 0;border-bottom:1px solid var(--soft)">
        <span lang="ja" style="width:40px;font-family:var(--mincho);font-weight:800;color:var(--indigo)">復習</span>
        <span style="flex:1;font-size:14px">복습</span><b style="font-size:14px">{s.reviewTotal ? `${s.reviewCorrect} / ${s.reviewTotal} 정답` : '없음'}</b>
      </div>
      <div class="between" style="padding:12px 0">
        <span lang="ja" style="width:40px;font-family:var(--mincho);font-weight:800;color:var(--indigo)">単語</span>
        <span style="flex:1;font-size:14px">새 단어</span><b style="font-size:14px">{t.learned.length}개</b>
      </div>
    </section>
    {#if t.learned.length}
      <section class="card col" style="gap:6px">
        <b style="font-size:13px">오늘 배운 단어</b>
        <div style="display:flex;gap:6px;flex-wrap:wrap">
          {#each t.learned as id (id)}<a class="chip" href="#/word/{id}" lang="ja" style="font-size:14px;text-decoration:none">{wordText(W(id))}</a>{/each}
        </div>
      </section>
    {/if}
    {#if t.more}<button class="btn block" type="button" onclick={more}>새 단어 {t.daily}개 더 배우기<Icon name="next" /></button>{/if}
    <a class="btn ghost block" href="#/" style="margin-top:auto">홈으로</a>
  {/if}
</div>
