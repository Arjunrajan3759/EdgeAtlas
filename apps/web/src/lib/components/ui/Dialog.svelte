<script lang="ts">
  import X from "@lucide/svelte/icons/x";
  import type { Snippet } from "svelte";
  let {
    title,
    drawer = false,
    children,
  }: { title: string; drawer?: boolean; children: Snippet } = $props();
  let element: HTMLDialogElement;
  let previous: HTMLElement;
  export function open() {
    previous = document.activeElement as HTMLElement;
    element.showModal();
  }
  export function close() {
    element.close();
  }
</script>

<dialog
  bind:this={element}
  class={{ drawer }}
  aria-label={title}
  onclose={() => previous?.focus()}
>
  <div class="row">
    <h2>{title}</h2>
    <button class="icon" aria-label="Close" onclick={close}><X /></button>
  </div>
  {@render children()}
</dialog>
