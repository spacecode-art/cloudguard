package cli

import (
	"context"
	"errors"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/service/sts"
	"github.com/spf13/cobra"

	"github.com/spacecode-art/cloudguard/internal/awsconfig"
	"github.com/spacecode-art/cloudguard/internal/identity"
)

// identityLookup returns the AWS identity CloudGuard would act as. Tests pass
// a fake so they never need credentials.
type identityLookup func(context.Context) (identity.Identity, error)

func newWhoamiCmd(lookup identityLookup) *cobra.Command {
	return &cobra.Command{
		Use:   "whoami",
		Short: "Show the AWS account and principal CloudGuard would use",
		Args:  noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			id, err := lookup(cmd.Context())
			if err != nil {
				if errors.Is(err, awsconfig.ErrInvalid) {
					return &ExitError{Code: ExitUsage, Err: err}
				}
				return err
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(),
				"account: %s\narn:     %s\nuser id: %s\n",
				id.AccountID, id.ARN, id.UserID,
			)
			return err
		},
	}
}

// awsIdentity is the production lookup: standard SDK configuration, then STS.
func awsIdentity(ctx context.Context) (identity.Identity, error) {
	cfg, err := awsconfig.Load(ctx)
	if err != nil {
		return identity.Identity{}, err
	}
	return identity.Resolve(ctx, sts.NewFromConfig(cfg))
}
