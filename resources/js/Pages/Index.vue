<script setup>
import {Head, InfiniteScroll, Link, usePage} from '@inertiajs/vue3';
import AppLayout from '../Layouts/AppLayout.vue';
import {computed} from 'vue';
import PostTable from "../Components/PostTable.vue";
import AuthorBio from "../Components/AuthorBio.vue";

const props = defineProps({
    posts: {
        type: Object,
        required: true,
    },
    pageTitle: {
        type: String,
        required: true,
    },
    intro: {
        type: Object,
        default: () => ({}),
    },
    bio: {
        type: String,
        default: "",
    },
    // Active filter: "post", "link", or null for everything.
    type: {
        type: String,
        default: null,
    },
});

const tabs = [
    {label: "All", type: null, href: "/"},
    {label: "Posts", type: "post", href: "/?type=posts"},
    {label: "Links", type: "link", href: "/?type=links"},
];

const page = usePage();
const canonical = computed(() => page.props.canonical);
</script>

<template>
    <AppLayout>
        <Head>
            <title>{{ pageTitle }}</title>
            <meta name="description" :content="intro?.subheading || 'Posts by Dan Matthews'">
            <link rel="canonical" :href="canonical">
        </Head>

        <div class="flex flex-col gap-10 sm:gap-12">
            <AuthorBio :bio="bio" class="max-w-[724px]"/>

            <div>
                <nav aria-label="Filter by type" class="mb-3 flex justify-end gap-5 text-sm">
                    <Link
                        v-for="tab in tabs"
                        :key="tab.label"
                        :href="tab.href"
                        :aria-current="tab.type === type ? 'page' : undefined"
                        :class="tab.type === type
                            ? 'font-medium text-slate-900 underline decoration-2 underline-offset-[6px] dark:text-white'
                            : 'text-slate-500 hover:text-slate-900 dark:text-slate-400 dark:hover:text-white'"
                        class="transition-colors"
                    >{{ tab.label }}</Link>
                </nav>

                <!-- Keyed by type so infinite scroll restarts from page 1 when the filter changes. -->
                <InfiniteScroll data="posts" :key="type ?? 'all'">
                    <PostTable v-if="posts.data?.length" :posts="posts.data"/>
                </InfiniteScroll>
            </div>
        </div>
    </AppLayout>
</template>
