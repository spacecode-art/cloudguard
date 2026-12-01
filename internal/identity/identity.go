// Package identity reports which AWS principal and account CloudGuard is
// running as, so an operator can confirm the target account before anything
// is scanned or changed.
package identity

import (
	"context"
	"errors"
	"fmt"
	"regexp"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sts"
)

// STSAPI is the one STS call this package needs. *sts.Client satisfies it;
// tests pass a fake.
type STSAPI interface {
	GetCallerIdentity(ctx context.Context, params *sts.GetCallerIdentityInput, optFns ...func(*sts.Options)) (*sts.GetCallerIdentityOutput, error)
}

// Identity is the principal behind the current credentials.
type Identity struct {
	AccountID string
	ARN       string
	UserID    string
}

// accountIDPattern matches the account_id pattern in the inventory schema.
var accountIDPattern = regexp.MustCompile(`^[0-9]{12}$`)

// Resolve calls STS GetCallerIdentity. The call needs no IAM permission, so it
// fails only when credentials are missing, expired or invalid.
func Resolve(ctx context.Context, client STSAPI) (Identity, error) {
	out, err := client.GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
	if err != nil {
		return Identity{}, fmt.Errorf("get caller identity: %w", err)
	}

	id := Identity{
		AccountID: aws.ToString(out.Account),
		ARN:       aws.ToString(out.Arn),
		UserID:    aws.ToString(out.UserId),
	}
	// Every inventory carries this account ID and the schema accepts only 12
	// digits. Reject a bad value here rather than when the inventory is written.
	if !accountIDPattern.MatchString(id.AccountID) {
		return Identity{}, fmt.Errorf("get caller identity: unexpected account ID %q", id.AccountID)
	}
	if id.ARN == "" {
		return Identity{}, errors.New("get caller identity: response has no ARN")
	}
	return id, nil
}
