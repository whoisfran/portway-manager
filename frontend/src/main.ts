import './assets/css/main.css';

import ui from '@nuxt/ui/vue-plugin';
import { createPinia } from 'pinia';
import { Events } from '@wailsio/runtime';
import { createApp, nextTick } from 'vue';
import { createRouter, createWebHistory } from 'vue-router';
import App from './App.vue';
import { useThemeStore } from './stores/theme';

const router = createRouter({
	routes: [],
	history: createWebHistory(),
});

const app = createApp(App).use(createPinia()).use(router).use(ui);

// Antes de montar: aplica la clase .light/.dark que main.css usa para
// elegir la paleta, para no arrancar con un flash del tema equivocado.
useThemeStore().init();

app.mount('#app');

// The window starts hidden (see main.go) and WebKitGTK does not run
// requestAnimationFrame callbacks while hidden, so waiting for frames would
// never fire. After nextTick the DOM is mounted and the CSS from <head> applied.
void nextTick(() => {
	try {
		void Events.Emit('app:ready')?.catch(() => {});
	} catch {
		// No Wails runtime (plain vite in a browser).
	}
});
