<script lang="ts">
  // 음독 가타카나/히라가나 전환 버튼
  import { app, toast } from '../lib/state.svelte';
  import { setOnKana } from '../lib/api';
  const hira = $derived(app.user?.onKana === 'hira');
</script>

<button
  class="btn ghost small onk-toggle"
  type="button"
  aria-pressed={hira}
  title="음독을 가타카나/히라가나로 바꿔 보기"
  onclick={() => setOnKana(hira ? 'kata' : 'hira', toast)}
>
  {hira ? '음독 かな' : '음독 カナ'}
</button>
