package api

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSwitchAwsConfigRegion(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config")
	if err := os.WriteFile(configPath, []byte("[profile first]\nregion = us-east-1\n[profile second]\nregion = ap-northeast-1\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AWS_CONFIG_FILE", configPath)
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", filepath.Join(dir, "credentials"))
	t.Setenv("AWS_EC2_METADATA_DISABLED", "true")
	t.Setenv("AWS_DEFAULT_REGION", "")
	t.Setenv("AWS_PROFILE", "first")
	t.Setenv("AWS_REGION", "")

	store := &Store{}
	for _, tc := range []struct {
		name, profile, region, wantRegion string
	}{
		{"same profile", "first", "", "us-east-1"},
		{"different profile", "second", "", "ap-northeast-1"},
		{"explicit region", "second", "eu-west-1", "eu-west-1"},
		{"clear explicit region", "first", "", "us-east-1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := store.SwitchAwsConfig(tc.profile, tc.region); err != nil {
				t.Fatal(err)
			}
			if store.Region != tc.wantRegion {
				t.Fatalf("SDK region = %q, want %q", store.Region, tc.wantRegion)
			}
			// Child AWS CLI processes inherit this environment. An empty but
			// present AWS_REGION produces https://ecs..amazonaws.com.
			region, present := os.LookupEnv("AWS_REGION")
			if tc.region == "" {
				if present {
					t.Fatalf("AWS_REGION must be absent for profile fallback, got %q", region)
				}
			} else if !present || region != tc.region {
				t.Fatalf("AWS_REGION = %q, want %q", region, tc.region)
			}
			if profile := os.Getenv("AWS_PROFILE"); profile != tc.profile {
				t.Fatalf("AWS_PROFILE = %q, want %q", profile, tc.profile)
			}
		})
	}
}
