import ui from '@nuxt/ui/vite';
import vue from '@vitejs/plugin-vue';
import path from 'node:path';
import { defineConfig } from 'vite';

// https://vitejs.dev/config/
export default defineConfig({
	// 'localhost' can resolve to ::1 only, but the Wails v3 dev proxy dials tcp4 127.0.0.1.
	server: { host: '127.0.0.1' },
	plugins: [
		vue(),
		ui({
			ui: {
				colors: {
					primary: 'portway',
					neutral: 'zinc',
				},
				// Nuxt UI internal icons (Tabler); app icons live in src/constants/icons.ts.
				icons: {
					arrowDown: 'i-tabler-arrow-down',
					arrowLeft: 'i-tabler-arrow-left',
					arrowRight: 'i-tabler-arrow-right',
					arrowUp: 'i-tabler-arrow-up',
					caution: 'i-tabler-alert-triangle',
					check: 'i-tabler-check',
					chevronDoubleLeft: 'i-tabler-chevrons-left',
					chevronDoubleRight: 'i-tabler-chevrons-right',
					chevronDown: 'i-tabler-chevron-down',
					chevronLeft: 'i-tabler-chevron-left',
					chevronRight: 'i-tabler-chevron-right',
					chevronUp: 'i-tabler-chevron-up',
					close: 'i-tabler-x',
					copy: 'i-tabler-copy',
					copyCheck: 'i-tabler-check',
					dark: 'i-tabler-moon',
					drag: 'i-tabler-grip-vertical',
					ellipsis: 'i-tabler-dots',
					error: 'i-tabler-circle-x',
					external: 'i-tabler-external-link',
					eye: 'i-tabler-eye',
					eyeOff: 'i-tabler-eye-off',
					file: 'i-tabler-file',
					folder: 'i-tabler-folder',
					folderOpen: 'i-tabler-folder-open',
					hash: 'i-tabler-hash',
					info: 'i-tabler-info-circle',
					light: 'i-tabler-sun',
					loading: 'i-tabler-loader-2',
					menu: 'i-tabler-menu-2',
					minus: 'i-tabler-minus',
					panelClose: 'i-tabler-layout-sidebar-left-collapse',
					panelOpen: 'i-tabler-layout-sidebar-left-expand',
					plus: 'i-tabler-plus',
					reload: 'i-tabler-refresh',
					search: 'i-tabler-search',
					stop: 'i-tabler-player-stop',
					star: 'i-tabler-star',
					success: 'i-tabler-circle-check',
					system: 'i-tabler-device-desktop',
					tip: 'i-tabler-bulb',
					upload: 'i-tabler-upload',
					warning: 'i-tabler-alert-triangle',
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
			'@bindings': path.resolve(__dirname, 'bindings'),
		},
	},
});
