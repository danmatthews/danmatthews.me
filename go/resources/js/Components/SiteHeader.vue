<script setup>
import {Link, usePage} from '@inertiajs/vue3';
import NavItem from './NavItem.vue';
import {computed} from 'vue';
import MobileNavItem from "./MobileNavItem.vue";

defineProps({
    mobileOpen: {
        type: Boolean,
        default: false,
    },
});

const emit = defineEmits(['toggle-mobile']);
const page = usePage();
const navigation = computed(() => page.props.navigation ?? []);
</script>

<template>
    <header class="relative mb-8 flex items-center justify-between py-8 sm:mb-10 sm:py-10">
        <Link href="/" class="flex items-center gap-4">
            <h1 class="text-2xl font-medium leading-none tracking-[-0.03em] text-pretty text-accent">Dan<br />Matthews</h1>
        </Link>

        <nav class="pointer-events-auto relative gap-6 items-center hidden md:flex">
            <NavItem
                v-for="item in navigation"
                :key="item.url"
                :item="item"

            />
        </nav>

        <UDrawer
            direction="top"
        >
            <UButton icon="i-lucide-menu" variant="link" color="neutral" class="block md:hidden"/>

            <template #body>
                <nav class="p-4">
                    <MobileNavItem
                        v-for="item in navigation"
                        :key="item.url"
                        :item="item"
                    />
                </nav>
            </template>
        </UDrawer>


    </header>
</template>
