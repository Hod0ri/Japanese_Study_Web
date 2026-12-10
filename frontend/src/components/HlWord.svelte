<script lang="ts">
  // 단어 표시: 대상 한자 강조
  let { word, hl = -1 }: { word: string; hl?: number } = $props();
</script>

{#if hl == null || hl < 0}{word}{:else}<span>{word.slice(0, hl)}<b class="hl">{word[hl]}</b>{word.slice(hl + 1)}</span>{/if}
