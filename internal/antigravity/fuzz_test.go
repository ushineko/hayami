package antigravity_test

import (
	"encoding/json"
	"testing"

	"github.com/ushineko/hayami/internal/antigravity"
)

// FuzzNormalise: `agy usage --json`'s reply, reshaped into what the cache
// holds (spec 074, spec 126).
func FuzzNormalise(f *testing.F) {
	f.Add([]byte(sampleReply))
	f.Add([]byte(`{}`))
	f.Add([]byte(`{"status":"ERROR"}`))
	f.Add([]byte(`{"command":{"data":{"groups":[{"name":"X","buckets":[{"id":"x-5h","window":"5h","remaining_fraction":0.5}]}]}}}`))
	f.Fuzz(func(_ *testing.T, data []byte) {
		_, _ = antigravity.Normalise(json.RawMessage(data))
	})
}
