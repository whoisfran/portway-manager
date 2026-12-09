package infrastructure

import (
	"os"
	"path/filepath"
	"testing"

	"portway-manager/models"
)

func TestProfileStoreLoadsOldFileWithoutNewFields(t *testing.T) {
	path := filepath.Join(t.TempDir(), "favorites.json")
	old := `[{"id":"a","label":"Old","type":"ssm","group":"G","localPort":5432,"remotePort":5432,"instanceId":"i-1"}]`
	if err := os.WriteFile(path, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}

	store := &jsonProfileStore{path: path}
	profiles, err := store.load()
	if err != nil {
		t.Fatalf("load() error = %v", err)
	}
	if len(profiles) != 1 {
		t.Fatalf("len = %d, want 1", len(profiles))
	}
	got := profiles[0]
	if got.Environment != "" || got.Comments != "" {
		t.Errorf("environment=%q comments=%q, want both empty", got.Environment, got.Comments)
	}
	if got.Label != "Old" || got.Type != models.FavoriteTypeSSM {
		t.Errorf("unexpected profile %+v", got)
	}
}
