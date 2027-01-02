<script lang="ts">
  import { untrack } from "svelte";

  let {
    title,
    action,
    initialName = "",
    takenNames,
    onSubmit,
    onClose,
  }: {
    title: string;
    action: string;
    initialName?: string;
    takenNames: string[];
    onSubmit: (name: string) => void;
    onClose: () => void;
  } = $props();

  let dialog: HTMLDialogElement;
  let input: HTMLInputElement;
  let name = $state(untrack(() => initialName));
  const trimmedName = $derived(name.trim());
  const taken = $derived(trimmedName !== initialName && takenNames.includes(trimmedName));

  $effect(() => {
    dialog.showModal();
    input.select();
  });

  function close() {
    dialog.close();
    onClose();
  }

  function submit(event: SubmitEvent) {
    event.preventDefault();
    if (!trimmedName || taken) {
      return;
    }

    if (trimmedName !== initialName) {
      onSubmit(trimmedName);
    }
    close();
  }
</script>

<dialog
  bind:this={dialog}
  aria-labelledby="module-name-title"
  onclose={(event) => {
    if (event.currentTarget.isConnected) {
      onClose();
    }
  }}
>
  <form onsubmit={submit}>
    <h2 id="module-name-title">{title}</h2>
    <label>
      Name
      <input bind:this={input} bind:value={name} autocomplete="off" spellcheck="false" />
    </label>
    {#if taken}
      <p class="error" role="alert">A module with this name already exists.</p>
    {/if}
    <div class="actions">
      <button type="button" onclick={close}>Cancel</button>
      <button disabled={!trimmedName || taken}>{action}</button>
    </div>
  </form>
</dialog>

<style>
  dialog {
    width: 20rem;
    max-width: calc(100vw - 4rem);
    padding: 1rem;
    border: 1px solid #8888;
    border-radius: 0.25rem;
  }

  dialog::backdrop {
    background: #0008;
  }

  form {
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
  }

  h2 {
    margin: 0;
    font-size: 1rem;
  }

  label {
    display: flex;
    flex-direction: column;
    gap: 0.25rem;
  }

  button,
  input {
    padding: 0.25rem 0.75rem;
    font: inherit;
    border: 1px solid #888;
    border-radius: 0.25rem;
    background: transparent;
  }

  button:not(:disabled) {
    cursor: pointer;
  }

  .error {
    margin: 0;
    color: #b03a3a;
  }

  .actions {
    display: flex;
    justify-content: flex-end;
    gap: 0.5rem;
  }
</style>
