<script lang="ts">
  let { message, retry }: { message: string; retry?: () => void } = $props();
</script>

<div role="alert" class="notice">
  {message}{#if retry}<button onclick={retry}>Retry</button>{/if}
</div>
