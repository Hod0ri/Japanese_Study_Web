<script lang="ts">
  import Mascot from '../components/Mascot.svelte';
  let { msg }: { msg: string } = $props();
</script>

<div class="col" style="align-items:center;gap:14px;padding:40px 0">
  <Mascot mood="normal" size={64} />
  <p style="margin:0">{msg}</p>
  <a class="btn" href="#/">홈으로</a>
</div>
