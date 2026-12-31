package infrastructure

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"portway-manager/models"
)

func newTestLogStore(t *testing.T) *jsonlLogStore {
	t.Helper()
	return &jsonlLogStore{dir: filepath.Join(t.TempDir(), "logs"), maxBytes: maxLogFileBytes}
}

func appendLogs(t *testing.T, store *jsonlLogStore, lines ...string) {
	t.Helper()
	for _, line := range lines {
		if _, err := store.Append("fav", models.LogSourceStdout, line); err != nil {
			t.Fatalf("Append: %v", err)
		}
	}
}

func readLines(t *testing.T, store *jsonlLogStore) []string {
	t.Helper()
	entries, err := store.Read("fav")
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	lines := make([]string, len(entries))
	for i, entry := range entries {
		lines[i] = entry.Line
		if i > 0 && entry.At <= entries[i-1].At {
			t.Fatalf("At is not strictly increasing at %d", i)
		}
	}
	return lines
}

func TestLogStoreAppendsInOrder(t *testing.T) {
	store := newTestLogStore(t)

	entries, err := store.Read("fav")
	if err != nil || entries == nil || len(entries) != 0 {
		t.Fatalf("Read() without files = %v, %v; want empty non-nil slice", entries, err)
	}

	appendLogs(t, store, "one", "two", strings.Repeat("x", 1<<20))

	got := readLines(t, store)
	if len(got) != 3 || got[0] != "one" || got[1] != "two" || len(got[2]) != 1<<20 {
		t.Fatalf("unexpected lines: %d", len(got))
	}
}

func TestLogStoreSurvivesNewInstance(t *testing.T) {
	store := newTestLogStore(t)
	appendLogs(t, store, "before")

	reopened := &jsonlLogStore{dir: store.dir, maxBytes: store.maxBytes}
	appendLogs(t, reopened, "after")

	if got := readLines(t, reopened); strings.Join(got, ",") != "before,after" {
		t.Fatalf("lines = %v", got)
	}
}

func TestLogStoreRotationKeepsNewestAndBoundsSize(t *testing.T) {
	store := newTestLogStore(t)
	store.maxBytes = 300

	for i := range 50 {
		appendLogs(t, store, strconv.Itoa(i))
	}

	got := readLines(t, store)
	if len(got) == 0 || len(got) >= 50 || got[len(got)-1] != "49" {
		t.Fatalf("lines = %v", got)
	}
	files, err := os.ReadDir(store.dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(files) != 2 {
		t.Fatalf("files = %d, want 2", len(files))
	}
	for _, file := range files {
		info, err := file.Info()
		if err != nil || info.Size() > store.maxBytes {
			t.Fatalf("%s exceeds the cap: %v", file.Name(), err)
		}
	}
}

func TestLogStoreReadIsLimited(t *testing.T) {
	store := newTestLogStore(t)
	for i := range MaxLogReadEntries + 10 {
		appendLogs(t, store, strconv.Itoa(i))
	}

	got := readLines(t, store)
	if len(got) != MaxLogReadEntries || got[0] != "10" {
		t.Fatalf("len = %d, first = %q", len(got), got[0])
	}
}

func TestLogStoreSkipsTruncatedLine(t *testing.T) {
	store := newTestLogStore(t)
	appendLogs(t, store, "ok")

	file, err := os.OpenFile(filepath.Join(store.dir, "fav.jsonl"), os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatalf("OpenFile: %v", err)
	}
	if _, err := file.WriteString(`{"at":1,"sour`); err != nil {
		t.Fatalf("WriteString: %v", err)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	appendLogs(t, store, "next")

	if got := readLines(t, store); strings.Join(got, ",") != "ok,next" {
		t.Fatalf("lines = %v", got)
	}
}

func TestLogStoreRejectsUnsafeIDs(t *testing.T) {
	store := newTestLogStore(t)

	for _, id := range []string{"", ".", "..", "../fav", "a/b", `a\b`, "/etc/passwd"} {
		if _, err := store.Append(id, models.LogSourceStdout, "x"); err == nil {
			t.Errorf("Append(%q) should fail", id)
		}
		if _, err := store.Read(id); err == nil {
			t.Errorf("Read(%q) should fail", id)
		}
		if err := store.Clear(id); err == nil {
			t.Errorf("Clear(%q) should fail", id)
		}
	}
}

func TestLogStoreClear(t *testing.T) {
	store := newTestLogStore(t)
	if err := store.Clear("fav"); err != nil {
		t.Fatalf("Clear() without files: %v", err)
	}

	store.maxBytes = 100
	appendLogs(t, store, "one", "two", "three")
	if err := store.Clear("fav"); err != nil {
		t.Fatalf("Clear: %v", err)
	}

	if got := readLines(t, store); len(got) != 0 {
		t.Fatalf("lines after Clear = %v", got)
	}
}
