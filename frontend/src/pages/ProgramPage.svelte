<script lang="ts">
  import { onMount } from "svelte";

  import Menu, { type MenuItem } from "../components/Menu.svelte";
  import ModuleNameDialog from "../components/ModuleNameDialog.svelte";
  import { fetchProgram, ProgramError, updateProgram } from "../lib/api";
  import { editor } from "../lib/programEditor.svelte";

  let { onDeployed }: { onDeployed: () => Promise<void> } = $props();

  let dialog = $state<{ kind: "add" } | { kind: "rename"; name: string }>();
  let menu = $state<{ name: string; x: number; y: number }>();
  let deploying = $state(false);
  let justDeployed = $state(false);
  const names = $derived(Object.keys(editor.modules ?? {}).sort());

  function fail(e: unknown) {
    window.alert(e instanceof Error ? e.message : String(e));
  }

  async function load() {
    try {
      const { modules } = await fetchProgram();
      editor.modules = modules;
      editor.deployed = { ...modules };
      editor.problems = [];
      justDeployed = false;
      if (editor.selected === undefined || !Object.hasOwn(modules, editor.selected)) {
        editor.selected = Object.keys(modules).sort()[0];
      }
    } catch (e) {
      fail(e);
    }
  }

  onMount(() => {
    if (!editor.dirty) {
      load();
    }
  });

  async function discard() {
    if (window.confirm("Discard all undeployed changes?")) {
      await load();
    }
  }

  function addModule(name: string) {
    if (!editor.modules) {
      return;
    }

    editor.modules[name] = "Components: []\n";
    editor.selected = name;
    justDeployed = false;
  }

  function renameModule(name: string, newName: string) {
    if (!editor.modules) {
      return;
    }

    editor.modules[newName] = editor.modules[name];
    if (editor.selected === name) {
      editor.selected = newName;
    }
    delete editor.modules[name];
    justDeployed = false;
  }

  function deleteModule(name: string) {
    if (!editor.modules || !window.confirm(`Delete module "${name}"?`)) {
      return;
    }

    const index = names.indexOf(name);
    delete editor.modules[name];
    if (editor.selected === name) {
      editor.selected = names[Math.min(index, names.length - 1)];
    }
    justDeployed = false;
  }

  function openModuleMenu(event: MouseEvent, name: string) {
    event.preventDefault();
    if (!deploying) {
      menu = { name, x: event.clientX, y: event.clientY };
    }
  }

  function moduleMenuItems(name: string): MenuItem[] {
    return [
      { label: "Rename", onSelect: () => (dialog = { kind: "rename", name }) },
      { label: "Delete", onSelect: () => deleteModule(name) },
    ];
  }

  function scrollTabs(event: WheelEvent & { currentTarget: HTMLElement }) {
    const tabs = event.currentTarget;
    if (Math.abs(event.deltaY) <= Math.abs(event.deltaX) || tabs.scrollWidth <= tabs.clientWidth) {
      return;
    }

    event.preventDefault();
    tabs.scrollLeft += event.deltaMode === WheelEvent.DOM_DELTA_LINE ? event.deltaY * 30 : event.deltaY;
  }

  async function deploy() {
    if (!editor.modules) {
      return;
    }

    deploying = true;
    justDeployed = false;
    try {
      const modules = { ...editor.modules };
      await updateProgram({ modules });
      editor.deployed = modules;
      editor.problems = [];
      justDeployed = true;
      await onDeployed();
    } catch (e) {
      if (e instanceof ProgramError) {
        editor.problems = [e.message];
      } else {
        fail(e);
      }
    } finally {
      deploying = false;
    }
  }
</script>

<section class="program">
  {#if editor.modules}
    <div class="bar">
      <nav aria-label="Modules" onwheel={scrollTabs}>
        {#each names as name (name)}
          <button
            class="tab"
            aria-current={editor.selected === name ? "true" : undefined}
            onclick={() => (editor.selected = name)}
            oncontextmenu={(event) => openModuleMenu(event, name)}
            {@attach (element) => {
              if (editor.selected === name) {
                element.scrollIntoView({ block: "nearest", inline: "nearest" });
              }
            }}
          >
            {name}
            {#if editor.changed.includes(name)}
              <span class="dot" role="img" aria-label="Undeployed changes" title="Undeployed changes"></span>
            {/if}
          </button>
        {/each}
      </nav>
      <button
        class="icon"
        title="Add module"
        aria-label="Add module"
        disabled={deploying}
        onclick={() => (dialog = { kind: "add" })}
      >
        <svg viewBox="0 0 12 12" width="12" height="12" aria-hidden="true">
          <path d="M6 1v10M1 6h10" stroke="currentColor" stroke-width="1.5" />
        </svg>
      </button>
      <div class="actions">
        {#if justDeployed}
          <p class="deployed" role="status">Program deployed.</p>
        {/if}
        <button onclick={discard} disabled={deploying || !editor.dirty}>Discard</button>
        <button class="primary" onclick={deploy} disabled={deploying || !editor.dirty}>{deploying ? "Deploying..." : "Deploy"}</button>
      </div>
    </div>
  {/if}

  {#if editor.modules && editor.selected !== undefined}
    <textarea
      aria-label={`Source of ${editor.selected}`}
      spellcheck="false"
      autocapitalize="off"
      wrap="off"
      readonly={deploying}
      bind:value={editor.modules[editor.selected]}
      oninput={() => (justDeployed = false)}
    ></textarea>
  {:else if editor.modules}
    <p class="empty">The program has no modules.</p>
  {/if}

  {#if editor.problems.length > 0}
    <section class="problems" role="alert" aria-labelledby="problems-title">
      <h2 id="problems-title">Problems</h2>
      <ul>
        {#each editor.problems as problem}
          <li><span class="error">Error</span> {problem}</li>
        {/each}
      </ul>
    </section>
  {/if}
</section>

{#if menu}
  <Menu
    label={`Module ${menu.name}`}
    x={menu.x}
    y={menu.y}
    items={moduleMenuItems(menu.name)}
    onClose={() => (menu = undefined)}
  />
{/if}

{#if dialog?.kind === "add"}
  <ModuleNameDialog
    title="Add module"
    action="Add"
    takenNames={names}
    onSubmit={addModule}
    onClose={() => (dialog = undefined)}
  />
{:else if dialog?.kind === "rename"}
  {const name = $derived(dialog.name)}
  <ModuleNameDialog
    title="Rename module"
    action="Rename"
    initialName={name}
    takenNames={names}
    onSubmit={(newName) => renameModule(name, newName)}
    onClose={() => (dialog = undefined)}
  />
{/if}

<style>
  .program {
    display: flex;
    flex: 1;
    flex-direction: column;
    margin: 0.75rem -1rem -1rem;
    min-height: 20rem;
  }

  .bar {
    display: flex;
    align-items: flex-end;
    gap: 0.25rem;
    padding: 0.5rem 1rem 0;
    border: solid #8884;
    border-width: 1px 0;
    background: light-dark(#f0f0f0, #262626);
  }

  nav {
    display: flex;
    gap: 2px;
    min-width: 0;
    overflow-x: auto;
    scrollbar-width: none;
  }

  button {
    padding: 0.25rem 0.75rem;
    font: inherit;
    border: 1px solid #888;
    border-radius: 0.25rem;
    background: transparent;
  }

  button:not(:disabled) {
    cursor: pointer;
  }

  .primary:not(:disabled) {
    font-weight: 600;
    color: Canvas;
    border-color: CanvasText;
    background: CanvasText;
  }

  .tab {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    gap: 0.5rem;
    padding: 0.5rem 0.75rem;
    white-space: nowrap;
    border: none;
    border-radius: 0.25rem 0.25rem 0 0;
  }

  .tab:hover,
  .icon:not(:disabled):hover {
    background: #8882;
  }

  .tab[aria-current="true"] {
    background: light-dark(#d8d8d8, #3d3d3d);
  }

  .tab:focus-visible {
    outline-offset: -2px;
  }

  .dot {
    width: 0.5rem;
    height: 0.5rem;
    border-radius: 50%;
    background: #d9a02b;
  }

  .icon {
    display: flex;
    flex-shrink: 0;
    padding: 0.65rem;
    border: none;
  }

  .actions {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    gap: 0.5rem;
    margin-left: auto;
    padding: 0 0 0.5rem 0.75rem;
  }

  .deployed {
    margin: 0;
    color: light-dark(#2a8a4a, #85d6a0);
  }

  .error {
    color: light-dark(#b03a3a, #ff9a90);
  }

  .empty {
    flex: 1;
    margin: 0;
    padding: 1rem;
  }

  .problems {
    flex-shrink: 0;
    box-sizing: border-box;
    height: 9rem;
    overflow-y: auto;
    padding: 0.5rem 1rem;
    border-top: 1px solid #8884;
    background: light-dark(#f0f0f0, #262626);
  }

  .problems h2 {
    margin: 0 0 0.5rem;
    font-size: 1rem;
  }

  .problems ul {
    list-style: none;
    margin: 0;
    padding: 0;
  }

  .problems li {
    padding: 0.15rem 0;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }

  textarea {
    flex: 1;
    box-sizing: border-box;
    padding: 0.75rem 1rem;
    resize: none;
    font-family: ui-monospace, monospace;
    font-size: 0.95rem;
    line-height: 1.5;
    border: none;
    outline: none;
    background: light-dark(#fff, #202020);
  }
</style>
