<script lang="ts">
  // 도트 다루마: 눈을 깜빡이고, 두리번거리고, 콩콩 뛰고, 건드리면 웃는다
  import { live, MOODS, type Mood } from '../lib/mascot';
  let { mood = 'normal', size = 56 }: { mood?: Mood; size?: number } = $props();
  let c: HTMLCanvasElement;
  let ctl: ReturnType<typeof live> | null = null;
  const delay = (-Math.random() * 3).toFixed(2);
  const LABEL: Record<string, string> = { happy: '웃는 다루마', sad: '시무룩한 다루마' };
  const label = $derived(LABEL[mood] || '다루마');
  $effect(() => {
    const h = live(c, mood);
    ctl = h;
    return () => h.stop();
  });
  function end(e: AnimationEvent) {
    if (e.animationName !== 'm-pop') c.classList.remove('m-hop', 'm-wiggle', 'm-poke');
  }
</script>

<canvas
  bind:this={c}
  class="mascot m-{MOODS[mood] ? mood : 'normal'}"
  width="16"
  height="16"
  aria-label={label}
  style="width:{size}px;height:{size}px;--d:{delay}s"
  onclick={() => ctl?.poke()}
  onanimationend={end}
></canvas>
