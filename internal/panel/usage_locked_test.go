package panel_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ushineko/hayami/internal/claude"
	"github.com/ushineko/hayami/internal/panel"
	"github.com/ushineko/hayami/internal/usage"
)

/*
Spec 124: the file read in place of a locked Keychain (claude.Store.NoRefresh),
the store DefaultStore gives a process started over ssh on a Mac whose Claude
Code login is in the Keychain. It is never refreshed, and a token of its that
the server rejects is not a refused login: Claude Code's login is the
Keychain's, and the shared cache would have every viewer say "needs a login"
for it.
*/
func lockedKeychainFile(t *testing.T, expiresAt time.Time, reply http.HandlerFunc) (claude.Store, *atomic.Int32) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, claude.CredentialsFile)
	creds := fmt.Sprintf(`{"claudeAiOauth":{"accessToken":"not-a-real-access-token",`+
		`"refreshToken":"refresh-%s","expiresAt":%d,"subscriptionType":"max"}}`,
		t.Name(), expiresAt.UnixMilli())
	require.NoError(t, os.WriteFile(path, []byte(creds), 0o600))

	var asked atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		reply(w, r)
	}))
	t.Cleanup(srv.Close)
	to, err := url.Parse(srv.URL)
	require.NoError(t, err)
	panel.SetHTTPClient(t, &http.Client{Transport: redirectTo{to: to}})
	return claude.Store{Name: claude.DefaultProfileName, Path: path, NoRefresh: true}, &asked
}

func unauthorized(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusUnauthorized) }

func TestAFileInPlaceOfALockedKeychainIsNotRefreshed(t *testing.T) {
	store, asked := lockedKeychainFile(t, time.Now().Add(-time.Hour), invalidGrant)
	before, err := os.ReadFile(store.Path)
	require.NoError(t, err)

	_, _, ferr := panel.FetchClaude(t.Context(), store)()

	require.ErrorIs(t, ferr, claude.ErrKeychainLocked)
	assert.NotErrorIs(t, ferr, usage.ErrLoginRefused, "not recorded as a refused login")
	assert.Zero(t, asked.Load(), "no request: a refresh would spend or be refused a token")
	after, err := os.ReadFile(store.Path)
	require.NoError(t, err)
	assert.Equal(t, before, after, "the file is not written")
}

func TestAFileInPlaceOfALockedKeychainWhoseTokenIsRejectedIsNotARefusedLogin(t *testing.T) {
	store, asked := lockedKeychainFile(t, time.Now().Add(time.Hour), unauthorized)

	_, _, ferr := panel.FetchClaude(t.Context(), store)()

	require.ErrorIs(t, ferr, claude.ErrKeychainLocked)
	assert.NotErrorIs(t, ferr, usage.ErrLoginRefused)
	assert.Equal(t, int32(1), asked.Load(), "the usage was asked for, once, and no refresh followed")
}

// The same file with no Keychain item beside it is the store, refreshed and
// refused like any file: the rule above is for the locked Keychain only.
func TestAFileWithNoKeychainBesideItIsStillARefusedLogin(t *testing.T) {
	store, _ := lockedKeychainFile(t, time.Now().Add(time.Hour), unauthorized)
	store.NoRefresh = false

	_, _, ferr := panel.FetchClaude(t.Context(), store)()

	assert.ErrorIs(t, ferr, usage.ErrLoginRefused)
}
