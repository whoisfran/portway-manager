package infrastructure

import (
	"github.com/wailsapp/wails/v3/pkg/application"

	"portway-manager/internal/domain"
)

// wailsEventPublisher emite eventos hacia el frontend (y hacia los
// listeners en Go, como el de la bandeja) usando el bus de eventos de
// Wails. Resuelve la app en cada llamada con application.Get() porque
// el publisher se construye antes de application.New.
type wailsEventPublisher struct{}

func NewWailsEventPublisher() domain.EventPublisher {
	return &wailsEventPublisher{}
}

func (p *wailsEventPublisher) Publish(event string, payload any) {
	if app := application.Get(); app != nil {
		app.Event.Emit(event, payload)
	}
}
