//go:build windows

package main

import (
	"log"

	wails "github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

var notificationService *notifications.NotificationService

// notificationServices registra el servicio de notificaciones de Wails:
// en Windows/macOS solo hay respuesta cuando el usuario hace clic, no
// cuando descarta la notificacion. Ver notifications_linux.go para el
// caso que si los confunde.
func notificationServices() []wails.Service {
	notificationService = notifications.New()
	return []wails.Service{wails.NewService(notificationService)}
}

func initNotifications() {
	notificationService.OnNotificationResponse(func(result notifications.NotificationResult) {
		if result.Error != nil {
			log.Printf("respuesta de notificacion invalida: %v", result.Error)
			return
		}
		favoriteID, _ := result.Response.UserInfo["favoriteId"].(string)
		openFromNotification(favoriteID)
	})
}

// sendNotification muestra una notificacion de sistema que, al hacer
// clic en ella, reabre la ventana y selecciona el perfil favoriteID
// (ver openFromNotification).
func sendNotification(id, title, body, favoriteID string) {
	// Las notificaciones de sistema son un extra, no algo de lo que
	// dependa poder usar la app: si no hay un servicio disponible, esto
	// no debe tumbar la app entera.
	if err := notificationService.SendNotification(notifications.NotificationOptions{
		ID:    id,
		Title: title,
		Body:  body,
		// Recuperado en OnNotificationResponse (ver initNotifications).
		Data: map[string]interface{}{"favoriteId": favoriteID},
	}); err != nil {
		log.Printf("no se pudo enviar la notificacion del sistema: %v", err)
	}
}
