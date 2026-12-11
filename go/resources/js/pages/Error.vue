<script setup lang="ts">
defineProps<{ error: { status: number; message: string } }>();
</script>

<template>
    <main class="flex min-h-screen items-center justify-center gap-4 bg-white px-6 text-slate-900">
        <strong>{{ error.status }}</strong>
        <p>{{ error.message }}</p>
    </main>
</template>
