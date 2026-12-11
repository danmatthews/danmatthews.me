<script setup>
defineProps({
    title: {type: String, required: true},
    // Optional standfirst shown under the title.
    lede: {type: String, default: null},
});
</script>

<template>
    <header>
        <h1 class="page-title">{{ title }}</h1>
        <p v-if="lede || $slots.default" class="page-lede mt-6">
            <slot>{{ lede }}</slot>
        </p>
    </header>
</template>
