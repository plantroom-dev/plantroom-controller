<script lang="ts">
  import { onMount } from "svelte";

  import { fetchDashboard, fetchState, pressButton, updateToggle, type Dashboard, type State } from "./api";
  import ComponentCard from "./ComponentCard.svelte";
  import { useLiveValues } from "./liveValues.svelte";

  let programState = $state<State>();
  let dashboard = $state<Dashboard>();
  let error = $state<string>();
  const live = useLiveValues();

  async function run(action: () => Promise<void>) {
    error = undefined;
    try {
      await action();
    } catch (e) {
      error = String(e);
    }
  }

  onMount(() => {
    run(async () => {
      [programState, dashboard] = await Promise.all([fetchState(), fetchDashboard()]);
    });
  });
</script>

<div class="app">
  <header class="topbar">
    <h1>Plantroom</h1>
    <span class="status status-{live.status}">{live.status}</span>
  </header>

  {#if error}
    <p class="error">{error}</p>
  {/if}

  {#if dashboard}
    <section class="dashboard">
      {#each dashboard.buttons as { id, label } (id)}
        {const path = $derived(`${id}.Pressed`)}
        {#key live.flashes[path]}
          <button class={{ flash: path in live.flashes }} onclick={() => run(() => pressButton(id))}>
            {label}
          </button>
        {/key}
      {/each}
      {#each dashboard.toggles as { id, label, state } (id)}
        {const path = $derived(`${id}.Output`)}
        {const checked = $derived(Boolean(live.values[path] ?? state))}
        {#key live.flashes[path]}
          <label class={{ flash: path in live.flashes }}>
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
        {/key}
      {/each}
    </section>
  {/if}

  {#if programState}
    <section class="components">
      {#each programState.components as component (component.name)}
        <ComponentCard {component} {live} />
      {/each}
    </section>
  {/if}
</div>

<style>
  .app {
    padding: 1rem;
  }

  .topbar {
    display: flex;
    align-items: center;
    gap: 1rem;
  }

  .topbar h1 {
    font-size: 1.25rem;
    margin: 0;
  }

  .status {
    padding: 0.1rem 0.4rem;
    border-radius: 0.2rem;
    font-size: 0.75rem;
    text-transform: uppercase;
    border: 1px solid currentColor;
  }

  .status-open {
    color: #2a8a4a;
  }

  .status-connecting {
    color: #b08a1e;
  }

  .status-closed {
    color: #b03a3a;
  }

  .error {
    color: #b03a3a;
  }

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

  .components {
    display: flex;
    flex-wrap: wrap;
    gap: 0.75rem;
  }
</style>
