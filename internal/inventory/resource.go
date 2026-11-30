// Package inventory defines the normalized resource model that the Go scanner
// produces. Its JSON form is governed by schemas/inventory.schema.json.
package inventory

import (
	"encoding/json"
	"fmt"
	"io"
)

// SchemaVersion must match the "schema_version" const in the JSON Schema.
const SchemaVersion = "1.0"

// ProviderAWS is the only provider in the initial release.
const ProviderAWS = "aws"

// ResourceType values match the resource_type enum in the schema.
type ResourceType string

const (
	TypeS3Bucket      ResourceType = "aws_s3_bucket"
	TypeSecurityGroup ResourceType = "aws_security_group"
	TypeEBSVolume     ResourceType = "aws_ebs_volume"
	TypeIAMRole       ResourceType = "aws_iam_role"
	TypeIAMPolicy     ResourceType = "aws_iam_policy"
	TypeCloudTrail    ResourceType = "aws_cloudtrail"
)

// Status says whether discovery finished. A partial scan must never be
// presented as complete.
type Status string

const (
	StatusComplete Status = "complete"
	StatusPartial  Status = "partial"
)

// Resource is one discovered cloud resource in normalized form.
type Resource struct {
	ResourceID      string         `json:"resource_id"`
	Provider        string         `json:"provider"`
	AccountID       string         `json:"account_id"`
	Region          string         `json:"region"`
	ResourceType    ResourceType   `json:"resource_type"`
	Attributes      map[string]any `json:"attributes"`
	ObservedAt      UTCTime        `json:"observed_at"`
	DiscoveryStatus Status         `json:"discovery_status"`
}

// Inventory is a snapshot of discovered resources for one account.
type Inventory struct {
	SchemaVersion string     `json:"schema_version"`
	GeneratedAt   UTCTime    `json:"generated_at"`
	Provider      string     `json:"provider"`
	AccountID     string     `json:"account_id"`
	ScanStatus    Status     `json:"scan_status"`
	Resources     []Resource `json:"resources"`
}

// New returns an empty, complete inventory for the given account.
func New(accountID string, generatedAt UTCTime) *Inventory {
	return &Inventory{
		SchemaVersion: SchemaVersion,
		GeneratedAt:   generatedAt,
		Provider:      ProviderAWS,
		AccountID:     accountID,
		ScanStatus:    StatusComplete,
		Resources:     []Resource{},
	}
}

// MarshalJSON turns a nil attributes map into {}, because the schema requires
// an object and Go would otherwise write null.
func (r Resource) MarshalJSON() ([]byte, error) {
	// "alias" has the same fields but none of the methods, which avoids
	// calling this function again forever.
	type alias Resource
	if r.Attributes == nil {
		r.Attributes = map[string]any{}
	}
	return json.Marshal(alias(r))
}

// MarshalJSON turns a nil resources slice into [], because the schema requires
// an array and Go would otherwise write null.
func (i Inventory) MarshalJSON() ([]byte, error) {
	type alias Inventory
	if i.Resources == nil {
		i.Resources = []Resource{}
	}
	return json.Marshal(alias(i))
}

// Decode reads an inventory and rejects unknown fields, mirroring the schema's
// additionalProperties: false. It does NOT replace schema validation: missing
// fields, bad patterns and bad enum values still pass here.
func Decode(r io.Reader) (*Inventory, error) {
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()

	var inv Inventory
	if err := dec.Decode(&inv); err != nil {
		return nil, fmt.Errorf("decode inventory: %w", err)
	}
	return &inv, nil
}
