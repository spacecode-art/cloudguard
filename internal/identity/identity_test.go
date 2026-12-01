package identity

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sts"
)

type fakeSTS struct {
	out *sts.GetCallerIdentityOutput
	err error
}

func (f fakeSTS) GetCallerIdentity(context.Context, *sts.GetCallerIdentityInput, ...func(*sts.Options)) (*sts.GetCallerIdentityOutput, error) {
	return f.out, f.err
}

func validOutput() *sts.GetCallerIdentityOutput {
	return &sts.GetCallerIdentityOutput{
		Account: aws.String("123456789012"),
		Arn:     aws.String("arn:aws:sts::123456789012:assumed-role/ReadOnly/alice"),
		UserId:  aws.String("AROAEXAMPLEID:alice"),
	}
}

func TestResolveReturnsCallerIdentity(t *testing.T) {
	got, err := Resolve(t.Context(), fakeSTS{out: validOutput()})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := Identity{
		AccountID: "123456789012",
		ARN:       "arn:aws:sts::123456789012:assumed-role/ReadOnly/alice",
		UserID:    "AROAEXAMPLEID:alice",
	}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestResolveWrapsSTSError(t *testing.T) {
	stsErr := errors.New("token expired")

	_, err := Resolve(t.Context(), fakeSTS{err: stsErr})
	if !errors.Is(err, stsErr) {
		t.Errorf("expected wrapped STS error, got %v", err)
	}
}

func TestResolveRejectsMalformedResponse(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*sts.GetCallerIdentityOutput)
	}{
		{"missing account", func(o *sts.GetCallerIdentityOutput) { o.Account = nil }},
		{"11-digit account", func(o *sts.GetCallerIdentityOutput) { o.Account = aws.String("12345678901") }},
		{"non-numeric account", func(o *sts.GetCallerIdentityOutput) { o.Account = aws.String("12345678901a") }},
		{"missing ARN", func(o *sts.GetCallerIdentityOutput) { o.Arn = nil }},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out := validOutput()
			tc.mutate(out)

			if _, err := Resolve(t.Context(), fakeSTS{out: out}); err == nil {
				t.Error("expected an error, got nil")
			}
		})
	}
}
