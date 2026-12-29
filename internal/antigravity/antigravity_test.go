package antigravity_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ushineko/hayami/internal/antigravity"
)

// Invented fixture matching `agy usage --json`'s shape; no real usage figures.
const sampleReply = `{
  "conversation_id": "conv-should-be-dropped",
  "status": "SUCCESS",
  "duration_seconds": 2.1,
  "num_turns": 0,
  "response": "plain text that should be dropped",
  "usage": {"input_tokens": 0, "output_tokens": 0, "total_tokens": 0},
  "command": {
    "name": "usage",
    "data": {
      "description": "prose description that should be dropped",
      "groups": [
        {
          "name": "Gemini Models",
          "description": "model list description",
          "buckets": [
            {
              "id": "gemini-weekly",
              "name": "Weekly Limit Remaining",
              "description": "bucket description",
              "window": "weekly",
              "remaining_fraction": 0.75,
              "reset_time": "2030-01-08T12:00:00Z"
            },
            {
              "id": "gemini-5h",
              "name": "Five Hour Limit Remaining",
              "window": "5h",
              "remaining_fraction": 0.60,
              "reset_time": "2030-01-01T15:30:00Z"
            }
          ]
        },
        {
          "name": "Claude and GPT models",
          "buckets": [
            {
              "id": "3p-weekly",
              "window": "weekly",
              "remaining_fraction": 1
            },
            {
              "id": "3p-5h",
              "window": "5h",
              "remaining_fraction": 0.85,
              "reset_time": "2030-01-01T17:00:00Z"
            }
          ]
        }
      ]
    }
  }
}`

func TestNormaliseExtractsGroupsAndStripsExtraFields(t *testing.T) {
	got, err := antigravity.Normalise(json.RawMessage(sampleReply))
	require.NoError(t, err)

	text := string(got)
	for _, secret := range []string{"conv-should-be-dropped", "plain text that should be dropped", "prose description", "model list description", "bucket description", "input_tokens"} {
		assert.NotContains(t, text, secret, "normalised cache entry should drop %q", secret)
	}

	var parsed struct {
		Provider string `json:"provider"`
		Groups   []struct {
			ID      string `json:"id"`
			Name    string `json:"name"`
			Buckets []struct {
				Window      string  `json:"window"`
				Utilization float64 `json:"utilization"`
				ResetsAt    string  `json:"resets_at"`
			} `json:"buckets"`
		} `json:"groups"`
	}
	require.NoError(t, json.Unmarshal(got, &parsed))
	assert.Equal(t, "antigravity", parsed.Provider)
	require.Len(t, parsed.Groups, 2)

	assert.Equal(t, "gemini", parsed.Groups[0].ID)
	assert.Equal(t, "Gemini Models", parsed.Groups[0].Name)
	require.Len(t, parsed.Groups[0].Buckets, 2)
	assert.Equal(t, "weekly", parsed.Groups[0].Buckets[0].Window)
	assert.InDelta(t, 25.0, parsed.Groups[0].Buckets[0].Utilization, 1e-6)
	assert.Equal(t, "2030-01-08T12:00:00Z", parsed.Groups[0].Buckets[0].ResetsAt)
	assert.Equal(t, "5h", parsed.Groups[0].Buckets[1].Window)
	assert.InDelta(t, 40.0, parsed.Groups[0].Buckets[1].Utilization, 1e-6)

	assert.Equal(t, "3p", parsed.Groups[1].ID)
	require.Len(t, parsed.Groups[1].Buckets, 2)
	assert.InDelta(t, 0.0, parsed.Groups[1].Buckets[0].Utilization, 1e-6)
	assert.Empty(t, parsed.Groups[1].Buckets[0].ResetsAt)
	assert.InDelta(t, 15.0, parsed.Groups[1].Buckets[1].Utilization, 1e-6)
}

func TestNormaliseClampsAndSanitisesUntrustedFields(t *testing.T) {
	raw := `{
	  "status": "SUCCESS",
	  "command": {
	    "data": {
	      "groups": [
	        {
	          "name": "Alpha\u001b[31m Models",
	          "buckets": [
	            {"id": "nohyphen", "window": "5h", "remaining_fraction": -0.5},
	            {"id": "nohyphen", "window": "weekly", "remaining_fraction": 1.5},
	            {"id": "nohyphen", "window": "ignored", "remaining_fraction": null}
	          ]
	        },
	        {
	          "name": "Alpha Other",
	          "buckets": [
	            {"window": "5h", "remaining_fraction": 0.5}
	          ]
	        }
	      ]
	    }
	  }
	}`
	got, err := antigravity.Normalise(json.RawMessage(raw))
	require.NoError(t, err)
	assert.NotContains(t, string(got), "\x1b")

	var parsed struct {
		Groups []struct {
			ID      string `json:"id"`
			Buckets []struct {
				Window      string  `json:"window"`
				Utilization float64 `json:"utilization"`
			} `json:"buckets"`
		} `json:"groups"`
	}
	require.NoError(t, json.Unmarshal(got, &parsed))
	require.Len(t, parsed.Groups, 2)
	assert.Equal(t, "alpha31m", parsed.Groups[0].ID)
	require.Len(t, parsed.Groups[0].Buckets, 2)
	assert.InDelta(t, 100.0, parsed.Groups[0].Buckets[0].Utilization, 1e-6)
	assert.InDelta(t, 0.0, parsed.Groups[0].Buckets[1].Utilization, 1e-6)
	assert.Equal(t, "alpha", parsed.Groups[1].ID)
}

func TestNormaliseRejectsInvalidReplies(t *testing.T) {
	for name, body := range map[string]string{
		"not json":       `not json`,
		"error status":   `{"status":"ERROR","command":{"data":{"groups":[{"name":"G","buckets":[{"id":"g-5h","window":"5h","remaining_fraction":0.5}]}]}}}`,
		"no command":     `{"status":"SUCCESS"}`,
		"empty groups":   `{"status":"SUCCESS","command":{"data":{"groups":[]}}}`,
		"empty buckets":  `{"status":"SUCCESS","command":{"data":{"groups":[{"name":"G","buckets":[]}]}}}`,
		"no window name": `{"status":"SUCCESS","command":{"data":{"groups":[{"name":"G","buckets":[{"id":"g-5h","window":"","remaining_fraction":0.5}]}]}}}`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := antigravity.Normalise(json.RawMessage(body))
			assert.Error(t, err)
		})
	}
}

func TestUsageReturnsErrNotInstalledWhenAgyIsMissing(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	_, err := antigravity.Usage(t.Context())
	assert.ErrorIs(t, err, antigravity.ErrNotInstalled)
}

func TestUsageRunsAgyAndBoundsOutputAndDiscardsStderr(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell stub")
	}

	writeStub := func(t *testing.T, script string) {
		t.Helper()
		bin := t.TempDir()
		p := filepath.Join(bin, "agy")
		require.NoError(t, os.WriteFile(p, []byte("#!/bin/sh\n"+script+"\n"), 0o700)) //nolint:gosec // test stub on temp PATH
		t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	}

	t.Run("success discards stderr", func(t *testing.T) {
		writeStub(t, `echo "secret stderr" >&2; printf '%s\n' '{"status":"SUCCESS"}'`)
		got, err := antigravity.Usage(t.Context())
		require.NoError(t, err)
		assert.Equal(t, `{"status":"SUCCESS"}`, string(got))
	})

	t.Run("nonzero exit does not leak stderr", func(t *testing.T) {
		writeStub(t, `echo "SUPER_SECRET_TOKEN" >&2; exit 2`)
		_, err := antigravity.Usage(t.Context())
		require.Error(t, err)
		assert.NotContains(t, err.Error(), "SUPER_SECRET_TOKEN")
	})

	t.Run("oversized stdout is refused", func(t *testing.T) {
		big := filepath.Join(t.TempDir(), "big.json")
		require.NoError(t, os.WriteFile(big, bytes.Repeat([]byte("a"), 2<<20), 0o600))
		writeStub(t, `cat "`+strings.ReplaceAll(big, `"`, `\"`)+`"`)
		start := time.Now()
		_, err := antigravity.Usage(t.Context())
		require.Error(t, err)
		assert.Contains(t, err.Error(), "size limit")
		assert.Less(t, time.Since(start), 5*time.Second, "oversized stdout must not deadlock until Timeout")
	})

	t.Run("descendant holding stdout or stderr does not hang", func(t *testing.T) {
		writeStub(t, `(sleep 30) & printf '%s\n' '{"status":"SUCCESS"}'`)
		start := time.Now()
		got, err := antigravity.Usage(t.Context())
		assert.Less(t, time.Since(start), 6*time.Second, "WaitDelay must bound a surviving descendant")
		if err == nil {
			assert.Equal(t, `{"status":"SUCCESS"}`, string(got))
		}
	})
}

func TestNormaliseHandlesCollidingIDsAndBadSlugsAndHugeErrorLiterals(t *testing.T) {
	raw := `{
	  "status": "SUCCESS",
	  "command": {
	    "data": {
	      "groups": [
	        {"name": "foo", "buckets": [{"id": "foo-5h", "window": "5h", "remaining_fraction": 0.5}]},
	        {"name": "foo", "buckets": [{"id": "foo-5h", "window": "5h", "remaining_fraction": 0.5}]},
	        {"name": "foo-2", "buckets": [{"id": "foo-2-5h", "window": "5h", "remaining_fraction": 0.5}]},
	        {"name": "--- Foo", "buckets": [{"window": "5h", "remaining_fraction": 0.5}]}
	      ]
	    }
	  }
	}`
	got, err := antigravity.Normalise(json.RawMessage(raw))
	require.NoError(t, err)

	var parsed struct {
		Groups []struct {
			ID string `json:"id"`
		} `json:"groups"`
	}
	require.NoError(t, json.Unmarshal(got, &parsed))
	require.Len(t, parsed.Groups, 4)
	seen := map[string]bool{}
	for _, g := range parsed.Groups {
		assert.NotEmpty(t, g.ID)
		assert.LessOrEqual(t, len(g.ID), 24)
		assert.False(t, seen[g.ID], "duplicate group ID %q", g.ID)
		seen[g.ID] = true
	}
	assert.Equal(t, "group", parsed.Groups[3].ID, "punctuation-only prefix falls back to group")

	huge := `{"command":{"data":{"groups":[{"buckets":[{"remaining_fraction":` + strings.Repeat("9", 5000) + `}]}]}}}`
	_, err = antigravity.Normalise(json.RawMessage(huge))
	require.Error(t, err)
	assert.Less(t, len(err.Error()), 128, "unmarshal errors must not echo huge literals")
}
