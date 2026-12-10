<script lang="ts">
  // 추가 학습 메뉴 카드 (완료 화면·홈에서 사용): 다음 세트 / 복습 더 하기 / 쓰기 연습
  import { data } from '../lib/state.svelte';
  import { api } from '../lib/api';
  import type { ExtraInfo } from '../lib/types';
  let x = $state<ExtraInfo | null>(null);
  let loading = $state(true);
  api<ExtraInfo>('GET', '/api/extra')
    .then((r) => (x = r))
    .catch(() => {})
    .finally(() => (loading = false));
  const S = $derived(x?.sets || { target: 0, done: 0 });
  const next = $derived(S.target > S.done);
  const show = $derived(!!x && x.open && (!!x.lesson || x.review > 0));
</script>

{#if loading}
  <section class="card col" style="gap:10px"><span class="small muted">불러오는 중…</span></section>
{:else if show && x}
  <section class="card col" style="gap:10px">
    <div class="between">
      <b style="font-size:14px">
        <span lang="ja" style="color:var(--indigo);font-family:var(--mincho);margin-right:6px">追加</span>{next
          ? `오늘 목표 ${S.target}세트 중 ${S.done}세트 완료`
          : '추가 학습'}
      </b>
      {#if x.extraToday}<span class="chip blue">오늘 {x.extraToday}자 더 배움</span>{/if}
    </div>
    {#if x.lesson}<span class="small muted">{x.lesson.label} · 더 배운 한자는 내일 복습에 들어가요</span>{/if}
    {#if x.lesson}
      <a class="btn block" href="#/extra/lesson">
        {next ? `다음 세트 (${S.done + 1} / ${S.target}) ` : '한 레슨 더 '}<span lang="ja" style="font-family:var(--mincho);margin-left:6px">
          {x.lesson.kanji.map((id) => data.K.get(id)?.c || '').join('')}
        </span>
      </a>
    {/if}
    {#if x.review}
      <a class="btn ghost block" href="#/extra/review">복습 더 하기 ({x.review}자)</a>
      <a class="btn ghost block" href="#/extra/write">
        <span lang="ja" style="font-family:var(--mincho);margin-right:6px">書</span>쓰기 연습 ({Math.min(8, x.review)}자)
      </a>
    {/if}
  </section>
{/if}
