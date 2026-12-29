package panel_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ushineko/hayami/internal/config"
	"github.com/ushineko/hayami/internal/panel"
	"github.com/ushineko/hayami/internal/testenv"
	"github.com/ushineko/hayami/internal/view"
)

// Invented `agy usage --json` reply with both quota groups.
const fakeAgyJSON = `{"status":"SUCCESS","num_turns":0,"command":{"name":"usage","data":{"groups":[{"name":"Gemini Models","buckets":[{"id":"gemini-weekly","window":"weekly","remaining_fraction":0.75,"reset_time":"2030-01-08T12:00:00Z"},{"id":"gemini-5h","window":"5h","remaining_fraction":0.60,"reset_time":"2030-01-01T15:30:00Z"}]},{"name":"Claude and GPT models","buckets":[{"id":"3p-weekly","window":"weekly","remaining_fraction":1},{"id":"3p-5h","window":"5h","remaining_fraction":0.85,"reset_time":"2030-01-01T17:00:00Z"}]}]}}}`

// Spec 126: with `agy` on PATH and an empty cache, hayami fetches once behind
// the shared cache gate, shows `AG gemini` by default, hides `AG 3p` until
// enabled in UsageSettings, and serves both accounts + scoped breakdowns from
// the single cache file without re-running `agy`.
func TestAntigravityFetchesOnceAndGatesThirdPartyBySetting(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell stub")
	}

	root := t.TempDir()
	testenv.Cache(t, filepath.Join(root, "cache"))
	testenv.Home(t, filepath.Join(root, "home"))
	t.Setenv("CLAUDE_USAGE_PROFILE_ROOT", filepath.Join(root, "profiles"))

	countFile := filepath.Join(root, "calls.log")
	bin := filepath.Join(root, "bin")
	require.NoError(t, os.MkdirAll(bin, 0o700))
	script := "#!/bin/sh\necho x >> " + countFile + "\nprintf '%s\\n' '" + fakeAgyJSON + "'\n"
	require.NoError(t, os.WriteFile(filepath.Join(bin, "agy"), []byte(script), 0o700)) //nolint:gosec // test stub on temp PATH
	t.Setenv("PATH", bin)

	u := panel.NewUsage()

	// Default settings: AG gemini shown, AG 3p hidden.
	drawn, err := u.Poll(t.Context())
	require.NoError(t, err)
	require.True(t, drawn)

	sec := u.Section()
	require.Len(t, sec.Meters, 1, "AG 3p must be hidden by default")
	assert.Equal(t, "AG gemini", sec.Meters[0].Label)
	assert.Equal(t, "5h", sec.Meters[0].Window)
	assert.InDelta(t, 0.40, sec.Meters[0].Fraction, 1e-6)

	// Breakdown for AG gemini contains only Gemini's two limits.
	raw, err := u.ReadDetail(t.Context(), "AG gemini")
	require.NoError(t, err)
	require.NotNil(t, raw.Account)
	require.Len(t, raw.Account.Limits, 2)
	assert.Equal(t, "5h", raw.Account.Limits[0].Name)
	assert.InDelta(t, 0.40, raw.Account.Limits[0].Fraction, 1e-6)
	assert.Equal(t, "7d", raw.Account.Limits[1].Name)
	assert.InDelta(t, 0.25, raw.Account.Limits[1].Fraction, 1e-6)

	// Enable AG 3p: both accounts appear from the existing cache without a
	// second invocation of `agy`.
	u.SetDevelopment(config.UsageSettings{AntigravityThirdParty: true})
	drawn, err = u.Poll(t.Context())
	require.NoError(t, err)
	require.True(t, drawn)

	sec = u.Section()
	require.Len(t, sec.Meters, 2)
	assert.Equal(t, "AG gemini", sec.Meters[0].Label)
	assert.Equal(t, "AG 3p", sec.Meters[1].Label)
	assert.Equal(t, "5h", sec.Meters[1].Window)
	assert.InDelta(t, 0.15, sec.Meters[1].Fraction, 1e-6)

	// Breakdown for AG 3p contains only the 3p limits.
	raw3p, err := u.ReadDetail(t.Context(), "AG 3p")
	require.NoError(t, err)
	require.NotNil(t, raw3p.Account)
	require.Len(t, raw3p.Account.Limits, 2)
	assert.InDelta(t, 0.15, raw3p.Account.Limits[0].Fraction, 1e-6)
	assert.InDelta(t, 0.0, raw3p.Account.Limits[1].Fraction, 1e-6)

	// Verify `agy` was invoked exactly once across both polls.
	calls, err := os.ReadFile(countFile)
	require.NoError(t, err)
	assert.Equal(t, 1, len(strings.Fields(string(calls))), "single cache file must share one agy fetch per TTL")

	// Turning AG 3p back off hides it again immediately.
	u.SetDevelopment(config.UsageSettings{AntigravityThirdParty: false})
	drawn, err = u.Poll(t.Context())
	require.NoError(t, err)
	require.True(t, drawn)
	require.Len(t, u.Section().Meters, 1)
	assert.Equal(t, "AG gemini", u.Section().Meters[0].Label)

	// Details lists only visible accounts.
	var detailIDs []string
	for _, d := range u.Details() {
		detailIDs = append(detailIDs, d.ID)
	}
	assert.Contains(t, detailIDs, view.DetailAccounts)
	assert.Contains(t, detailIDs, "AG gemini")
	assert.NotContains(t, detailIDs, "AG 3p")
}
