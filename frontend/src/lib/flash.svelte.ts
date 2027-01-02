import { untrack } from "svelte";
import type { Attachment } from "svelte/attachments";

export function flash(change: () => number | undefined): Attachment {
  return (element) => {
    let previous = untrack(change);

    $effect(() => {
      const current = change();
      if (current !== previous) {
        previous = current;
        element.animate([{ backgroundColor: "#4f9dffaa" }, { backgroundColor: "transparent" }], {
          duration: 500,
          easing: "ease-out",
        });
      }
    });
  };
}
