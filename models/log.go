package models

const (
	LogSourceSession = "session" // start/stop marks
	LogSourceApp     = "app"     // the app's own "[portway]" lines
	LogSourceStdout  = "stdout"
	LogSourceStderr  = "stderr"
)

type LogEntry struct {
	// At is in unix microseconds (fits a JS number) and is unique, so it doubles as ordering key.
	At     int64  `json:"at"`
	Source string `json:"source"`
	Line   string `json:"line"`
}

// TunnelLogEvent is the payload of the "tunnel:log" event.
type TunnelLogEvent struct {
	FavoriteID string `json:"favoriteId"`
	LogEntry
}
