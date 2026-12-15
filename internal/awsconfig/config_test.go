package awsconfig

import (
	"errors"
	"path/filepath"
	"testing"
)

// isolate hides the developer's real AWS setup from the test. The config file
// paths point at files that do not exist, and every variable that selects a
// profile or region is cleared. t.Setenv restores the originals afterwards.
func isolate(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("AWS_CONFIG_FILE", filepath.Join(dir, "config"))
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", filepath.Join(dir, "credentials"))
	for _, key := range []string{"AWS_PROFILE", "AWS_DEFAULT_PROFILE", "AWS_REGION", "AWS_DEFAULT_REGION", "AWS_MAX_ATTEMPTS", "AWS_RETRY_MODE"} {
		t.Setenv(key, "")
	}
}

func TestLoadReadsRegionFromEnvironment(t *testing.T) {
	isolate(t)
	t.Setenv("AWS_REGION", "eu-west-1")

	cfg, err := Load(t.Context())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Region != "eu-west-1" {
		t.Errorf("region = %q, want %q", cfg.Region, "eu-west-1")
	}
}

func TestLoadRequiresRegion(t *testing.T) {
	isolate(t)

	if _, err := Load(t.Context()); !errors.Is(err, ErrInvalid) {
		t.Errorf("expected ErrInvalid, got %v", err)
	}
}

func TestLoadRejectsUnknownProfile(t *testing.T) {
	isolate(t)
	// Region is set, so the only possible failure is the missing profile.
	t.Setenv("AWS_REGION", "eu-west-1")
	t.Setenv("AWS_PROFILE", "cloudguard-does-not-exist")

	if _, err := Load(t.Context()); !errors.Is(err, ErrInvalid) {
		t.Errorf("expected ErrInvalid, got %v", err)
	}
}

func TestLoadRaisesDefaultRetryAttempts(t *testing.T) {
	isolate(t)
	t.Setenv("AWS_REGION", "eu-west-1")

	cfg, err := Load(t.Context())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.RetryMaxAttempts != defaultMaxAttempts {
		t.Errorf("RetryMaxAttempts = %d, want %d", cfg.RetryMaxAttempts, defaultMaxAttempts)
	}
}

func TestLoadHonoursMaxAttemptsFromEnvironment(t *testing.T) {
	isolate(t)
	t.Setenv("AWS_REGION", "eu-west-1")
	t.Setenv("AWS_MAX_ATTEMPTS", "2")

	cfg, err := Load(t.Context())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.RetryMaxAttempts != 2 {
		t.Errorf("RetryMaxAttempts = %d, want 2 from the environment", cfg.RetryMaxAttempts)
	}
}
