<script setup>
defineProps({
    bio: {
        type: String,
        default: "",
    },
});
</script>

<template>
    <aside class="flex items-start gap-5">
        <img
            :src="'/images/about.webp'"
            alt="Dan Matthews"
            class="size-16 shrink-0 rounded-sm object-cover"
            width="64"
            height="64"
        />
        <div class="min-w-0">
            <h2 class="text-xl/[1.4] font-medium tracking-[-0.02em] text-slate-900 dark:text-white">Hi, I'm Dan...</h2>
            <div
                class="article-body mt-2"
                v-html="bio"
            />
        </div>
    </aside>
</template>
