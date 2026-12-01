// Package awsconfig loads AWS SDK configuration from the standard sources:
// environment variables, then the shared config and credentials files. It is
// the one place CloudGuard decides how it finds credentials and a region.
package awsconfig

import (
	"context"
	"errors"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
)

// ErrInvalid marks problems the operator fixes in their environment, such as
// an unknown profile or a missing region. The CLI maps it to the usage exit
// code.
var ErrInvalid = errors.New("invalid AWS configuration")

// Load resolves configuration from the same sources as the AWS CLI, so
// AWS_PROFILE and AWS_REGION behave as operators expect. Credentials are not
// fetched here; the SDK resolves them on the first API call.
func Load(ctx context.Context) (aws.Config, error) {
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return aws.Config{}, fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	// The SDK accepts a missing region and fails later, on the first call,
	// with a less obvious error. Every command that calls AWS needs one.
	if cfg.Region == "" {
		return aws.Config{}, fmt.Errorf("%w: no region set (export AWS_REGION or set region in the profile)", ErrInvalid)
	}
	return cfg, nil
}
