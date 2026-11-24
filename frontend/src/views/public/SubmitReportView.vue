<script setup lang="ts">
import { computed, ref } from "vue";
import { useRouter } from "vue-router";
import { useMutation } from "@tanstack/vue-query";
import { Loader2, Send } from "lucide-vue-next";
import AppButton from "@/components/ui/AppButton.vue";
import AppInput from "@/components/ui/AppInput.vue";
import LocationPickerMap from "@/components/cms/LocationPickerMap.vue";
import { createSubmission } from "@/api/submissions.api";
import { useSeo } from "@/composables/useSeo";
import { BILGORAJ_CENTER } from "@/lib/geo";
import { submissionSchema } from "@/lib/validation";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";

const router = useRouter();
const auth = useAuthStore();
const toast = useToastStore();

useSeo({
  title: "Zgłoś zdarzenie",
  description: "Zgłoś zdarzenie z okolicy — redakcja zweryfikuje i opublikuje materiał.",
  url: "/zglos",
});

const form = ref({
  name: auth.user?.name ?? "",
  email: auth.user?.email ?? "",
  phone: "",
  locationName: "",
  lat: BILGORAJ_CENTER[0] as number,
  lng: BILGORAJ_CENTER[1] as number,
  description: "",
  date: new Date().toISOString().slice(0, 10),
  time: new Date().toTimeString().slice(0, 5),
});

const images = ref<string[]>([]);
const errors = ref<Record<string, string>>({});
const imageError = ref("");

const coordinates = computed(() => ({ lat: form.value.lat, lng: form.value.lng }));

const submitMutation = useMutation({
  mutationFn: () =>
    createSubmission(auth.token as string, {
      name: form.value.name.trim(),
      email: form.value.email.trim(),
      phone: form.value.phone.trim(),
      locationName: form.value.locationName.trim(),
      lat: form.value.lat,
      lng: form.value.lng,
      description: form.value.description.trim(),
      date: form.value.date,
      time: form.value.time,
      images: images.value,
    }),
  onSuccess: () => {
    toast.success("Zgłoszenie wysłane do redakcji");
    void router.push("/moje-zgloszenia");
  },
  onError: (error: Error) => toast.error(error.message),
});

function setCoordinates(coords: { lat: number; lng: number } | null): void {
  if (!coords) return;
  form.value.lat = coords.lat;
  form.value.lng = coords.lng;
}

async function onFiles(event: Event): Promise<void> {
  const input = event.target as HTMLInputElement;
  if (!input.files?.length) return;
  imageError.value = "";
  try {
    const files = Array.from(input.files).slice(0, 5);
    images.value = await Promise.all(
      files.map(
        (file) =>
          new Promise<string>((resolve, reject) => {
            if (file.size > 1_200_000) {
              reject(new Error(`Plik ${file.name} jest za duży (maks. 1,2 MB).`));
              return;
            }
            const reader = new FileReader();
            reader.onload = () => resolve(String(reader.result));
            reader.onerror = () => reject(new Error("Nie udało się odczytać zdjęcia."));
            reader.readAsDataURL(file);
          }),
      ),
    );
  } catch (error) {
    imageError.value = error instanceof Error ? error.message : "Błąd zdjęć.";
  } finally {
    input.value = "";
  }
}

function onSubmit(): void {
  const result = submissionSchema.safeParse(form.value);
  if (!result.success) {
    const next: Record<string, string> = {};
    for (const issue of result.error.issues) {
      const key = String(issue.path[0] ?? "form");
      if (!next[key]) next[key] = issue.message;
    }
    errors.value = next;
    return;
  }
  errors.value = {};
  submitMutation.mutate();
}
</script>

<template>
  <div class="max-w-2xl space-y-6">
    <div>
      <h1 class="text-2xl font-black">Zgłoś zdarzenie</h1>
      <p class="mt-1 text-sm text-muted-foreground">
        Opisz co się stało, gdzie i kiedy. Redakcja zweryfikuje zgłoszenie przed publikacją.
      </p>
    </div>

    <form class="space-y-4" novalidate @submit.prevent="onSubmit">
      <div class="grid gap-3 md:grid-cols-2">
        <div>
          <label class="mb-1 block text-xs font-bold uppercase text-muted-foreground">Imię</label>
          <AppInput v-model="form.name" data-testid="submission-name" />
          <p v-if="errors.name" class="mt-1 text-xs font-bold text-destructive">{{ errors.name }}</p>
        </div>
        <div>
          <label class="mb-1 block text-xs font-bold uppercase text-muted-foreground">Telefon</label>
          <AppInput v-model="form.phone" data-testid="submission-phone" />
          <p v-if="errors.phone" class="mt-1 text-xs font-bold text-destructive">{{ errors.phone }}</p>
        </div>
      </div>

      <div>
        <label class="mb-1 block text-xs font-bold uppercase text-muted-foreground">E-mail</label>
        <AppInput v-model="form.email" type="email" data-testid="submission-email" />
        <p v-if="errors.email" class="mt-1 text-xs font-bold text-destructive">{{ errors.email }}</p>
      </div>

      <div>
        <label class="mb-1 block text-xs font-bold uppercase text-muted-foreground">Miejsce</label>
        <AppInput v-model="form.locationName" placeholder="np. ul. Lubelska, Biłgoraj" data-testid="submission-location" />
        <p v-if="errors.locationName" class="mt-1 text-xs font-bold text-destructive">{{ errors.locationName }}</p>
      </div>

      <LocationPickerMap :model-value="coordinates" @update:model-value="setCoordinates" />

      <div class="grid gap-3 md:grid-cols-2">
        <div>
          <label class="mb-1 block text-xs font-bold uppercase text-muted-foreground">Data</label>
          <AppInput v-model="form.date" type="date" />
          <p v-if="errors.date" class="mt-1 text-xs font-bold text-destructive">{{ errors.date }}</p>
        </div>
        <div>
          <label class="mb-1 block text-xs font-bold uppercase text-muted-foreground">Godzina</label>
          <AppInput v-model="form.time" type="time" />
          <p v-if="errors.time" class="mt-1 text-xs font-bold text-destructive">{{ errors.time }}</p>
        </div>
      </div>

      <div>
        <label class="mb-1 block text-xs font-bold uppercase text-muted-foreground">Opis</label>
        <textarea
          v-model="form.description"
          rows="6"
          class="w-full rounded-md border border-input bg-background p-2 text-sm"
          data-testid="submission-description"
        />
        <p v-if="errors.description" class="mt-1 text-xs font-bold text-destructive">{{ errors.description }}</p>
      </div>

      <div>
        <label class="mb-1 block text-xs font-bold uppercase text-muted-foreground">Zdjęcia (maks. 5)</label>
        <input type="file" accept="image/*" multiple class="text-sm" @change="onFiles" />
        <p v-if="imageError" class="mt-1 text-xs font-bold text-destructive">{{ imageError }}</p>
        <div v-if="images.length" class="mt-2 flex flex-wrap gap-2">
          <img v-for="(image, index) in images" :key="index" :src="image" alt="" class="h-16 w-24 rounded-lg object-cover" />
        </div>
      </div>

      <div class="flex justify-end gap-3">
        <AppButton variant="outline" to="/">Anuluj</AppButton>
        <AppButton type="submit" :disabled="submitMutation.isPending.value" data-testid="submission-submit">
          <Loader2 v-if="submitMutation.isPending.value" class="h-4 w-4 animate-spin" />
          <Send v-else class="h-4 w-4" />
          Wyślij zgłoszenie
        </AppButton>
      </div>
    </form>
  </div>
</template>
