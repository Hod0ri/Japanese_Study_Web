<script lang="ts">
  // 추가 학습: 복습 더 하기 / 쓰기 연습
  import { app } from '../lib/state.svelte';
  import { errMsg } from '../lib/util';
  import type { ExtraReviewRes, QResult } from '../lib/types';
  import { api, loadProgress } from '../lib/api';
  import { TYPE_LABEL, whyChip } from '../lib/quiz';
  import FlowHead from '../components/FlowHead.svelte';
  import Quiz from '../components/Quiz.svelte';
  import ExtraDone from './ExtraDone.svelte';
  import ExtraError from './ExtraError.svelte';

  let { kind = 'review' }: { kind?: 'review' | 'write' } = $props();
  const title = $derived(kind === 'write' ? '쓰기 연습' : '복습 더 하기');
  let d = $state<ExtraReviewRes | null>(null);
  let err = $state('');
  let saving = $state(false);
  let done = $state<{ line: string; sub: string } | null>(null);
  let counter = $state('');
  const first = () => loadProgress().then(() => api<ExtraReviewRes>('GET', `/api/extra/${kind}`));
  first()
    .then((r) => (d = r))
    .catch((e) => (err = errMsg(e)));

  async function finish(results: QResult[]) {
    saving = true;
    try {
      const r = await api<{ correct: number; total: number }>('POST', '/api/extra/review', { results });
      app.progress = null;
      done = {
        line: `${r.total}자 중 ${r.correct}자 ${kind === 'write' ? '잘 썼어요' : '정답'}`,
        sub: r.correct < r.total ? '틀린 한자는 내일 복습에 다시 나와요.' : '모두 맞혔어요!',
      };
    } catch (e) {
      err = errMsg(e);
    }
    saving = false;
  }
</script>

<div class="flow">
  {#if err}
    <FlowHead {title} closeLabel="추가 학습 나가기" /><ExtraError msg={err} />
  {:else if done}
    <FlowHead {title} closeLabel="추가 학습 나가기" /><ExtraDone {...done} />
  {:else if !d}
    <div class="center-msg">불러오는 중…</div>
  {:else if saving}
    <FlowHead {title} closeLabel="추가 학습 나가기" />
    <div class="center-msg">저장하는 중…</div>
  {:else}
    <FlowHead {title} {counter} closeLabel="추가 학습 나가기" />
    <div style="display:flex;flex-direction:column;flex:1">
      <Quiz
        questions={d.questions}
        onProgress={(i, n) => (counter = `${Math.min(i + 1, n)} / ${n}`)}
        chips={(q) => [whyChip(q, { due: '익히는 중' }), { cls: '', text: TYPE_LABEL[q.type] || '' }]}
        onDone={finish}
      />
    </div>
  {/if}
</div>
