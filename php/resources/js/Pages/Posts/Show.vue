<script setup>
import { computed } from "vue";
import { Head } from "@inertiajs/vue3";
import AppLayout from "../../Layouts/AppLayout.vue";
import TopicList from "../../Components/TopicList.vue";

const props = defineProps({
    git_repo_url: {
        type: String,
    },
    post: {
        type: Object,
        required: true,
    },
});

const structuredData = computed(() =>
    JSON.stringify(
        {
            "@context": "https://schema.org",
            "@type": "BlogPosting",
            headline: props.post.title,
            description: props.post.excerpt,
            image: props.post.og_image,
            datePublished: props.post.date.iso,
            dateModified: props.post.date.iso,
            author: {
                "@type": "Person",
                name: "Dan Matthews",
                url: `${window.location.origin}/about`,
            },
            publisher: {
                "@type": "Person",
                name: "Dan Matthews",
                url: window.location.origin,
                logo: {
                    "@type": "ImageObject",
                    url: `${window.location.origin}/icons/favicon.svg`,
                },
            },
            mainEntityOfPage: {
                "@type": "WebPage",
                "@id": props.post.url,
            },
        },
        null,
        2,
    ),
);
</script>

<template>
    <AppLayout>
        <Head>
            <title>{{ post.title }}</title>
        </Head>

        <article class="article-styling max-w-[724px]">
            <header>
                <div
                    v-if="post.monthsAgo >= 6"
                    class="bg-gray-100 dark:bg-zinc-800 px-6 py-4 rounded mb-8"
                >
                    <h2 class="font-bold text-base">
                        This article is more than 6 months old.
                    </h2>
                    <p class="text-sm">
                        Please double check the validity of any information or
                        code you find in this article as it may be out of date.
                    </p>
                </div>
                <h2 class="page-title">
                    {{ post.title }}
                </h2>
                <p
                    v-if="post.excerpt"
                    class="page-lede mt-6"
                >
                    {{ post.excerpt }}
                </p>
                <dl
                    class="mt-8 flex flex-wrap gap-x-12 gap-y-4 text-sm/5 sm:mt-10 [&>div]:flex [&>div]:flex-col [&>div]:gap-1 [&_dt]:font-medium [&_dt]:text-slate-900 dark:[&_dt]:text-white [&_dd]:text-slate-600 dark:[&_dd]:text-slate-400"
                >
                    <div>
                        <dt>Date</dt>
                        <dd>
                            <time :datetime="post.date.iso">{{ post.date.formatted }}</time>
                        </dd>
                    </div>
                    <div>
                        <dt>Reading time</dt>
                        <dd>{{ post.reading_time }} min</dd>
                    </div>
                    <div v-if="post.topics?.length">
                        <dt>Topics</dt>
                        <dd><TopicList :topics="post.topics" :limit="5" /></dd>
                    </div>
                </dl>

            </header>

            <div
                class="article-body mt-10 border-t pt-12 sm:pt-16"
                data-mdx-content="true"
                v-html="post.content"
            />
        </article>
    </AppLayout>
</template>
