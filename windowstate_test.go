package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWindowStateRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), windowStateFile)
	want := windowState{Width: 1500, Height: 900, Maximised: true}
	if err := saveWindowState(path, want); err != nil {
		t.Fatal(err)
	}
	if got := loadWindowState(path); got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestWindowStateFallbackAndClamp(t *testing.T) {
	dir := t.TempDir()
	if got := loadWindowState(filepath.Join(dir, "missing.json")); got != defaultWindowState() {
		t.Fatalf("missing file: got %+v", got)
	}

	bad := filepath.Join(dir, "bad.json")
	os.WriteFile(bad, []byte("{not json"), 0o600)
	if got := loadWindowState(bad); got != defaultWindowState() {
		t.Fatalf("invalid file: got %+v", got)
	}

	extreme := filepath.Join(dir, "extreme.json")
	os.WriteFile(extreme, []byte(`{"width":10,"height":999999}`), 0o600)
	got := loadWindowState(extreme)
	if got.Width != minWindowWidth || got.Height != maxWindowSize {
		t.Fatalf("clamp: got %+v", got)
	}
}

func TestNextWindowState(t *testing.T) {
	prev := windowState{Width: 1100, Height: 700}

	got, ok := nextWindowState(prev, 1920, 1080, true)
	if !ok || got != (windowState{Width: 1100, Height: 700, Maximised: true}) {
		t.Fatalf("maximised: got %+v ok=%v", got, ok)
	}

	got, ok = nextWindowState(windowState{Width: 1100, Height: 700, Maximised: true}, 1300, 850, false)
	if !ok || got != (windowState{Width: 1300, Height: 850}) {
		t.Fatalf("normal: got %+v ok=%v", got, ok)
	}

	if _, ok = nextWindowState(prev, 0, 0, false); ok {
		t.Fatal("zero size must be skipped")
	}
}
