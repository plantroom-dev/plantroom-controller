<script lang="ts">
  import type { State } from "../lib/api";
  import ComponentCard from "../components/ComponentCard.svelte";
  import type { LiveValues } from "../lib/liveValues.svelte";

  let { programState, live }: { programState: State; live: LiveValues } = $props();
</script>

<section class="components">
  {#each programState.components as component (component.name)}
    <ComponentCard {component} {live} />
  {/each}
</section>

<style>
  .components {
    display: flex;
    flex-wrap: wrap;
    gap: 0.75rem;
    margin: 1rem 0;
  }
</style>
