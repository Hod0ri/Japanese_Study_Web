<script lang="ts">
  // 단어 상세
  import { data } from '../lib/state.svelte';
  import Icon from '../components/Icon.svelte';
  import WordCard from '../components/WordCard.svelte';
  let { id }: { id: string } = $props();
  const w = $derived(data.W.get(Number(id)));
</script>

{#if !w}
  <div class="center-msg">단어를 찾을 수 없어요.<br /><a href="#/words">단어 목록</a></div>
{:else}
  <div class="page col" style="gap:12px">
    <div class="row" style="gap:6px">
      <a class="iconbtn" href="#/words/{w.lv}" aria-label="단어 목록"><Icon name="back" /></a>
      <h1 lang="ja" style="margin:0;font-size:20px">{w.t}</h1>
    </div>
    <WordCard {w} />
  </div>
{/if}
