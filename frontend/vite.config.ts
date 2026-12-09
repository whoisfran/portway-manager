import ui from '@nuxt/ui/vite';
import vue from '@vitejs/plugin-vue';
import path from 'node:path';
import { defineConfig } from 'vite';

// https://vitejs.dev/config/
export default defineConfig({
	plugins: [
		vue(),
		ui({
			ui: {
				colors: {
					primary: 'portway',
					neutral: 'zinc',
				},
				// Nuxt UI internal icons; app icons live in src/constants/icons.ts.
				icons: {
					arrowDown: 'i-mingcute-arrow-down-line',
					arrowLeft: 'i-mingcute-arrow-left-line',
					arrowRight: 'i-mingcute-arrow-right-line',
					arrowUp: 'i-mingcute-arrow-up-line',
					caution: 'i-mingcute-alert-line',
					check: 'i-mingcute-check-line',
					chevronDoubleLeft: 'i-mingcute-arrows-left-line',
					chevronDoubleRight: 'i-mingcute-arrows-right-line',
					chevronDown: 'i-mingcute-down-line',
					chevronLeft: 'i-mingcute-left-line',
					chevronRight: 'i-mingcute-right-line',
					chevronUp: 'i-mingcute-up-line',
					close: 'i-mingcute-close-line',
					copy: 'i-mingcute-copy-2-line',
					copyCheck: 'i-mingcute-check-line',
					dark: 'i-mingcute-moon-line',
					drag: 'i-mingcute-more-2-line',
					ellipsis: 'i-mingcute-more-1-line',
					error: 'i-mingcute-close-circle-line',
					external: 'i-mingcute-external-link-line',
					eye: 'i-mingcute-eye-2-line',
					eyeOff: 'i-mingcute-eye-close-line',
					file: 'i-mingcute-file-line',
					folder: 'i-mingcute-folder-line',
					folderOpen: 'i-mingcute-folder-open-line',
					hash: 'i-mingcute-hashtag-line',
					info: 'i-mingcute-information-line',
					light: 'i-mingcute-sun-line',
					loading: 'i-mingcute-loading-line',
					menu: 'i-mingcute-menu-line',
					minus: 'i-mingcute-minimize-line',
					panelClose: 'i-mingcute-sidebar-left-close-line',
					panelOpen: 'i-mingcute-sidebar-left-open-line',
					plus: 'i-mingcute-add-line',
					reload: 'i-mingcute-refresh-1-line',
					search: 'i-mingcute-search-line',
					stop: 'i-mingcute-stop-line',
					star: 'i-mingcute-star-line',
					success: 'i-mingcute-check-circle-line',
					system: 'i-mingcute-computer-line',
					tip: 'i-mingcute-bulb-line',
					upload: 'i-mingcute-upload-2-line',
					warning: 'i-mingcute-warning-line',
				},
				toast: {
					slots: {
						title: 'text-sm font-semibold',
						description: 'text-xs text-muted',
					},
				},
			},
			icon: {
				// The default scan skips .ts files, where src/constants/icons.ts lives.
				clientBundle: { scan: { globInclude: ['src/**/*.{vue,ts}'] } },
			},
			// El tema (claro/oscuro/sistema) lo maneja stores/theme.ts:
			// desactivamos el plugin de color-mode de Nuxt UI (usa
			// useDark() de VueUse por su cuenta) para no tener dos
			// sistemas compitiendo por la clase .dark del <html>.
			colorMode: false,
		}),
	],
	resolve: {
		alias: {
			'@': path.resolve(__dirname, 'src'),
			'@/assets': path.resolve(__dirname, 'src/assets'),
			'@/layouts': path.resolve(__dirname, 'src/layouts'),
			'@/components': path.resolve(__dirname, 'src/components'),
			'@/composables': path.resolve(__dirname, 'src/composables'),
			'@/types': path.resolve(__dirname, 'src/types'),
			'@wailsjs': path.resolve(__dirname, 'wailsjs'),
		},
	},
});
