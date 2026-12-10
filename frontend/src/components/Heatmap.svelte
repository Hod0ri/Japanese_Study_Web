<script lang="ts">
  // 최근 16주 날짜별 학습 기록
  import type { Records } from '../lib/types';
  let { rec }: { rec: Pick<Records, 'days' | 'from' | 'date'> } = $props();
  const cells = $derived.by(() => {
    const map = new Map(rec.days.map((d) => [d.date, d]));
    const start = new Date(rec.from + 'T00:00:00Z');
    const out: { hidden?: boolean; cls?: string; title?: string }[] = [];
    const pad = (start.getUTCDay() + 6) % 7;
    for (let i = 0; i < pad; i++) out.push({ hidden: true });
    for (let i = 0; i < 112; i++) {
      const d = new Date(start.getTime() + i * 864e5).toISOString().slice(0, 10);
      if (d > rec.date) break;
      const x = map.get(d);
      let cls = '';
      if (x?.freeze_used) cls = 'fz';
      else if (x?.goal_met) cls = x.answered >= 25 ? 'l3' : 'l2';
      else if (x?.answered) cls = 'l1';
      out.push({ cls, title: `${d}${x?.goal_met ? ' · 세트 완료' : x?.freeze_used ? ' · 프리즈 사용' : x?.answered ? ` · ${x.answered}문제` : ''}` });
    }
    return out;
  });
</script>

<div class="heat" role="img" aria-label="최근 16주 날짜별 학습 기록">
  {#each cells as c, i (i)}{#if c.hidden}<i style="visibility:hidden"></i>{:else}<i class={c.cls} title={c.title}></i>{/if}{/each}
</div>
