//go:build linux

package main

import (
	"bufio"
	"context"
	"log"
	"os/exec"
	"strings"
	"time"

	wails "github.com/wailsapp/wails/v3/pkg/application"
)

// watchSystemTheme reenvia al frontend, en caliente, los cambios de la
// preferencia clara/oscura del sistema (ver systemPrefersDark, en
// este archivo), y ajusta el icono de la bandeja al nuevo tema
// (ver trayicon_linux.go).
//
// Hace falta porque en Linux el webview (webkit2gtk) no reevalua
// @media (prefers-color-scheme) cuando GNOME cambia el tema con la
// app ya abierta -- a diferencia de WebView2/WKWebView en
// Windows/macOS, donde el frontend ya lo detecta solo con matchMedia
// (ver frontend/src/stores/theme.ts). Aqui empujamos el evento
// nosotros, seleccionando el mismo gsettings que ya usa
// systemPrefersDark: cuando el escritorio no es GNOME/GTK (no hay
// gsettings), el comando simplemente no arranca y la app se queda con
// el tema detectado al iniciar, igual que antes de este cambio.
func watchSystemTheme() {
	cmd := exec.Command("gsettings", "monitor", "org.gnome.desktop.interface", "color-scheme")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return
	}
	if err := cmd.Start(); err != nil {
		return
	}

	// Hay que matar el proceso a mano cuando trayDone se cierra para no
	// dejarlo huerfano corriendo de fondo.
	go func() {
		<-trayDone
		_ = cmd.Process.Kill()
	}()

	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		wails.Get().Event.Emit("system:theme-changed", systemPrefersDark())
		refreshTrayIcon()
	}

	if err := scanner.Err(); err != nil {
		log.Printf("gsettings monitor: %v", err)
	}
	_ = cmd.Wait()
}

func systemPrefersDark() bool {
	out, err := gsettingsGet("org.gnome.desktop.interface", "color-scheme")
	return err == nil && strings.Contains(out, "prefer-dark")
}

func gsettingsGet(schema, key string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	out, err := exec.CommandContext(ctx, "gsettings", "get", schema, key).Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}
