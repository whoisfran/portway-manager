package main

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	wails "github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"portway-manager/internal/infrastructure"
)

const (
	defaultWindowWidth  = 1280
	defaultWindowHeight = 800
	minWindowWidth      = 960
	minWindowHeight     = 600
	maxWindowSize       = 8192
	windowStateFile     = "window-state.json"
)

type windowState struct {
	Width     int  `json:"width"`
	Height    int  `json:"height"`
	Maximised bool `json:"maximised"`
}

func defaultWindowState() windowState {
	return windowState{Width: defaultWindowWidth, Height: defaultWindowHeight}
}

func windowStatePath() (string, error) {
	dir, err := infrastructure.AppConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, windowStateFile), nil
}

// loadWindowState never fails: a missing or invalid file yields the defaults.
func loadWindowState(path string) windowState {
	data, err := os.ReadFile(path)
	if err != nil {
		return defaultWindowState()
	}
	var s windowState
	if err := json.Unmarshal(data, &s); err != nil {
		return defaultWindowState()
	}
	s.Width = clampInt(s.Width, minWindowWidth, maxWindowSize)
	s.Height = clampInt(s.Height, minWindowHeight, maxWindowSize)
	return s
}

func saveWindowState(path string, s windowState) error {
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), windowStateFile+".*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// nextWindowState decides what to store. While maximised the reported size is
// the screen size, so the last normal size is kept and only the flag changes.
// ok is false when the size is unusable (hidden or not yet laid out window).
func nextWindowState(prev windowState, w, h int, maximised bool) (next windowState, ok bool) {
	if maximised {
		prev.Maximised = true
		return prev, true
	}
	if w < minWindowWidth || h < minWindowHeight {
		return prev, false
	}
	return windowState{Width: w, Height: h}, true
}

// windowMaximised is fed by the maximise/unmaximise events: IsMaximised() asks
// GTK at call time, which is not reliable while the compositor is mid-transition.
var (
	windowMaximised atomic.Bool
	saveTimerMu     sync.Mutex
	saveTimer       *time.Timer
)

// trackMainWindowState persists the state on every change so that SIGINT,
// logout or a crash cannot lose it.
func trackMainWindowState(w *wails.WebviewWindow) {
	w.OnWindowEvent(events.Common.WindowMaximise, func(_ *wails.WindowEvent) {
		windowMaximised.Store(true)
		scheduleWindowStateSave()
	})
	w.OnWindowEvent(events.Common.WindowUnMaximise, func(_ *wails.WindowEvent) {
		windowMaximised.Store(false)
		scheduleWindowStateSave()
	})
	w.OnWindowEvent(events.Common.WindowDidResize, func(_ *wails.WindowEvent) {
		scheduleWindowStateSave()
	})
}

func scheduleWindowStateSave() {
	saveTimerMu.Lock()
	defer saveTimerMu.Unlock()
	if saveTimer != nil {
		saveTimer.Stop()
	}
	saveTimer = time.AfterFunc(500*time.Millisecond, persistMainWindowState)
}

func persistMainWindowState() {
	if mainWindow == nil || !mainWindow.IsVisible() {
		return
	}
	path, err := windowStatePath()
	if err != nil {
		log.Printf("window state: %v", err)
		return
	}
	w, h := mainWindow.Size()
	state, ok := nextWindowState(loadWindowState(path), w, h, windowMaximised.Load())
	if !ok {
		return
	}
	if err := saveWindowState(path, state); err != nil {
		log.Printf("window state: %v", err)
	}
}

func clampInt(v, lo, hi int) int {
	return min(max(v, lo), hi)
}
