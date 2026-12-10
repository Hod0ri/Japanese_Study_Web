<script lang="ts">
  let { bg, label, bd = '' }: { bg: string; label: string; bd?: string } = $props();
</script>

<span style="display:flex;align-items:center;gap:5px">
  <span style="width:12px;height:12px;border-radius:3px;background:{bg};border:1px solid {bd || bg}"></span>{label}
</span>
