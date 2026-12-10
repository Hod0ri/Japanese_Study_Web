<script lang="ts">
  // 시험지 머리: 제목 · 이름 · 점수 · 일시 · 시간
  import type { Snippet } from 'svelte';
  import { me } from '../lib/state.svelte';
  import type { Exam } from '../lib/types';
  import { kanjiNum, weekNo, weekLabel, koDate } from '../lib/util';
  let { ex, score }: { ex: Exam; score: Snippet } = $props();
  const user = me();
  const title = $derived(ex.kind === 'weekly' ? '週末漢字テスト' : '模擬漢字テスト');
  const wk = $derived(ex.week ? `第${kanjiNum(weekNo(ex.week))}週` : '模擬試験');
  const date = $derived(koDate(new Intl.DateTimeFormat('en-CA', { timeZone: user.tz }).format(ex.started)));
</script>

<div style="text-align:center;display:flex;flex-direction:column;gap:2px">
  <span lang="ja" style="font-family:var(--mincho);font-size:12px;letter-spacing:4px;color:var(--muted)">{wk}</span>
  <h1 lang="ja">{title}</h1>
  <span class="sub">
    {ex.kind === 'weekly'
      ? `${weekLabel(ex.week || '')} 주간 한자 시험 · 범위: 이번 주 ${ex.scope.count}자`
      : `모의 주간 시험 · ${ex.total}문항 · 등급은 기록되지 않아요`}
  </span>
</div>
<table class="info">
  <tbody>
    <tr><th>이름</th><td>{user.nickname}</td><th>점수</th>{@render score()}</tr>
    <tr><th>일시</th><td>{date}</td><th>시간</th><td>{ex.deadline ? `${Math.round((ex.deadline - ex.started) / 60e3)}분` : '제한 없음'}</td></tr>
  </tbody>
</table>
