<script module lang="ts">
  export interface MenuItem {
    label: string;
    onSelect: () => void;
  }
</script>

<script lang="ts">
  import { onMount } from "svelte";

  let {
    label,
    x,
    y,
    items,
    onClose,
  }: {
    label: string;
    x: number;
    y: number;
    items: MenuItem[];
    onClose: () => void;
  } = $props();

  let menu: HTMLElement;
  let previous: Element | null;
  let width = $state(0);
  let height = $state(0);
  let innerWidth = $state(0);
  let innerHeight = $state(0);

  onMount(() => {
    previous = document.activeElement;
    menu.querySelector("button")?.focus();
  });

  function closeOutside(event: Event) {
    if (!menu.contains(event.target as Node)) {
      onClose();
    }
  }

  function handleKey(event: KeyboardEvent) {
    if (event.key === "Escape" || event.key === "Tab") {
      event.preventDefault();
      onClose();
      if (previous instanceof HTMLElement) {
        previous.focus();
      }
    } else if (event.key === "ArrowDown" || event.key === "ArrowUp") {
      event.preventDefault();
      const buttons = [...menu.querySelectorAll("button")];
      const index = buttons.indexOf(document.activeElement as HTMLButtonElement);
      const step = event.key === "ArrowDown" ? 1 : -1;
      buttons[(index + step + buttons.length) % buttons.length]?.focus();
    }
  }
</script>

<svelte:window bind:innerWidth bind:innerHeight onpointerdown={closeOutside} onblur={onClose} onresize={onClose} />

<div
  bind:this={menu}
  bind:offsetWidth={width}
  bind:offsetHeight={height}
  class="menu"
  role="menu"
  tabindex="-1"
  aria-label={label}
  style:left={`${Math.max(0, Math.min(x, innerWidth - width - 4))}px`}
  style:top={`${Math.max(0, Math.min(y, innerHeight - height - 4))}px`}
  onkeydown={handleKey}
  oncontextmenu={(event) => event.preventDefault()}
>
  {#each items as { label, onSelect } (label)}
    <button
      role="menuitem"
      onclick={() => {
        const select = onSelect;
        onClose();
        select();
      }}
    >
      {label}
    </button>
  {/each}
</div>

<style>
  .menu {
    position: fixed;
    z-index: 1;
    box-sizing: border-box;
    min-width: 10rem;
    max-width: 20rem;
    padding: 0.25rem;
    border: 1px solid #8888;
    border-radius: 0.25rem;
    background: Canvas;
    box-shadow: 0 0.25rem 1rem #0006;
  }

  button {
    display: block;
    width: 100%;
    padding: 0.3rem 0.75rem;
    font: inherit;
    text-align: left;
    overflow-wrap: anywhere;
    border: none;
    border-radius: 0.25rem;
    background: transparent;
    cursor: pointer;
  }

  button:hover,
  button:focus-visible {
    background: #8883;
  }
</style>
