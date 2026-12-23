<script lang="ts">
  import { resolve } from "$app/paths";
  import ArrowRight from "@lucide/svelte/icons/arrow-right";
  import ArrowUpRight from "@lucide/svelte/icons/arrow-up-right";
  import SlidersHorizontal from "@lucide/svelte/icons/sliders-horizontal";
  import Board from "$lib/components/hardware/Board.svelte";
  import { classes } from "$lib/hardware";
</script>

<svelte:head><title>EdgeAtlas | Edge AI hardware</title></svelte:head>
<section class="hero">
  <div>
    <p class="eyebrow">Edge AI hardware guide</p>
    <h1>Find the right<br />edge AI board.</h1>
    <p class="intro">
      Explore hardware classes and check which boards fit your project, from
      prototype to deployment.
    </p>
    <div class="actions">
      <a class="button primary" href={resolve("/explore")}>
        Explore boards <ArrowRight size={18} />
      </a><a class="button" href={resolve("/find")}>
        <SlidersHorizontal size={17} />Find a board
      </a>
    </div>
    <a class="inline-flex underline" href={resolve("/explore?directory=1")}>
      Manufacturers
    </a>
    ·
    <a class="inline-flex underline" href={resolve("/samples")}>
      Explore samples
    </a>
  </div>
  <Board />
</section>
<section class="taxonomy">
  <div class="row">
    <h2>Hardware classes</h2>
    <a href={resolve("/explore")}>View all <ArrowRight size={16} /></a>
  </div>
  <div class="classes">
    {#each classes as item (item.id)}
      <a href={resolve(`/explore?class=${item.slug}`)}>
        <item.icon size={32} strokeWidth={1.5} /><ArrowUpRight
          size={18}
        /><span>{item.name}</span>
      </a>
    {/each}
  </div>
</section>
