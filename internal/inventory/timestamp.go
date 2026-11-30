package inventory

import (
	"encoding/json"
	"fmt"
	"time"
)

// UTCTime is a time.Time that always serializes as UTC with a "Z" suffix,
// which is what schemas/inventory.schema.json requires.
type UTCTime struct {
	time.Time
}

// MarshalJSON writes the time in UTC regardless of the zone it was built in.
func (t UTCTime) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.UTC().Format(time.RFC3339Nano))
}

// UnmarshalJSON parses an RFC 3339 timestamp and stores it in UTC.
func (t *UTCTime) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("timestamp must be a JSON string: %w", err)
	}
	parsed, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return fmt.Errorf("invalid timestamp %q: %w", s, err)
	}
	t.Time = parsed.UTC()
	return nil
}
