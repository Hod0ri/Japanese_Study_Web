<script lang="ts">
  import type { Snippet } from 'svelte';
  import type { Mood } from '../lib/mascot';
  import Mascot from './Mascot.svelte';
  let { mood = 'normal', text = '', size = 56, children }: { mood?: Mood; text?: string; size?: number; children?: Snippet } = $props();
</script>

<div class="row">
  <Mascot {mood} {size} />
  <div class="bubble">
    {#if children}{@render children()}{:else}{text}{/if}
  </div>
</div>
