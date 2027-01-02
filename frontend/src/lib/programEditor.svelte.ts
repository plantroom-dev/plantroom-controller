class ProgramEditor {
  modules = $state<Record<string, string>>();
  deployed = $state.raw<Record<string, string>>({});
  selected = $state<string>();
  problems = $state<string[]>([]);

  changed = $derived.by(() => {
    const modules = this.modules ?? {};
    const names = new Set([...Object.keys(modules), ...Object.keys(this.deployed)]);
    return [...names].filter((name) => modules[name] !== this.deployed[name]);
  });

  dirty = $derived(this.modules !== undefined && this.changed.length > 0);
}

export const editor = new ProgramEditor();
