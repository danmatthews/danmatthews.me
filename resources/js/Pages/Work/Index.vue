<script setup>
import { Head, usePage } from "@inertiajs/vue3";
import { computed } from "vue";
import AppLayout from "../../Layouts/AppLayout.vue";
import PageTitle from "../../Components/PageTitle.vue";

const props = defineProps({
    currentPosition: {
        type: Object,
        required: true,
    },
    openSource: {
        type: Object,
        required: true,
    },
    everythingElse: {
        type: Array,
        required: true,
    },
});

const page = usePage();
const canonical = computed(() => page.props.canonical);
</script>

<template>
    <AppLayout>
        <Head>
            <title>Work</title>
            <link rel="canonical" :href="canonical" />
        </Head>

        <PageTitle class="mb-10 sm:mb-12" title="Work" />

        <div class="max-w-[724px]">
            <h2 class="section-title mt-0!">
                Current Position
            </h2>
            <div class="article-body">
                <p>
                    Currently i'm the CTO over at
                    <a href="https://socialsync.io" target="_blank">Social Sync</a>.
                </p>
            </div>

            <h2 class="section-title">
                Open Source
            </h2>
            <div
                class="article-body"
                v-html="openSource.description"
            />
            <ul role="list" class="mt-8 space-y-6">
                <li
                    v-for="pkg in openSource.packages"
                    :key="pkg.title"
                    class="group relative gap-8 items-center"
                >
                    <a class="block" :href="pkg.url">
                        <h3 class="flex items-center gap-1.5 text-[17px]/[1.5] font-medium tracking-[-0.01em] text-slate-900 group-hover:underline group-hover:underline-offset-4 dark:text-white">
                            <span>{{ pkg.title }}</span>
                            <svg
                                xmlns="http://www.w3.org/2000/svg"
                                viewBox="0 0 16 16"
                                fill="currentColor"
                                class="size-4 text-slate-400 transition-colors group-hover:text-slate-900 dark:text-slate-500 dark:group-hover:text-white"
                            >
                                <path
                                    d="M6.22 8.72a.75.75 0 0 0 1.06 1.06l5.22-5.22v1.69a.75.75 0 0 0 1.5 0v-3.5a.75.75 0 0 0-.75-.75h-3.5a.75.75 0 0 0 0 1.5h1.69L6.22 8.72Z"
                                />
                                <path
                                    d="M3.5 6.75c0-.69.56-1.25 1.25-1.25H7A.75.75 0 0 0 7 4H4.75A2.75 2.75 0 0 0 2 6.75v4.5A2.75 2.75 0 0 0 4.75 14h4.5A2.75 2.75 0 0 0 12 11.25V9a.75.75 0 0 0-1.5 0v2.25c0 .69-.56 1.25-1.25 1.25h-4.5c-.69 0-1.25-.56-1.25-1.25v-4.5Z"
                                />
                            </svg>
                        </h3>
                        <p
                            class="mt-1 text-[15px]/[1.6] text-pretty text-slate-600 dark:text-slate-400"
                        >
                            {{ pkg.description }}
                        </p>
                    </a>
                </li>
            </ul>

            <h2 class="section-title">
                Everything Else
            </h2>
            <ul role="list" class="space-y-6">
                <li
                    v-for="project in everythingElse"
                    :key="project.title"
                    class="group relative gap-8 items-center"
                >
                    <a class="block" :href="project.url">
                        <h3 class="flex items-center gap-1.5 text-[17px]/[1.5] font-medium tracking-[-0.01em] text-slate-900 group-hover:underline group-hover:underline-offset-4 dark:text-white">
                            <span>{{ project.title }}</span>
                            <svg
                                xmlns="http://www.w3.org/2000/svg"
                                viewBox="0 0 16 16"
                                fill="currentColor"
                                class="size-4 text-slate-400 transition-colors group-hover:text-slate-900 dark:text-slate-500 dark:group-hover:text-white"
                            >
                                <path
                                    d="M6.22 8.72a.75.75 0 0 0 1.06 1.06l5.22-5.22v1.69a.75.75 0 0 0 1.5 0v-3.5a.75.75 0 0 0-.75-.75h-3.5a.75.75 0 0 0 0 1.5h1.69L6.22 8.72Z"
                                />
                                <path
                                    d="M3.5 6.75c0-.69.56-1.25 1.25-1.25H7A.75.75 0 0 0 7 4H4.75A2.75 2.75 0 0 0 2 6.75v4.5A2.75 2.75 0 0 0 4.75 14h4.5A2.75 2.75 0 0 0 12 11.25V9a.75.75 0 0 0-1.5 0v2.25c0 .69-.56 1.25-1.25 1.25h-4.5c-.69 0-1.25-.56-1.25-1.25v-4.5Z"
                                />
                            </svg>
                        </h3>
                        <p
                            class="mt-1 text-[15px]/[1.6] text-pretty text-slate-600 dark:text-slate-400"
                        >
                            {{ project.description }}
                        </p>
                    </a>
                </li>
            </ul>
        </div>
    </AppLayout>
</template>
