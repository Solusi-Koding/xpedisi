function normalizePath(p: string): string {
  if (!p) return '/';
  const cleaned = p.replace(/\/+$/, '');
  return cleaned === '' ? '/' : cleaned;
}

export const router = $state({
  path: normalizePath(window.location.pathname),
  search: window.location.search,
});

window.addEventListener('popstate', () => {
  router.path = normalizePath(window.location.pathname);
  router.search = window.location.search;
});

export function navigate(to: string, replace = false) {
  const url = new URL(to, window.location.origin);
  const nextPath = normalizePath(url.pathname);
  if (replace) {
    window.history.replaceState({}, '', url.pathname + url.search);
  } else {
    window.history.pushState({}, '', url.pathname + url.search);
  }
  router.path = nextPath;
  router.search = url.search;
  window.scrollTo({ top: 0, behavior: 'instant' });
}

export function link(e: MouseEvent, to: string) {
  if (e.metaKey || e.ctrlKey || e.shiftKey || e.altKey || e.button !== 0) return;
  e.preventDefault();
  navigate(to);
}
