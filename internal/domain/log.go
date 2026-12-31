package domain

import "portway-manager/models"

// TunnelLogStore persists the log of each connection until the user clears it.
type TunnelLogStore interface {
	// Append returns a usable entry even when it could not be written.
	Append(favoriteID, source, line string) (models.LogEntry, error)
	// Read returns the most recent entries, oldest first.
	Read(favoriteID string) ([]models.LogEntry, error)
	Clear(favoriteID string) error
}
