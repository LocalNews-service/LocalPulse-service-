import type { RouteLocationNormalized } from "vue-router";

const KEY_PREFIX = "pk-list-state:";
const MAX_AGE_MS = 1000 * 60 * 60 * 6;

export interface ListState {
  path: string;
  scrollY: number;
  savedAt: number;
}

function key(path: string): string {
  return `${KEY_PREFIX}${path}`;
}

export function saveListState(path: string, scrollY: number): void {
  if (typeof sessionStorage === "undefined") return;
  const state: ListState = { path, scrollY, savedAt: Date.now() };
  sessionStorage.setItem(key(path), JSON.stringify(state));
}

export function readListState(path: string): ListState | null {
  if (typeof sessionStorage === "undefined") return null;
  const raw = sessionStorage.getItem(key(path));
  if (!raw) return null;

  try {
    const state = JSON.parse(raw) as ListState;
    if (!state.savedAt || Date.now() - state.savedAt > MAX_AGE_MS) {
      sessionStorage.removeItem(key(path));
      return null;
    }
    return state;
  } catch {
    sessionStorage.removeItem(key(path));
    return null;
  }
}

export function clearListState(path: string): void {
  if (typeof sessionStorage === "undefined") return;
  sessionStorage.removeItem(key(path));
}

// The address of the list a reader came from, filters and page included, so the
// "wróć" link on an article leads back to exactly that view.
export function listOrigin(from: RouteLocationNormalized | undefined): string | null {
  if (!from || !from.fullPath) return null;
  if (!["home", "category", "tag", "ads", "search", "city-landing"].includes(String(from.name))) return null;
  return from.fullPath;
}
