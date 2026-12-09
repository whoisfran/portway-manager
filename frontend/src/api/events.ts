import { Events } from '@wailsio/runtime';
import type { Tunnel, TunnelLogLine, UpdateInfo } from '@/types/domain';

/**
 * Adaptador tipado sobre los eventos que el backend emite via el
 * runtime de Wails (el payload llega en event.data) para reflejar el estado de los tuneles en vivo.
 * Cada suscripcion devuelve su propia funcion de "unsubscribe".
 */
export function onTunnelStatusChanged(handler: (tunnel: Tunnel) => void): () => void {
	return Events.On('tunnel:status', (event) => handler(event.data));
}

export function onTunnelLog(handler: (entry: TunnelLogLine) => void): () => void {
	return Events.On('tunnel:log', (event) => handler(event.data));
}

// Solo lo emite el backend en Linux, cuando detecta un cambio de tema
// del sistema en caliente (ver systemtheme_linux.go): en Windows/macOS
// el frontend ya lo detecta solo (ver stores/theme.ts).
export function onSystemThemeChanged(handler: (prefersDark: boolean) => void): () => void {
	return Events.On('system:theme-changed', (event) => handler(event.data));
}

// Se emite al hacer clic en la notificacion de sistema de un tunel
// que termino con error (ver notifyTunnelEnded y openFromNotification,
// en tray.go), para seleccionar ese perfil al reabrir la ventana.
export function onProfileSelectRequested(handler: (favoriteId: string) => void): () => void {
	return Events.On('profile:select-requested', (event) => handler(event.data));
}

// Se emite una sola vez al iniciar (ver checkForUpdatesOnStartup, en
// update_check.go) si hay una version mas nueva publicada en GitHub.
export function onUpdateAvailable(handler: (info: UpdateInfo) => void): () => void {
	return Events.On('update:available', (event) => handler(event.data));
}
