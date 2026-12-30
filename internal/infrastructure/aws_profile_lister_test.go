package infrastructure

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestListProfilesAcceptsEmailLikeNames(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	files := map[string]string{
		"config":      "[profile dev@example.com]\nregion = us-west-1\n\n[sso-session corp]\n\n[profile team/ops+1]\n",
		"credentials": "[ci@example.com]\naws_access_key_id = x\n",
	}
	if err := os.Mkdir(filepath.Join(home, ".aws"), 0o700); err != nil {
		t.Fatal(err)
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(home, ".aws", name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	got, err := NewLocalAWSProfileLister().ListProfiles()
	if err != nil {
		t.Fatalf("ListProfiles() error = %v", err)
	}
	want := []string{"ci@example.com", "dev@example.com", "team/ops+1"}
	if !slices.Equal(got, want) {
		t.Errorf("ListProfiles() = %v, want %v", got, want)
	}
}

func TestDefaultsOnlyPicksExistingProfile(t *testing.T) {
	tests := []struct {
		name, config, env, profile, region string
	}{
		{"no profiles", "", "", "default", ""},
		{"default exists", "[default]\nregion = us-east-1\n[profile a]\n", "", "default", "us-east-1"},
		{"single profile", "[profile dev@example.com]\nregion = us-west-1\n", "", "dev@example.com", "us-west-1"},
		{"several without default", "[profile a]\n[profile b]\n", "", "", ""},
		{"env wins", "[profile a]\n[profile b]\nregion = us-west-2\n", "b", "b", "us-west-2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("USERPROFILE", home)
			t.Setenv("AWS_PROFILE", tt.env)
			for _, key := range []string{"AWS_DEFAULT_PROFILE", "AWS_REGION", "AWS_DEFAULT_REGION"} {
				t.Setenv(key, "")
			}
			if err := os.Mkdir(filepath.Join(home, ".aws"), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(home, ".aws", "config"), []byte(tt.config), 0o600); err != nil {
				t.Fatal(err)
			}

			got := NewLocalAWSProfileLister().Defaults()
			if got.Profile != tt.profile || got.Region != tt.region {
				t.Errorf("Defaults() = %+v, want profile %q region %q", got, tt.profile, tt.region)
			}
		})
	}
}
