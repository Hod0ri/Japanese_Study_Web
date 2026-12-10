<script lang="ts">
  // 쓰기 패드: 한 글자 또는 단어(여러 글자)를 한 칸씩 나란히 놓고 이어서 쓴다
  // mode: 'trace' 따라 쓰기(흐린 본보기) | 'write' 보고 쓰기(본보기 없음)
  import { Pad, layout, type PadResult } from '../lib/pad';
  let {
    chars,
    mode = 'trace',
    size = 280,
    compact = false,
    onDone,
  }: { chars: string[]; mode?: 'trace' | 'write'; size?: number; compact?: boolean; onDone?: (r: PadResult) => void } = $props();
  const list = $derived(chars.filter((ch) => ch !== '～' && ch !== '〜'));
  const L = $derived(layout(list.length, size));
  const dpr = Math.min(window.devicePixelRatio || 1, 2);
  let canvas: HTMLCanvasElement;
  let pad: Pad | null = null;
  let msg = $state('불러오는 중…');
  let msgCls = $state('');
  let count = $state('');
  $effect(() => {
    const p = new Pad(canvas, {
      chars: list,
      mode,
      cols: L.cols,
      rows: L.rows,
      cell: L.cell,
      dpr,
      say: (t, c) => {
        msg = t;
        msgCls = c;
      },
      count: (t) => (count = t),
      done: (r) => onDone?.(r),
    });
    pad = p;
    p.load();
    return () => p.destroy();
  });
</script>

<div class="wbox" class:compact>
  <div class="wframe">
    <canvas
      class="wpad"
      bind:this={canvas}
      width={L.W * dpr}
      height={L.H * dpr}
      style="width:{L.W}px;height:{L.H}px"
      aria-label="{list.join('')} 쓰기 칸"
      data-cols={L.cols}
    ></canvas>
  </div>
  <div class="between" style="width:{L.W}px;max-width:100%">
    <span class="small muted">{count}</span>
    <div class="row" style="gap:6px">
      {#if mode !== 'trace'}<button class="btn ghost small" type="button" onclick={() => pad?.hint()}>힌트</button>{/if}
      <button class="btn ghost small" type="button" onclick={() => pad?.reset()}>다시 쓰기</button>
    </div>
  </div>
  <div class="wmsg {msgCls}" role="status" aria-live="polite">{msg}</div>
</div>
