<script lang="ts">
  import type { ComponentInfo } from "./api";
  import type { LiveValues } from "./liveValues.svelte";

  let { component, live }: { component: ComponentInfo; live: LiveValues } = $props();
</script>

<section>
  <header>
    <h2>{component.name}</h2>
    <span class="type">{component.type}</span>
  </header>
  <table>
    <tbody>
      {#each component.properties as { path, name, kind, type, value } (path)}
        <tr>
          <td class="name">{name}</td>
          <td class="kind">{kind}</td>
          <td class="type">{type}</td>
          <td class="value-cell">
            {#key live.flashes[path]}
              <span class={{ flash: path in live.flashes }}>
                {String(path in live.values ? live.values[path] : value)}
              </span>
            {/key}
          </td>
        </tr>
      {/each}
    </tbody>
  </table>
</section>

<style>
  section {
    border: 1px solid #8884;
    border-radius: 0.25rem;
    padding: 0.5rem 0.75rem;
    min-width: 16rem;
  }

  header {
    display: flex;
    align-items: baseline;
    gap: 0.5rem;
  }

  h2 {
    font-size: 0.95rem;
    margin: 0;
  }

  table {
    border-collapse: separate;
    border-spacing: 8px 0px;
    margin: 0px -8px;
    width: calc(100% + 16px);
  }

  td {
    white-space: nowrap;
  }

  td.kind,
  td.type {
    opacity: 0.6;
    font-size: 0.8rem;
  }

  td.value-cell {
    text-align: right;
  }
</style>
