package inventory

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// Go runs tests with the package directory as the working directory.
const schemasDir = "../../schemas"

// validateAgainstSchema checks a JSON document against the shared inventory
// schema, the same file the Python tests use.
func validateAgainstSchema(t *testing.T, doc []byte) error {
	t.Helper()

	schema, err := jsonschema.NewCompiler().
		Compile(filepath.Join(schemasDir, "inventory.schema.json"))
	if err != nil {
		t.Fatalf("schema does not compile: %v", err)
	}
	instance, err := jsonschema.UnmarshalJSON(bytes.NewReader(doc))
	if err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}
	return schema.Validate(instance)
}

func marshal(t *testing.T, inv *Inventory) string {
	t.Helper()
	out, err := json.Marshal(inv)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if err := validateAgainstSchema(t, out); err != nil {
		t.Fatalf("output violates schema: %v\n%s", err, out)
	}
	return string(out)
}

func TestMarshalNormalizesTimesToUTC(t *testing.T) {
	plus3 := time.FixedZone("UTC+3", 3*60*60)
	local := time.Date(2026, 11, 30, 10, 0, 0, 0, plus3) // 07:00 UTC

	inv := New("123456789012", UTCTime{Time: local})
	inv.Resources = []Resource{{
		ResourceID:      "bucket-001",
		Provider:        ProviderAWS,
		AccountID:       "123456789012",
		Region:          "us-east-1",
		ResourceType:    TypeS3Bucket,
		Attributes:      map[string]any{"public_access": true},
		ObservedAt:      UTCTime{Time: local},
		DiscoveryStatus: StatusComplete,
	}}

	out := marshal(t, inv)

	if !strings.Contains(out, "2026-11-30T07:00:00Z") {
		t.Errorf("expected UTC timestamp, got: %s", out)
	}
	if strings.Contains(out, "+03:00") {
		t.Errorf("local offset leaked into output: %s", out)
	}
}

func TestNilCollectionsMarshalAsEmpty(t *testing.T) {
	inv := New("123456789012", UTCTime{Time: time.Date(2026, 11, 30, 7, 0, 0, 0, time.UTC)})
	inv.Resources = nil

	if out := marshal(t, inv); !strings.Contains(out, `"resources":[]`) {
		t.Errorf("nil resources should marshal as [], got: %s", out)
	}

	inv.Resources = []Resource{{
		ResourceID:      "role-001",
		Provider:        ProviderAWS,
		AccountID:       "123456789012",
		Region:          "global",
		ResourceType:    TypeIAMRole,
		Attributes:      nil,
		ObservedAt:      UTCTime{Time: time.Date(2026, 11, 30, 7, 0, 0, 0, time.UTC)},
		DiscoveryStatus: StatusComplete,
	}}

	if out := marshal(t, inv); !strings.Contains(out, `"attributes":{}`) {
		t.Errorf("nil attributes should marshal as {}, got: %s", out)
	}
}

func TestValidFixturesRoundTrip(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join(schemasDir, "fixtures", "valid", "inventory-*.json"))
	if err != nil {
		t.Fatalf("glob: %v", err)
	}
	// Guard against a silent pass: zero fixtures would "succeed" trivially.
	if len(paths) == 0 {
		t.Fatal("no valid inventory fixtures found")
	}

	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read fixture: %v", err)
			}
			inv, err := Decode(bytes.NewReader(data))
			if err != nil {
				t.Fatalf("decode: %v", err)
			}
			if inv.AccountID != "123456789012" {
				t.Errorf("account id = %q", inv.AccountID)
			}
			marshal(t, inv) // re-encoded output must still satisfy the schema
		})
	}
}

func TestDecodeRejectsBadInput(t *testing.T) {
	for _, name := range []string{"inventory-unknown-field.json", "inventory-bad-timestamp.json"} {
		t.Run(name, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join(schemasDir, "fixtures", "invalid", name))
			if err != nil {
				t.Fatalf("read fixture: %v", err)
			}
			if _, err := Decode(bytes.NewReader(data)); err == nil {
				t.Error("expected a decode error, got nil")
			}
		})
	}
}
