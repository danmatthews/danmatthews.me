<script setup>
import { Link } from "@inertiajs/vue3";

defineProps({
    posts: { type: Array, required: true },
});
</script>

<template>
    <!--
        Each row is a subgrid of the list so columns line up across rows.
        Rows overlap by 1px (-mt-px) so borders don't double up.
    -->
    <ul class="grid grid-cols-[auto_minmax(0,1fr)_auto] text-base">
        <li
            v-for="post in posts"
            :key="post.id"
            class="group relative col-span-full -mt-px grid grid-cols-subgrid border first:mt-0 [&>div]:py-3 hover:bg-slate-50 dark:hover:bg-slate-800/50"
        >
            <div
                class="px-3 text-right whitespace-nowrap text-xs leading-6 text-slate-500 dark:text-slate-400"
            >
                <time :datetime="post.date.iso">{{ post.date.short }}</time>
            </div>
            <div class="border-l px-3 leading-6">
                <!-- The ::after overlay stretches each link over the whole row so the row is clickable. -->
                <a
                    v-if="post.type === 'link'"
                    :href="post.url"
                    target="_blank"
                    rel="noopener noreferrer"
                    class="text-pretty hover:underline after:absolute after:inset-0 after:content-[''] focus-visible:outline-none focus-visible:after:outline focus-visible:after:outline-2"
                    >{{ post.title }}</a
                >
                <Link
                    v-else
                    :href="post.url"
                    class="text-pretty hover:underline after:absolute after:inset-0 after:content-[''] focus-visible:outline-none focus-visible:after:outline focus-visible:after:outline-2"
                    >{{ post.title }}</Link
                >
            </div>

            <!-- Indicator column: no left border so it reads as part of the cell before it. -->
            <div class="flex items-center justify-end pr-3">
                <span
                    aria-hidden="true"
                    class="flex shrink-0 items-center gap-1 text-xs text-slate-400 transition-colors group-hover:text-slate-900 dark:text-slate-500 dark:group-hover:text-white"
                >
                    <!-- Root domain (when there's room) + external link icon for links -->
                    <template v-if="post.type === 'link'">
                        <span
                            v-if="post.root_domain"
                            class="mr-1 hidden md:inline"
                            >{{ post.root_domain }}</span
                        >
                        <svg
                            xmlns="http://www.w3.org/2000/svg"
                            viewBox="0 0 16 16"
                            fill="currentColor"
                            class="size-4"
                        >
                            <path
                                d="M6.22 8.72a.75.75 0 0 0 1.06 1.06l5.22-5.22v1.69a.75.75 0 0 0 1.5 0v-3.5a.75.75 0 0 0-.75-.75h-3.5a.75.75 0 0 0 0 1.5h1.69L6.22 8.72Z"
                            />
                            <path
                                d="M3.5 6.75c0-.69.56-1.25 1.25-1.25H7A.75.75 0 0 0 7 4H4.75A2.75 2.75 0 0 0 2 6.75v4.5A2.75 2.75 0 0 0 4.75 14h4.5A2.75 2.75 0 0 0 12 11.25V9a.75.75 0 0 0-1.5 0v2.25c0 .69-.56 1.25-1.25 1.25h-4.5c-.69 0-1.25-.56-1.25-1.25v-4.5Z"
                            />
                        </svg>
                    </template>
                    <!-- "Read" + chevron for posts -->
                    <template v-else>
                        Read
                        <svg
                            xmlns="http://www.w3.org/2000/svg"
                            viewBox="0 0 16 16"
                            fill="currentColor"
                            class="size-4"
                        >
                            <path
                                fill-rule="evenodd"
                                d="M6.22 4.22a.75.75 0 0 1 1.06 0l3.25 3.25a.75.75 0 0 1 0 1.06l-3.25 3.25a.75.75 0 0 1-1.06-1.06L8.94 8 6.22 5.28a.75.75 0 0 1 0-1.06Z"
                                clip-rule="evenodd"
                            />
                        </svg>
                    </template>
                </span>
            </div>
        </li>
    </ul>
</template>
