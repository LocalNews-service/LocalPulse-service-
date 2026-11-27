import { ref } from "vue";

const dirty = ref(false);
let confirmLeave: (() => boolean) | null = null;

// useUnsavedChanges marks a form as holding unsaved work, so the router asks
// before the reader loses it.
export function useUnsavedChanges() {
  function markDirty(value = true): void {
    dirty.value = value;
  }

  function setConfirm(fn: (() => boolean) | null): void {
    confirmLeave = fn;
  }

  return { dirty, markDirty, setConfirm };
}

export function isDirty(): boolean {
  return dirty.value;
}

export function confirmNavigation(): boolean {
  if (!dirty.value) return true;
  if (confirmLeave) return confirmLeave();
  return window.confirm("Masz niezapisane zmiany. Wyjście z tej strony je usunie.");
}

export function markDirty(value = true): void {
  dirty.value = value;
}

export function setConfirm(fn: (() => boolean) | null): void {
  confirmLeave = fn;
}

export function clearDirty(): void {
  dirty.value = false;
  confirmLeave = null;
}
