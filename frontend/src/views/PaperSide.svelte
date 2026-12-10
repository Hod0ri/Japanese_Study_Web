<script lang="ts">
  import { kanjiNum, weekNo } from '../lib/util';
  import type { Exam } from '../lib/types';
  let { ex }: { ex: Exam } = $props();
</script>

<aside class="paper-side">
  <span class="t" lang="ja">{ex.kind === 'weekly' ? '週末漢字テスト' : '模擬漢字テスト'}</span><span class="w" lang="ja">
    {ex.week ? `第${kanjiNum(weekNo(ex.week))}週` : '模擬試験'}
  </span>
</aside>
