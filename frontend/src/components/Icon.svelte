<script lang="ts">
  // 선 아이콘
  type Name = 'close' | 'back' | 'next' | 'gear' | 'clock' | 'search' | 'brush' | 'check' | 'speaker';
  let { name, size = 22 }: { name: Name; size?: number } = $props();
</script>

<span>
  <svg
    width={size}
    height={size}
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    stroke-width={name === 'speaker' ? 1.8 : 2}
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"
  >
    {#if name === 'close'}<path d="M6 6l12 12M18 6L6 18" />
    {:else if name === 'back'}<path d="M15 6l-6 6 6 6" />
    {:else if name === 'next'}<path d="M9 6l6 6-6 6" />
    {:else if name === 'gear'}<path d="M4 7h9M17 7h3M4 17h3M11 17h9" /><circle cx="15" cy="7" r="2" /><circle cx="9" cy="17" r="2" />
    {:else if name === 'clock'}<circle cx="12" cy="13" r="8" /><path d="M12 9v4l2.5 2M9 2h6" />
    {:else if name === 'search'}<circle cx="11" cy="11" r="7" /><path d="M20 20l-4-4" />
    {:else if name === 'brush'}<path d="M4 20l4-1 11-11-3-3L5 16z" />
    {:else if name === 'check'}<path d="M5 12l4 4 10-10" />
    {:else}<path d="M4 9v6h4l5 4V5L8 9z" /><path d="M16 9a4 4 0 0 1 0 6M18.5 6.5a7.5 7.5 0 0 1 0 11" />
    {/if}
  </svg>
</span>
