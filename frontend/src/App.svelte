<script lang="ts">
  import { onMount } from "svelte";

  import { fetchDashboard, fetchState, type Dashboard, type State } from "./lib/api";
  import { useLiveValues } from "./lib/liveValues.svelte";
  import { editor } from "./lib/programEditor.svelte";
  import DashboardPage from "./pages/DashboardPage.svelte";
  import NotFoundPage from "./pages/NotFoundPage.svelte";
  import ProgramPage from "./pages/ProgramPage.svelte";
  import StatePage from "./pages/StatePage.svelte";
  import { followLink, router } from "./lib/router.svelte";

  const pages = [
    { path: "/", name: "Dashboard" },
    { path: "/state", name: "State" },
    { path: "/program", name: "Program" },
  ];
  const pageName = $derived(pages.find(({ path }) => path === router.path)?.name ?? "Page not found");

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

  function refresh() {
    return run(async () => {
      [programState, dashboard] = await Promise.all([fetchState(), fetchDashboard()]);
    });
  }

  onMount(() => {
    refresh();
  });
</script>

<svelte:window
  onbeforeunload={(event) => {
    if (editor.dirty) {
      event.preventDefault();
    }
  }}
/>

<svelte:head>
  <title>{pageName} - Plantroom Controller</title>
</svelte:head>

<div class="app">
  <header class="topbar">
    <h1>Plantroom</h1>
    <nav>
      {#each pages as { path, name } (path)}
        <a href={path} aria-current={router.path === path ? "page" : undefined} onclick={followLink}>
          {name}
          {#if path === "/program" && editor.dirty}
            <span class="dot" role="img" aria-label="Undeployed changes" title="Undeployed changes"></span>
          {/if}
        </a>
      {/each}
    </nav>
    <span class="status status-{live.status}">{live.status}</span>
  </header>

  {#if error}
    <p class="error">{error}</p>
  {/if}

  {#if router.path === "/"}
    {#if dashboard}
      <DashboardPage {dashboard} {live} {run} />
    {/if}
  {:else if router.path === "/state"}
    {#if programState}
      <StatePage {programState} {live} />
    {/if}
  {:else if router.path === "/program"}
    <ProgramPage onDeployed={refresh} />
  {:else}
    <NotFoundPage />
  {/if}
</div>

<style>
  .app {
    display: flex;
    flex-direction: column;
    box-sizing: border-box;
    min-height: 100vh;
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

  nav {
    display: flex;
    gap: 0.25rem;
  }

  nav a {
    padding: 0.25rem 0.75rem;
    color: inherit;
    text-decoration: none;
    border-bottom: 2px solid transparent;
  }

  nav a[aria-current="page"] {
    border-bottom-color: currentColor;
  }

  .dot {
    display: inline-block;
    width: 0.5rem;
    height: 0.5rem;
    margin-left: 0.25rem;
    border-radius: 50%;
    background: #d9a02b;
  }

  .status {
    margin-left: auto;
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
</style>
