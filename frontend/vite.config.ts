import ui from '@nuxt/ui/vite';
import vue from '@vitejs/plugin-vue';
import path from 'node:path';
import { defineConfig } from 'vite';

const field = {
	slots: { base: 'rounded-lg' },
	variants: {
		size: { md: { base: 'h-[38px] px-3' } },
		variant: { outline: 'ring-default' },
	},
};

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
				button: {
					slots: { base: 'rounded-lg' },
					compoundVariants: [
						{ color: 'neutral', variant: 'outline', class: 'ring-default bg-default dark:bg-elevated' },
					],
				},
				input: field,
				inputMenu: field,
				inputNumber: {
					slots: { base: 'rounded-lg' },
					variants: { size: { md: 'h-[38px] px-3' }, variant: { outline: 'ring-default' } },
				},
				select: field,
				textarea: {
					slots: { base: 'rounded-lg' },
					variants: { size: { md: { base: 'px-3 py-2' } }, variant: { outline: 'ring-default' } },
				},
				formField: {
					slots: { label: 'text-[13px] text-toned' },
					variants: {
						required: { true: { label: 'after:ms-1' } },
						orientation: { vertical: { container: 'mt-1.5' } },
					},
				},
				switch: {
					slots: { base: 'data-[state=unchecked]:bg-(--ui-text-muted)', thumb: 'bg-white', label: 'font-normal' },
				},
				tabs: {
					slots: { list: 'h-[38px] gap-[3px] p-[3px] border border-default' },
					variants: {
						variant: { pill: { list: 'bg-default', indicator: 'shadow-none' } },
						size: { xs: { trigger: 'text-[13px]' } },
					},
					compoundVariants: [
						{ orientation: 'horizontal', variant: 'pill', class: { indicator: 'inset-y-[3px]' } },
						{
							color: 'neutral',
							variant: 'pill',
							class: { indicator: 'bg-accented', trigger: 'grow data-[state=active]:text-default' },
						},
					],
				},
				modal: {
					slots: {
						header: 'min-h-[54px] shrink-0 px-[22px] py-3 sm:px-[22px]',
						title: 'text-[17px]',
						description: 'text-toned',
						body: 'p-[22px] sm:p-[22px]',
						footer: 'h-[60px] shrink-0 px-[22px] py-0 sm:px-[22px]',
						close: 'top-[11px] end-3.5',
					},
					variants: {
						fullscreen: { false: { content: 'rounded-[14px] bg-default dark:bg-muted' } },
						overlay: { true: { overlay: 'bg-black/60' } },
					},
				},
				toast: {
					slots: {
						title: 'text-sm font-semibold',
						description: 'text-xs text-muted select-text',
					},
				},
			},
			icon: { clientBundle: false },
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
