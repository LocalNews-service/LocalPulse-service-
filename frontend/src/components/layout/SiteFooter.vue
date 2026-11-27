<script setup lang="ts">
import { Building2, FileText, Github, Mail, MapPin, Megaphone, Phone, Sparkles } from "lucide-vue-next";
import pl from "@/i18n/pl";
import BrandMark from "@/components/brand/BrandMark.vue";
import NewsletterSignup from "@/components/public/NewsletterSignup.vue";

const legalLinks = [
  { to: "/o-nas", label: pl.footer.about },
  { to: "/redakcja", label: pl.footer.editorial },
  { to: "/reklama", label: pl.footer.advertising },
  { to: "/kontakt", label: pl.footer.contact },
  { to: "/polityka-prywatnosci", label: pl.footer.privacy },
  { to: "/regulamin", label: pl.footer.terms },
];

const year = new Date().getFullYear();

function openCookieSettings(): void {
  window.dispatchEvent(new Event("lp:open-cookie-settings"));
}
</script>

<template>
  <footer class="mt-auto border-t border-primary/20 bg-primary text-primary-foreground">
    <div class="container py-10 md:py-14">
      <div class="grid grid-cols-1 gap-10 sm:grid-cols-2 lg:grid-cols-12 lg:gap-8">
        <div class="lg:col-span-4">
          <RouterLink to="/" class="mb-4 inline-flex items-center gap-2">
            <BrandMark tone="light" />
            <span class="text-xl font-black tracking-tight">
              {{ pl.branding.logoPrefix }}<span class="text-white/90">{{ pl.branding.logoSuffix }}</span>
            </span>
          </RouterLink>
          <p class="max-w-sm text-sm leading-relaxed text-primary-foreground/75">{{ pl.footer.tagline }}</p>
          <div class="mt-4 flex flex-wrap gap-3">
            <RouterLink to="/mapa" class="inline-flex items-center gap-1.5 text-sm font-medium text-white/90 transition-colors hover:text-white">
              <MapPin class="h-4 w-4" />
              {{ pl.nav.map }}
            </RouterLink>
            <a
              href="https://github.com/Xmausix/Bi-gorajskie-og-oszenia"
              target="_blank"
              rel="noreferrer"
              class="inline-flex items-center gap-1.5 text-sm font-medium text-white/90 transition-colors hover:text-white"
            >
              <Github class="h-4 w-4" />
              Repo ogłoszeń
            </a>
          </div>
        </div>

        <div class="lg:col-span-2">
          <h3 class="mb-4 flex items-center gap-2 text-sm font-bold uppercase tracking-wide text-white/90">
            <Phone class="h-4 w-4" />
            {{ pl.footer.callUs }}
          </h3>
          <p class="mb-1 text-xs text-primary-foreground/70">{{ pl.footer.emergencyPhone }}</p>
          <a href="tel:533188100" class="text-xl font-black transition-colors hover:text-white">533 188 100</a>
          <h3 class="mb-3 mt-6 flex items-center gap-2 text-sm font-bold uppercase tracking-wide text-white/90">
            <Mail class="h-4 w-4" />
            {{ pl.footer.writeUs }}
          </h3>
          <a href="mailto:redakcja@112bilgoraj.pl" class="break-all text-sm font-semibold hover:underline">
            redakcja@112bilgoraj.pl
          </a>
        </div>

        <div class="lg:col-span-2">
          <h3 class="mb-4 flex items-center gap-2 text-sm font-bold uppercase tracking-wide text-white/90">
            <Megaphone class="h-4 w-4" />
            {{ pl.footer.classifieds }}
          </h3>
          <ul class="space-y-2.5 text-sm">
            <li v-for="item in pl.footer.classifiedsLinks" :key="item.to">
              <RouterLink :to="item.to" class="text-primary-foreground/85 transition-colors hover:text-white hover:underline">
                {{ item.label }}
              </RouterLink>
            </li>
          </ul>
        </div>

        <div class="lg:col-span-2">
          <h3 class="mb-4 flex items-center gap-2 text-sm font-bold uppercase tracking-wide text-white/90">
            <Building2 class="h-4 w-4" />
            {{ pl.footer.business }}
          </h3>
          <ul class="space-y-2.5 text-sm">
            <li v-for="item in pl.footer.businessLinks" :key="item.to">
              <RouterLink :to="item.to" class="text-primary-foreground/85 transition-colors hover:text-white hover:underline">
                {{ item.label }}
              </RouterLink>
            </li>
          </ul>
        </div>

        <div class="lg:col-span-2">
          <h3 class="mb-4 flex items-center gap-2 text-sm font-bold uppercase tracking-wide text-white/90">
            <Sparkles class="h-4 w-4" />
            {{ pl.footer.highlights }}
          </h3>
          <p class="mb-3 text-xs text-primary-foreground/70">{{ pl.footer.highlightsDesc }}</p>
          <RouterLink to="/wydarzenia" class="block rounded-lg bg-white/10 p-4 text-sm font-semibold transition hover:bg-white/20">
            {{ pl.footer.seeEvents }}
          </RouterLink>
        </div>

        <NewsletterSignup class="lg:col-span-4" />
      </div>

      <div class="mt-10 border-t border-white/15 pt-6">
        <div class="flex flex-col gap-4 md:flex-row md:items-center md:justify-between">
          <nav class="flex flex-wrap gap-x-5 gap-y-2 text-xs">
            <a href="/rss/artykuly.xml" class="text-primary-foreground/75 transition-colors hover:text-white">
              RSS artykuły
            </a>
            <a href="/rss/ogloszenia.xml" class="text-primary-foreground/75 transition-colors hover:text-white">
              RSS ogłoszenia
            </a>
            <button
              type="button"
              class="text-primary-foreground/75 transition-colors hover:text-white"
              @click="openCookieSettings"
            >
              Prywatność i cookies
            </button>
            <RouterLink
              v-for="item in legalLinks"
              :key="item.to"
              :to="item.to"
              class="text-primary-foreground/75 transition-colors hover:text-white"
            >
              {{ item.label }}
            </RouterLink>
          </nav>
          <p class="flex items-center gap-1.5 text-xs text-primary-foreground/60">
            <FileText class="h-3.5 w-3.5 shrink-0" />
            © {{ year }} {{ pl.footer.copyright }}
          </p>
        </div>
      </div>
    </div>
  </footer>
</template>
