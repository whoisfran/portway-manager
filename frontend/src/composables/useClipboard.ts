import { Clipboard } from '@wailsio/runtime';
import { useToast } from '@nuxt/ui/composables';

export function useClipboard() {
	const toast = useToast();

	async function copy(text: string, what: string) {
		try {
			// Without the Wails runtime (plain vite dev) this rejects and we fall back below.
			await Clipboard.SetText(text);
		} catch {
			try {
				await navigator.clipboard.writeText(text);
			} catch (err) {
				toast.add({ title: 'No se pudo copiar', description: (err as Error).message, color: 'error' });
				return;
			}
		}
		toast.add({ title: `${what} copiado`, color: 'success' });
	}

	return { copy };
}
