<script lang="ts">
  // 학습 경로 위쪽: 한자 / JLPT 단어 전환
  let { on }: { on: 'kanji' | 'words' } = $props();
  const st = 'display:flex;align-items:center;justify-content:center;text-decoration:none';
</script>

<div class="page-title">
  <h1>학습 경로</h1>
  <span class="jp" lang="ja">学びの道</span>
</div>
<div class="seg" style="margin-bottom:4px">
  <a class="opt" href="#/path" aria-current={on === 'kanji' ? 'page' : null} style="{st};{on === 'kanji' ? '' : 'color:var(--ink)'}">한자</a>
  <a class="opt" href="#/words" aria-current={on === 'words' ? 'page' : null} style="{st};{on === 'words' ? '' : 'color:var(--ink)'}">JLPT 단어</a>
</div>
