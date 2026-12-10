<script lang="ts">
  // 문제를 하나씩 보여 준다. 틀린 문제는 끝에 한 번 더 낸다. 진행 상황은 key 로 저장해 두어 새로고침해도 이어서 푼다.
  import { tick, untrack } from 'svelte';
  import { K, W } from '../lib/state.svelte';
  import { store, speak } from '../lib/util';
  import { isWordQ, isWriteQ, writeMode, choiceClass, speakText, type Chip } from '../lib/quiz';
  import { writeOk, type PadResult } from '../lib/pad';
  import type { Question, QResult } from '../lib/types';
  import QuestionBody from './QuestionBody.svelte';
  import Explain from './Explain.svelte';
  import Mascot from './Mascot.svelte';
  import WritePad from './WritePad.svelte';

  interface Props {
    questions: Question[];
    storeKey?: string | null; // 진행 상황 저장 키 (없으면 저장 안 함)
    chips?: ((q: Question) => Chip[]) | null; // 문제 위의 칩
    onProgress?: ((i: number, n: number) => void) | null;
    onDone: (results: QResult[]) => void;
  }
  let { questions, storeKey = null, chips = null, onProgress = null, onDone }: Props = $props();

  interface Progress {
    n: number;
    i: number;
    order: number[];
    retried: number[];
    results: QResult[];
  }
  // 처음 받은 문제 목록으로 진행 상태를 만든다 (목록이 바뀌면 부모가 이 컴포넌트를 새로 만든다)
  const st: Progress = untrack(() => {
    const saved = storeKey ? store.get<Progress>(storeKey) : null;
    return saved && saved.n === questions.length ? saved : { n: questions.length, i: 0, order: questions.map((_, i) => i), retried: [], results: [] };
  });
  const persist = () => storeKey && store.set(storeKey, st);

  let pos = $state(-1); // 보여 주는 문제의 순번 (st.order 안의 자리)
  let answered = $state(false);
  let ok = $state(false);
  let picked = $state<number | null>(null); // 고른 보기 번호
  let written = $state<PadResult | null>(null); // 쓰기 결과 (포기하면 null)
  let last = $state(false);
  let nextBtn = $state<HTMLButtonElement | undefined>();

  const qi = $derived(pos >= 0 ? st.order[pos] : -1);
  const q: Question | null = $derived(qi >= 0 ? questions[qi] : null);
  const isRetry = $derived(pos >= questions.length);
  const isWrite = $derived(q ? isWriteQ(q) : false);
  const cc = $derived(q ? choiceClass(q) : '');
  const vw = window.innerWidth;

  function show() {
    if (st.i >= st.order.length) {
      if (storeKey) store.del(storeKey);
      onDone(st.results);
      return;
    }
    answered = false;
    ok = false;
    picked = null;
    written = null;
    pos = st.i;
    onProgress?.(st.i, st.order.length);
  }

  function pick(ci: number) {
    if (!q || answered || isWrite) return;
    picked = ci;
    record(ci === q.answer);
  }

  function write(mode: 'trace' | 'write', r: PadResult) {
    written = r;
    record(writeOk(mode, r));
  }

  /** 결과 기록 + 피드백 */
  async function record(good: boolean) {
    if (!q || answered) return;
    answered = true;
    ok = good;
    st.results.push(isWordQ(q) ? { word: q.word, card: q.card, ok: good } : { kanji: q.kanji, card: q.card, ok: good });
    if (!good && !isRetry && !st.retried.includes(qi)) {
      st.order.push(qi);
      st.retried.push(qi);
    }
    st.i++;
    last = st.i >= st.order.length;
    persist();
    await tick();
    nextBtn?.focus();
  }

  const title = $derived.by(() => {
    if (!q || !answered) return '';
    if (!isWrite) return ok ? '정답이에요' : `아쉬워요 · 정답은 ${q.choices[q.answer]}`;
    if (ok) return written && written.mistakes === 0 && !written.hints ? '완벽하게 썼어요' : '잘 썼어요';
    if (written) return '획순이나 모양을 다시 확인해요';
    return `정답은 ${isWordQ(q) ? W(q.word).t : K(q.kanji).c}`;
  });

  function onKey(e: KeyboardEvent) {
    const t = e.target as HTMLElement | null;
    if (['1', '2', '3', '4'].includes(e.key) && q && !isWrite && !answered && t?.tagName !== 'INPUT') pick(Number(e.key) - 1);
  }

  show();
</script>

<svelte:window onkeydown={onKey} />

{#if q}
  {#key pos}
    <div style="display:flex;flex-direction:column;gap:12px;flex:1">
      <div style="display:flex;justify-content:center;gap:6px;flex-wrap:wrap">
        {#if isRetry}<span class="chip pink">다시 풀기</span>{/if}
        {#each chips ? chips(q) : [] as c, i (i)}<span class="chip {c.cls}">{c.text}</span>{/each}
      </div>

      <QuestionBody {q} fill={answered && (q.type === 'cloze' || q.type === 'wcloze') ? q.choices[q.answer] : ''} />

      {#if isWrite}
        <div class="col" style="align-items:center;gap:8px">
          {#if answered && !ok}
            <!-- 틀리면 정답 획순을 따라 쓰기 본보기로 보여 준다 -->
            <div class="col" style="align-items:center;gap:4px">
              <div class="small muted">흐린 획을 따라 한 번 써 보세요</div>
              {#if isWordQ(q)}
                <WritePad chars={q.chars || []} mode="trace" size={Math.min(130 * (q.chars?.length || 1), 420, vw - 60)} compact />
              {:else}
                <WritePad chars={[K(q.kanji).c]} mode="trace" size={Math.min(240, vw - 80)} compact />
              {/if}
            </div>
          {:else if isWordQ(q)}
            {@const chars = q.chars || []}
            {@const mode = writeMode(q)}
            <WritePad {chars} {mode} size={Math.min(150 * chars.length, 480, vw - 40)} onDone={(r) => write(mode, r)} />
          {:else}
            {@const mode = writeMode(q)}
            <WritePad chars={[K(q.kanji).c]} {mode} size={Math.min(280, vw - 56)} onDone={(r) => write(mode, r)} />
          {/if}
          {#if !answered}
            <button class="btn ghost small" type="button" onclick={() => record(false)}>모르겠어요 · 정답 보기</button>
          {/if}
        </div>
      {:else}
        <div class="choices">
          {#each q.choices as c, ci (ci)}
            <button
              type="button"
              class="choice {cc}"
              class:right={answered && ci === q.answer}
              class:wrong={answered && ci !== q.answer && ci === picked}
              class:dim={answered && ci !== q.answer && ci !== picked}
              disabled={answered}
              lang={cc ? 'ja' : null}
              onclick={() => pick(ci)}
            >
              {c}
            </button>
          {/each}
        </div>
      {/if}

      {#if answered}
        <div class="feedback {ok ? 'ok' : 'ng'}">
          <div class="row">
            <Mascot mood={ok ? 'happy' : 'sad'} size={48} />
            <div class="col" style="gap:4px;flex:1">
              <div class="t">{title}</div>
              <div style="font-size:13px"><Explain {q} /></div>
            </div>
          </div>
          <div class="row" style="gap:8px">
            <button class="btn ghost" type="button" style="flex:0 0 auto" onclick={() => speak(speakText(q))} aria-label="발음 듣기">듣기</button>
            <button class="btn block" type="button" bind:this={nextBtn} onclick={show}>{last ? '마치기' : '다음'}</button>
          </div>
        </div>
      {/if}
    </div>
  {/key}
{/if}
