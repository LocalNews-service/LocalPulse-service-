import { computed, reactive, watch } from "vue";

const STORAGE_KEY = "pk-ad-draft";
const DRAFT_VERSION = 1;
const MAX_AGE_MS = 1000 * 60 * 60 * 24 * 14;
const AUTOSAVE_DELAY_MS = 600;

export interface AdDraft {
  version: number;
  savedAt: number;
  step: number;
  categoryId: string;
  title: string;
  description: string;
  price: string;
  city: string;
  location: string;
  contactName: string;
  contactPhone: string;
  images: string[];
}

export function emptyDraft(): AdDraft {
  return {
    version: DRAFT_VERSION,
    savedAt: 0,
    step: 0,
    categoryId: "",
    title: "",
    description: "",
    price: "",
    city: "",
    location: "",
    contactName: "",
    contactPhone: "",
    images: [],
  };
}

export function draftCompleteness(draft: AdDraft): number {
  const fields: (keyof AdDraft)[] = ["categoryId", "title", "description", "city", "location", "contactPhone"];
  const filled = fields.filter((field) => String(draft[field] ?? "").trim().length > 0).length;
  return Math.round((filled / fields.length) * 100);
}

export function readDraft(): AdDraft | null {
  if (typeof localStorage === "undefined") return null;
  const raw = localStorage.getItem(STORAGE_KEY);
  if (!raw) return null;

  try {
    const parsed = JSON.parse(raw) as Partial<AdDraft>;
    if (parsed.version !== DRAFT_VERSION || !parsed.savedAt) return null;
    if (Date.now() - parsed.savedAt > MAX_AGE_MS) {
      localStorage.removeItem(STORAGE_KEY);
      return null;
    }
    return { ...emptyDraft(), ...parsed } as AdDraft;
  } catch {
    localStorage.removeItem(STORAGE_KEY);
    return null;
  }
}

export function clearDraft(): void {
  if (typeof localStorage === "undefined") return;
  localStorage.removeItem(STORAGE_KEY);
}

export function useAdDraft() {
  const draft = reactive<AdDraft>(readDraft() ?? emptyDraft());
  const restored = computed(() => draft.savedAt > 0);
  const completeness = computed(() => draftCompleteness(draft));

  let timer: ReturnType<typeof setTimeout> | undefined;

  function save(): void {
    draft.savedAt = Date.now();
    localStorage.setItem(STORAGE_KEY, JSON.stringify(draft));
  }

  watch(
    draft,
    () => {
      clearTimeout(timer);
      timer = setTimeout(save, AUTOSAVE_DELAY_MS);
    },
    { deep: true },
  );

  function reset(): void {
    Object.assign(draft, emptyDraft());
    clearDraft();
  }

  return { draft, restored, completeness, save, reset };
}
