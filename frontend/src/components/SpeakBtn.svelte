<script lang="ts">
  import Icon from './Icon.svelte';
  import { speak } from '../lib/util';
  let { text, label = '발음 듣기' }: { text: string; label?: string } = $props();
</script>

<button class="btn ghost small" type="button" onclick={() => speak(text)} aria-label={label}><Icon name="speaker" size={18} />{label}</button>
