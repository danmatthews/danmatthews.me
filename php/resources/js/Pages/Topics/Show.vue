<script setup>
import {Head, InfiniteScroll, usePage} from '@inertiajs/vue3';
import {computed} from 'vue';
import AppLayout from '../../Layouts/AppLayout.vue';
import PageTitle from "../../Components/PageTitle.vue";
import PostTable from "../../Components/PostTable.vue";

const props = defineProps({
    topic: {
        type: Object,
        required: true,
    },
    posts: {
        type: Object,
        required: true,
    },
    pageTitle: {
        type: String,
        required: true,
    },
});

const page = usePage();
const canonical = computed(() => page.props.canonical);
</script>

<template>
    <AppLayout>
        <Head>
            <title>{{ pageTitle }}</title>
            <meta name="description" :content="`Posts and links tagged with ${topic.name}`">
            <link rel="canonical" :href="canonical">
        </Head>

        <PageTitle
            class="mb-10 sm:mb-12"
            :title="`#${topic.name}`"
            :lede="`${topic.count} ${topic.count === 1 ? 'entry' : 'entries'} under this topic.`"
        />

        <InfiniteScroll data="posts">
            <PostTable v-if="posts.data?.length" :posts="posts.data" />
        </InfiniteScroll>
    </AppLayout>
</template>
