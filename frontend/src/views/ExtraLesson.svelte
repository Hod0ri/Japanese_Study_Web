<script lang="ts">
  // 추가 학습: 오늘의 세트를 끝낸 뒤 한 레슨(5자) 더
  import { app, K, me } from '../lib/state.svelte';
  import type { ExtraLessonRes, QResult } from '../lib/types';
  import { api, loadProgress } from '../lib/api';
  import { speak, errMsg } from '../lib/util';
  import FlowHead from '../components/FlowHead.svelte';
  import Quiz from '../components/Quiz.svelte';
  import KanjiCard from '../components/KanjiCard.svelte';
  import ExtraDone from './ExtraDone.svelte';
  import ExtraError from './ExtraError.svelte';

  const TITLE = '한 레슨 더';
  let d = $state<ExtraLessonRes | null>(null);
  let err = $state('');
  let i = $state(0);
  let quiz = $state(false);
  let saving = $state(false);
  let done = $state<{ line: string; sub: string } | null>(null);
  let counter = $state('');
  loadProgress()
    .then(() => api<ExtraLessonRes>('GET', '/api/extra/lesson'))
    .then((r) => (d = r))
    .catch((e) => (err = errMsg(e)));

  const L = $derived(d?.lesson);
  const k = $derived(L && !quiz ? K(L.kanji[i]) : null);
  const user = me();
  const hideLearned = $derived(user.furigana === 'hide_learned');
  $effect(() => {
    if (k && user.autoplay) speak(k.readings[0]?.ex[0]?.r || k.c);
  });

  function move(dir: number) {
    if (!L) return;
    if (dir > 0 && i === L.kanji.length - 1) quiz = true;
    else i = Math.max(0, i + dir);
    window.scrollTo(0, 0);
  }
  async function finish(results: QResult[]) {
    if (!L) return;
    saving = true;
    try {
      const r = await api<{ learned: number[] }>('POST', '/api/extra/lesson', { lesson: L.id, kanji: L.kanji, results });
      app.progress = null;
      done = { line: `${r.learned.map((id) => K(id).c).join('')} 5자를 더 배웠어요`, sub: '내일 복습에서 다시 만나요.' };
    } catch (e) {
      err = errMsg(e);
    }
    saving = false;
  }
</script>

<div class="flow">
  {#if err}
    <FlowHead title={TITLE} closeLabel="추가 학습 나가기" /><ExtraError msg={err} />
  {:else if done}
    <FlowHead title={TITLE} closeLabel="추가 학습 나가기" /><ExtraDone {...done} />
  {:else if !d || !L}
    <div class="center-msg">불러오는 중…</div>
  {:else if saving}
    <FlowHead title={TITLE} closeLabel="추가 학습 나가기" />
    <div class="center-msg">저장하는 중…</div>
  {:else if !quiz && k}
    <FlowHead title={TITLE} counter="{i + 1} / {L.kanji.length}" closeLabel="추가 학습 나가기" />
    <div class="small muted" style="text-align:center">{L.label}</div>
    {#key k.id}<KanjiCard {k} {hideLearned} write="trace" />{/key}
    <div
      style="display:grid;grid-template-columns:1fr 2fr;gap:8px;margin-top:auto;position:sticky;bottom:0;padding-bottom:env(safe-area-inset-bottom);background:var(--bg)"
    >
      <button class="btn ghost" type="button" disabled={i === 0} onclick={() => move(-1)}>이전</button>
      <button class="btn" type="button" onclick={() => move(1)}>{i === L.kanji.length - 1 ? '확인 퀴즈 풀기' : '다음 한자'}</button>
    </div>
  {:else}
    <FlowHead title={TITLE} {counter} closeLabel="추가 학습 나가기" />
    <div style="text-align:center"><span class="chip blue">확인 퀴즈</span></div>
    <div style="display:flex;flex-direction:column;flex:1">
      <Quiz questions={d.quiz} onProgress={(j, n) => (counter = `${Math.min(j + 1, n)} / ${n}`)} onDone={finish} />
    </div>
  {/if}
</div>
