<script lang="ts">
  import { pressButton, updateToggle, type Dashboard } from "../lib/api";
  import { flash } from "../lib/flash.svelte";
  import type { LiveValues } from "../lib/liveValues.svelte";

  let {
    dashboard,
    live,
    run,
  }: { dashboard: Dashboard; live: LiveValues; run: (action: () => Promise<void>) => Promise<void> } = $props();
</script>

<section class="dashboard">
  {#each dashboard.buttons as { id, label } (id)}
    {const path = $derived(`${id}.Pressed`)}
    <button {@attach flash(() => live.flashes[path])} onclick={() => run(() => pressButton(id))}>
      {label}
    </button>
  {/each}
  {#each dashboard.toggles as { id, label, state } (id)}
    {const path = $derived(`${id}.Output`)}
    {const checked = $derived(Boolean(live.values[path] ?? state))}
    <label {@attach flash(() => live.flashes[path])}>
      <input
        type="checkbox"
        {checked}
        onclick={(event) => {
          event.preventDefault();
          run(() => updateToggle(id, !checked));
        }}
      />
      {label}
    </label>
  {/each}
</section>

<style>
  .dashboard {
    display: flex;
    flex-wrap: wrap;
    gap: 0.5rem;
    margin: 1rem 0;
  }

  .dashboard button {
    padding: 0.5rem 1rem;
    font: inherit;
    cursor: pointer;
    border: 1px solid #888;
    border-radius: 0.25rem;
    background: transparent;
  }
</style>
