package infrastructure

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"portway-manager/internal/domain"
	"portway-manager/models"
)

const (
	// MaxLogReadEntries is how many entries Read returns at most.
	MaxLogReadEntries = 5000
	// Half of the 10 MB cap per connection: the current file plus one rotated file.
	maxLogFileBytes = 5 << 20
)

type jsonlLogStore struct {
	mu       sync.Mutex
	dir      string
	maxBytes int64
	lastAt   int64
}

func NewJSONLLogStore() (domain.TunnelLogStore, error) {
	appDir, err := AppConfigDir()
	if err != nil {
		return nil, err
	}
	return &jsonlLogStore{dir: filepath.Join(appDir, "logs"), maxBytes: maxLogFileBytes}, nil
}

// paths returns the current and the rotated file. IDs come from the frontend,
// so anything that is not a plain file name is rejected.
func (s *jsonlLogStore) paths(favoriteID string) (current, rotated string, err error) {
	if favoriteID == "" || favoriteID == "." || favoriteID == ".." ||
		strings.ContainsAny(favoriteID, `/\`) || filepath.Base(favoriteID) != favoriteID {
		return "", "", fmt.Errorf("identificador de conexion invalido: %q", favoriteID)
	}
	base := filepath.Join(s.dir, favoriteID)
	return base + ".jsonl", base + ".1.jsonl", nil
}

func (s *jsonlLogStore) Append(favoriteID, source, line string) (models.LogEntry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.lastAt = max(time.Now().UnixMicro(), s.lastAt+1)
	entry := models.LogEntry{At: s.lastAt, Source: source, Line: line}

	current, rotated, err := s.paths(favoriteID)
	if err != nil {
		return entry, err
	}
	data, err := json.Marshal(entry)
	if err != nil {
		return entry, err
	}
	data = append(data, '\n')

	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return entry, err
	}
	if info, err := os.Stat(current); err == nil && info.Size()+int64(len(data)) > s.maxBytes {
		if err := os.Rename(current, rotated); err != nil {
			return entry, err
		}
	}
	return entry, appendLine(current, data)
}

func appendLine(path string, data []byte) (err error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, file.Close()) }()

	info, err := file.Stat()
	if err != nil {
		return err
	}
	if size := info.Size(); size > 0 {
		last := make([]byte, 1)
		if _, err := file.ReadAt(last, size-1); err != nil {
			return err
		}
		// A process that died mid-write left a broken line; do not glue the new one to it.
		if last[0] != '\n' {
			data = append([]byte{'\n'}, data...)
		}
	}
	_, err = file.Write(data)
	return err
}

func (s *jsonlLogStore) Read(favoriteID string) ([]models.LogEntry, error) {
	files, err := s.readFiles(favoriteID)
	if err != nil {
		return nil, err
	}

	entries := []models.LogEntry{}
	for _, data := range files {
		lines := bytes.Split(data, []byte{'\n'})
		for i := len(lines) - 1; i >= 0 && len(entries) < MaxLogReadEntries; i-- {
			var entry models.LogEntry
			if json.Unmarshal(lines[i], &entry) == nil {
				entries = append(entries, entry)
			}
		}
	}
	slices.Reverse(entries)
	return entries, nil
}

// readFiles returns the content of the existing files, newest first.
func (s *jsonlLogStore) readFiles(favoriteID string) ([][]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	current, rotated, err := s.paths(favoriteID)
	if err != nil {
		return nil, err
	}

	var files [][]byte
	for _, path := range []string{current, rotated} {
		data, err := os.ReadFile(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		files = append(files, data)
	}
	return files, nil
}

func (s *jsonlLogStore) Clear(favoriteID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	current, rotated, err := s.paths(favoriteID)
	if err != nil {
		return err
	}

	var errs []error
	for _, path := range []string{current, rotated} {
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
