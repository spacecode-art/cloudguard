package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/spacecode-art/cloudguard/internal/awsconfig"
	"github.com/spacecode-art/cloudguard/internal/identity"
)

func runWhoami(t *testing.T, lookup identityLookup) (string, error) {
	t.Helper()
	var out bytes.Buffer
	cmd := newWhoamiCmd(lookup)
	cmd.SetOut(&out)
	cmd.SetErr(io.Discard)
	// An empty slice, not nil: with nil, cobra falls back to os.Args, which
	// holds the go test flags.
	cmd.SetArgs([]string{})
	err := cmd.Execute()
	return out.String(), err
}

func TestWhoamiPrintsIdentity(t *testing.T) {
	lookup := func(context.Context) (identity.Identity, error) {
		return identity.Identity{
			AccountID: "123456789012",
			ARN:       "arn:aws:sts::123456789012:assumed-role/ReadOnly/alice",
			UserID:    "AROAEXAMPLEID:alice",
		}, nil
	}

	out, err := runWhoami(t, lookup)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, want := range []string{
		"account: 123456789012",
		"arn:     arn:aws:sts::123456789012:assumed-role/ReadOnly/alice",
		"user id: AROAEXAMPLEID:alice",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
}

func TestWhoamiConfigErrorIsUsageError(t *testing.T) {
	lookup := func(context.Context) (identity.Identity, error) {
		return identity.Identity{}, fmt.Errorf("%w: no region set", awsconfig.ErrInvalid)
	}

	_, err := runWhoami(t, lookup)

	var exitErr *ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("expected *ExitError, got %v", err)
	}
	if exitErr.Code != ExitUsage {
		t.Errorf("exit code = %d, want %d", exitErr.Code, ExitUsage)
	}
}

func TestWhoamiAWSFailureIsOperationalError(t *testing.T) {
	stsErr := errors.New("token expired")
	lookup := func(context.Context) (identity.Identity, error) {
		return identity.Identity{}, stsErr
	}

	_, err := runWhoami(t, lookup)

	if !errors.Is(err, stsErr) {
		t.Fatalf("expected the lookup error, got %v", err)
	}
	// No ExitError means Execute falls back to ExitOperationalFailure.
	var exitErr *ExitError
	if errors.As(err, &exitErr) {
		t.Errorf("expected a plain error, got exit code %d", exitErr.Code)
	}
}
