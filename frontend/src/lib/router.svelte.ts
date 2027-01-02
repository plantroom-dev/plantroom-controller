export const router = $state({ path: window.location.pathname });

window.addEventListener("popstate", () => (router.path = window.location.pathname));

export function navigate(path: string) {
  if (path !== router.path) {
    window.history.pushState(null, "", path);
    router.path = path;
  }
}

export function followLink(event: MouseEvent & { currentTarget: HTMLAnchorElement }) {
  if (event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) {
    return;
  }

  event.preventDefault();
  navigate(event.currentTarget.pathname);
}
