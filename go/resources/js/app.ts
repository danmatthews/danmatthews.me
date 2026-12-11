import '../css/app.css';
import { createInertiaApp } from '@inertiajs/vue3';
import { createApp, h, type DefineComponent } from 'vue';
import { resolvePageComponent } from 'laravel-vite-plugin/inertia-helpers';
import ui from '@nuxt/ui/vue-plugin';

void createInertiaApp({
    serverHead: true,
    title: (title) => title ? `${title} | Dan Matthews` : 'Dan Matthews',
    resolve: (name) => resolvePageComponent<DefineComponent>(`./pages/${name}.vue`, import.meta.glob<DefineComponent>('./pages/**/*.vue')),
    setup({ el, App, props, plugin }) {
        createApp({ render: () => h(App, props) }).use(plugin).use(ui).mount(el);
    },
    progress: { color: '#0f172a' },
});
