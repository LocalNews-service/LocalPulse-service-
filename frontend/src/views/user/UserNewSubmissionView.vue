<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { Camera, CheckCircle, FileText, Info, Loader2, MapPin, Plus, Send, User } from "lucide-vue-next";
import AppButton from "@/components/ui/AppButton.vue";
import LocationPickerMap from "@/components/cms/LocationPickerMap.vue";
import { createSubmission } from "@/api/submissions.api";
import { submissionSchema } from "@/lib/validation";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";
import { cn } from "@/lib/utils";
import pl from "@/i18n/pl";

interface UploadedImage {
  file: File;
  preview: string;
}

const auth = useAuthStore();
const toast = useToastStore();

const form = ref({
  name: "",
  email: "",
  phone: "",
  locationName: "",
  description: "",
  date: new Date().toISOString().split("T")[0],
  time: "",
  lat: null as number | null,
  lng: null as number | null,
});

const errors = ref<Record<string, string>>({});
const images = ref<UploadedImage[]>([]);
const isSubmitting = ref(false);
const isSuccess = ref(false);
const fileInput = ref<HTMLInputElement | null>(null);

const pin = computed(() =>
  form.value.lat !== null && form.value.lng !== null ? { lat: form.value.lat, lng: form.value.lng } : null,
);

const requiredProgress = computed(() => Math.min((images.value.length / 2) * 100, 100));

watch(
  () => auth.user,
  (user) => {
    if (!user) return;
    form.value.name = user.name?.trim() || form.value.name;
    form.value.email = user.email || form.value.email;
  },
  { immediate: true },
);

function addImages(event: Event): void {
  const input = event.target as HTMLInputElement;
  const files = Array.from(input.files ?? []);
  if (!files.length) return;

  const slots = 5 - images.value.length;
  files.slice(0, slots).forEach((file) => {
    images.value.push({ file, preview: URL.createObjectURL(file) });
  });
  input.value = "";
}

function removeImage(index: number): void {
  const image = images.value[index];
  if (image) URL.revokeObjectURL(image.preview);
  images.value = images.value.filter((_, position) => position !== index);
}

function handleLocation(coords: { lat: number; lng: number } | null): void {
  form.value.lat = coords?.lat ?? null;
  form.value.lng = coords?.lng ?? null;
}

function handleAddress(label: string): void {
  if (!form.value.locationName) form.value.locationName = label;
}

function fileToDataUrl(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => resolve(String(reader.result));
    reader.onerror = reject;
    reader.readAsDataURL(file);
  });
}

function validate(): boolean {
  const result = submissionSchema.safeParse(form.value);
  if (result.success) {
    errors.value = {};
    return true;
  }

  const next: Record<string, string> = {};
  for (const issue of result.error.issues) {
    const key = String(issue.path[0] ?? "form");
    if (!next[key]) next[key] = issue.message;
  }
  errors.value = next;
  return false;
}

async function handleSubmit(): Promise<void> {
  if (images.value.length < 2) {
    toast.push({
      title: "Brak zdjęć",
      description: "Potrzebujemy przynajmniej 2 zdjęć, aby zweryfikować newsa.",
      variant: "destructive",
    });
    return;
  }

  if (!validate()) return;

  try {
    isSubmitting.value = true;
    const imageUrls = await Promise.all(images.value.map((image) => fileToDataUrl(image.file)));
    await createSubmission(auth.token as string, {
      name: form.value.name,
      email: form.value.email,
      phone: form.value.phone,
      locationName: form.value.locationName,
      lat: form.value.lat as number,
      lng: form.value.lng as number,
      description: form.value.description,
      date: form.value.date,
      time: form.value.time,
      images: imageUrls,
    });
    isSuccess.value = true;
  } catch {
    toast.push({
      title: "Błąd",
      description: "Nie udało się wysłać zgłoszenia.",
      variant: "destructive",
    });
  } finally {
    isSubmitting.value = false;
  }
}
</script>

<template>
  <div class="mx-auto max-w-5xl space-y-8">
    <div class="mb-8 text-center md:text-left">
      <h1 class="mb-2 text-4xl font-black">{{ pl.cms.reportNewEvent }}</h1>
      <p class="text-lg text-muted-foreground">{{ pl.cms.reportNewEventLead }}</p>
    </div>

    <div v-if="isSuccess" class="mx-auto max-w-2xl rounded-[3rem] bg-card p-8 text-center shadow-sm md:p-16">
      <div class="mb-8 flex justify-center">
        <div class="rounded-[2rem] bg-success/15 p-6 text-emerald-500">
          <CheckCircle class="h-16 w-16" />
        </div>
      </div>
      <h2 class="mb-4 text-3xl font-black md:text-5xl">Wielka robota!</h2>
      <p class="mb-10 text-lg font-medium leading-relaxed text-muted-foreground md:text-xl">
        Twoje zgłoszenie jest już w drodze do naszych redaktorów.
        <br class="hidden md:block" />
        Damy Ci znać, gdy tylko zostanie opublikowane.
      </p>
      <AppButton to="/user" size="lg" class="h-16 rounded-2xl px-10 text-lg font-bold shadow-xl shadow-primary/20">
        Wróć do kokpitu
      </AppButton>
    </div>

    <div v-else class="mx-auto max-w-4xl overflow-hidden rounded-[2.5rem] bg-card shadow-sm">
      <div class="border-b border-border bg-muted/50 p-6 md:p-12">
        <div class="flex flex-col justify-between gap-6 md:flex-row md:items-center">
          <div class="space-y-2">
            <h2 class="text-3xl font-black leading-tight text-foreground md:text-4xl">
              Powiedz nam, <br />
              co się dzieje.
            </h2>
            <p class="text-base font-medium text-muted-foreground md:text-lg">
              Twój raport może zmienić bieg dnia innych mieszkańców.
            </p>
          </div>
          <div class="hidden items-center gap-3 rounded-3xl border border-border bg-card p-4 md:flex">
            <div class="flex h-10 w-10 items-center justify-center rounded-2xl bg-primary/10 text-primary">
              <Info class="h-5 w-5" />
            </div>
            <p class="max-w-[120px] text-xs font-bold text-muted-foreground">Weryfikacja trwa zazwyczaj 15 minut.</p>
          </div>
        </div>
      </div>

      <form class="space-y-10 p-6 md:p-12" novalidate @submit.prevent="handleSubmit">
        <div class="grid grid-cols-1 gap-10 md:grid-cols-2 md:gap-16">
          <div class="space-y-8">
            <div class="mb-2 flex items-center gap-3">
              <div class="flex h-8 w-8 items-center justify-center rounded-xl bg-primary/10 text-primary">
                <User class="h-4 w-4" />
              </div>
              <h3 class="text-sm font-black uppercase tracking-tight text-muted-foreground">Twój Profil</h3>
            </div>

            <div class="space-y-5">
              <div>
                <label class="text-[10px] font-black uppercase tracking-widest text-muted-foreground">Twoje Nazwisko</label>
                <input
                  v-model="form.name"
                  placeholder="Jan Kowalski"
                  class="h-12 w-full rounded-2xl border border-border bg-muted/50 px-4 text-base font-bold transition-all focus:bg-card md:h-14"
                  data-testid="submission-name"
                />
                <p v-if="errors.name" class="text-[10px] font-bold text-destructive">{{ errors.name }}</p>
              </div>
              <div>
                <label class="text-[10px] font-black uppercase tracking-widest text-muted-foreground">Kontakt E-mail</label>
                <input
                  v-model="form.email"
                  type="email"
                  placeholder="jan@redakcja.pl"
                  class="h-12 w-full rounded-2xl border border-border bg-muted/50 px-4 font-bold transition-all focus:bg-card md:h-14"
                />
                <p v-if="errors.email" class="text-[10px] font-bold text-destructive">{{ errors.email }}</p>
              </div>
              <div>
                <label class="text-[10px] font-black uppercase tracking-widest text-muted-foreground">Numer Telefonu</label>
                <input
                  v-model="form.phone"
                  placeholder="+48 000 000 000"
                  class="h-12 w-full rounded-2xl border border-border bg-muted/50 px-4 font-bold transition-all focus:bg-card md:h-14"
                />
                <p v-if="errors.phone" class="text-[10px] font-bold text-destructive">{{ errors.phone }}</p>
              </div>
            </div>
          </div>

          <div class="space-y-8">
            <div class="mb-2 flex items-center gap-3">
              <div class="flex h-8 w-8 items-center justify-center rounded-xl bg-primary/10 text-primary">
                <MapPin class="h-4 w-4" />
              </div>
              <h3 class="text-sm font-black uppercase tracking-tight text-muted-foreground">Gdzie i kiedy</h3>
            </div>

            <div class="space-y-5">
              <div>
                <label class="text-[10px] font-black uppercase tracking-widest text-muted-foreground">
                  Miejsce (Opisz słownie)
                </label>
                <input
                  v-model="form.locationName"
                  placeholder="np. Skrzyżowanie Głogowskiej i Roosevelta"
                  class="h-12 w-full rounded-2xl border border-border bg-muted/50 px-4 font-bold transition-all focus:bg-card md:h-14"
                />
                <p v-if="errors.locationName" class="text-[10px] font-bold text-destructive">
                  {{ errors.locationName }}
                </p>
              </div>

              <LocationPickerMap :model-value="pin" @update:model-value="handleLocation" @address="handleAddress" />
              <p v-if="errors.lat" class="text-[10px] font-bold text-destructive">{{ errors.lat }}</p>

              <div class="grid grid-cols-2 gap-4">
                <div>
                  <label class="text-[10px] font-black uppercase tracking-widest text-muted-foreground">Data</label>
                  <input
                    v-model="form.date"
                    type="date"
                    class="h-12 w-full rounded-2xl border border-border bg-muted/50 px-4 font-bold md:h-14"
                  />
                </div>
                <div>
                  <label class="text-[10px] font-black uppercase tracking-widest text-muted-foreground">Godzina</label>
                  <input
                    v-model="form.time"
                    type="time"
                    class="h-12 w-full rounded-2xl border border-border bg-muted/50 px-4 font-bold md:h-14"
                  />
                </div>
              </div>
              <p v-if="errors.time" class="text-[10px] font-bold text-destructive">{{ errors.time }}</p>
            </div>
          </div>
        </div>

        <div class="space-y-4">
          <div class="mb-2 flex items-center gap-3">
            <div class="flex h-8 w-8 items-center justify-center rounded-xl bg-primary/10 text-primary">
              <FileText class="h-4 w-4" />
            </div>
            <h3 class="text-sm font-black uppercase tracking-tight text-muted-foreground">Opis zdarzenia</h3>
          </div>
          <textarea
            v-model="form.description"
            placeholder="Opisz sytuację ze szczegółami... Co się stało? Czy są utrudnienia?"
            class="min-h-[140px] w-full resize-none rounded-[2rem] border border-border bg-muted/50 p-6 text-base font-medium transition-all focus:bg-card md:min-h-[180px]"
            data-testid="submission-description"
          />
          <p class="text-right text-[10px] font-black uppercase tracking-tighter text-muted-foreground">Minimum 10 znaków.</p>
          <p v-if="errors.description" class="text-[10px] font-bold text-destructive">{{ errors.description }}</p>
        </div>

        <div class="space-y-8">
          <div class="mb-2 flex items-center gap-3">
            <div class="flex h-8 w-8 items-center justify-center rounded-xl bg-primary/10 text-primary">
              <Camera class="h-4 w-4" />
            </div>
            <h3 class="text-sm font-black uppercase tracking-tight text-muted-foreground">Dowody zdjęciowe</h3>
          </div>

          <input ref="fileInput" type="file" accept="image/*" capture="environment" multiple class="hidden" @change="addImages" />

          <div class="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-5">
            <div
              v-for="(image, index) in images"
              :key="index"
              class="relative aspect-square overflow-hidden rounded-3xl border-4 border-white shadow-lg"
            >
              <img :src="image.preview" :alt="`Zdjęcie ${index + 1}`" class="absolute inset-0 h-full w-full object-cover" />
              <button
                type="button"
                class="absolute right-2 top-2 flex h-6 w-6 items-center justify-center rounded-full bg-destructive/100 text-primary-foreground shadow-md"
                aria-label="Usuń zdjęcie"
                @click="removeImage(index)"
              >
                ×
              </button>
            </div>
            <button
              v-if="images.length < 5"
              type="button"
              class="group flex aspect-square flex-col items-center justify-center gap-3 rounded-[2rem] border-2 border-dashed border-border bg-muted/50 transition-all hover:border-primary hover:bg-accent hover:text-primary"
              data-testid="submission-add-photo"
              @click="fileInput?.click()"
            >
              <div class="flex h-10 w-10 items-center justify-center rounded-2xl bg-card shadow-sm">
                <Plus class="h-6 w-6 text-muted-foreground group-hover:text-primary" />
              </div>
              <span class="text-[10px] font-black uppercase tracking-[0.2em] text-muted-foreground group-hover:text-primary">
                Dodaj
              </span>
            </button>
          </div>

          <div class="flex items-center gap-4 rounded-2xl bg-muted/50 p-4">
            <div class="h-2 flex-1 overflow-hidden rounded-full bg-border">
              <div
                :class="cn('h-full transition-all duration-500', images.length < 2 ? 'bg-destructive/100' : 'bg-success')"
                :style="{ width: `${requiredProgress}%` }"
              />
            </div>
            <span
              :class="
                cn(
                  'whitespace-nowrap text-[10px] font-black uppercase tracking-widest',
                  images.length >= 2 ? 'text-emerald-500' : 'text-muted-foreground',
                )
              "
            >
              {{ images.length }}/2 Wymagane
            </span>
          </div>
        </div>

        <button
          type="submit"
          :disabled="isSubmitting"
          class="flex h-16 w-full items-center justify-center gap-4 rounded-[2rem] bg-primary text-lg font-black text-primary-foreground shadow-2xl shadow-primary/20 transition-all hover:scale-[1.01] active:scale-[0.98] disabled:opacity-60 md:h-20 md:text-xl"
          data-testid="submission-submit"
        >
          <template v-if="isSubmitting">
            Przesyłamy... <Loader2 class="h-6 w-6 animate-spin" />
          </template>
          <template v-else>
            Wyślij Raport <Send class="h-6 w-6" />
          </template>
        </button>
      </form>
    </div>
  </div>
</template>
