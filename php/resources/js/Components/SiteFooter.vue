<script setup>
import { Link, usePage } from "@inertiajs/vue3";
import { computed } from "vue";
import { useTheme } from "../theme.js";

const page = usePage();
const navigation = computed(() => page.props.navigation ?? []);

const socialLabels = {
    bluesky: "Bluesky",
    twitter: "Twitter",
    instagram: "Instagram",
    linkedin: "LinkedIn",
    github: "GitHub",
};

const socials = computed(() =>
    Object.entries(page.props.socialLinks ?? {}).map(([key, url]) => ({
        label: socialLabels[key] ?? key,
        url,
    })),
);

const year = new Date().getFullYear();

const { theme, setTheme } = useTheme();
const themes = [
    { value: "light", label: "Light" },
    { value: "dark", label: "Dark" },
    { value: "auto", label: "Auto" },
];

const linkClass =
    "text-slate-600 transition-colors hover:text-slate-900 dark:text-slate-400 dark:hover:text-white";
</script>

<template>
    <footer class="border-t bg-slate-100 dark:bg-white/[0.03]">
        <div class="mx-auto max-w-5xl px-4 py-12 sm:py-16">
            <div class="grid gap-10 sm:grid-cols-[1fr_auto_auto] sm:gap-16">
                <div>
                    <Link href="/" class="text-xl/none font-medium tracking-[-0.03em] text-accent">
                        Dan Matthews
                    </Link>
                    <p class="mt-3 max-w-xs text-sm/6 text-slate-600 dark:text-slate-400">
                        Thanks for reading. New posts and links land in the
                        <a href="/feed" class="underline decoration-current/40 underline-offset-4 hover:decoration-current">RSS feed</a>
                        first.
                    </p>
                </div>

                <nav aria-label="Site">
                    <h2 class="text-sm font-medium text-slate-900 dark:text-white">Site</h2>
                    <ul role="list" class="mt-3 space-y-2 text-sm">
                        <li v-for="item in navigation" :key="item.url">
                            <a v-if="item.external" :href="item.url" target="_blank" rel="noopener noreferrer" :class="linkClass">{{ item.title }}</a>
                            <Link v-else :href="item.url" :class="linkClass">{{ item.title }}</Link>
                        </li>
                        <li><a href="/feed" :class="linkClass">RSS</a></li>
                    </ul>
                </nav>

                <nav aria-label="Elsewhere">
                    <h2 class="text-sm font-medium text-slate-900 dark:text-white">Elsewhere</h2>
                    <ul role="list" class="mt-3 space-y-2 text-sm">
                        <li><Link href="/minipainting" :class="linkClass">Mini Painting</Link></li>
                        <li v-for="social in socials" :key="social.url">
                            <a :href="social.url" target="_blank" rel="noopener noreferrer" :class="linkClass">{{ social.label }}</a>
                        </li>
                        <li><a href="mailto:dan@danmatthews.me" :class="linkClass">Email</a></li>
                    </ul>
                </nav>
            </div>

            <div class="mt-12 flex flex-wrap items-center justify-between gap-4 border-t pt-6 text-xs text-slate-500 dark:text-slate-400">
                <p>&copy; {{ year }} Dan Matthews</p>

                <div role="group" aria-label="Colour theme" class="flex items-center gap-4">
                    <button
                        v-for="option in themes"
                        :key="option.value"
                        type="button"
                        :aria-pressed="theme === option.value"
                        :class="theme === option.value
                            ? 'font-medium text-slate-900 underline decoration-2 underline-offset-[5px] dark:text-white'
                            : 'hover:text-slate-900 dark:hover:text-white'"
                        class="cursor-pointer transition-colors"
                        @click="setTheme(option.value)"
                    >{{ option.label }}</button>
                </div>
            </div>
        </div>
    </footer>
</template>
