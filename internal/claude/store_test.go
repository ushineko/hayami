package claude_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ushineko/hayami/internal/claude"
	"github.com/ushineko/hayami/internal/testenv"
)

// Every token in these tests is invented and looks it. A real one does not
// belong in a repository, and one that looked real would invite somebody to
// wonder.
const (
	fakeAccess  = "not-a-real-access-token"
	fakeRefresh = "not-a-real-refresh-token"
)

// storeFile writes a credential file in the shape Claude Code writes one,
// including a key this build has never heard of.
func storeFile(t *testing.T, dir, plan string) string {
	t.Helper()
	require.NoError(t, os.MkdirAll(dir, 0o700))
	path := filepath.Join(dir, claude.CredentialsFile)
	body := `{
      "claudeAiOauth": {
        "accessToken": "` + fakeAccess + `",
        "refreshToken": "` + fakeRefresh + `",
        "expiresAt": 4102444800000,
        "scopes": ["user:inference"],
        "subscriptionType": "` + plan + `",
        "rateLimitTier": "default_claude_ai",
        "something_this_build_has_never_heard_of": {"deep": [1, 2]}
      },
      "anotherTopLevelKey": {"kept": true}
    }`
	require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
	return path
}

// profiles points the package at a root of this test's own, so nothing here
// goes near a real credential store.
func profiles(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	t.Setenv(claude.ProfileRootEnv, root)
	t.Setenv(claude.AccountFileEnv, filepath.Join(root, "no-account-record.json"))
	return root
}

func TestStoresAreFoundByTheDirectoryConvention(t *testing.T) {
	root := profiles(t)
	storeFile(t, filepath.Join(root, "work"), "enterprise")
	storeFile(t, filepath.Join(root, "another"), "pro")
	require.NoError(t, os.MkdirAll(filepath.Join(root, "logged-out"), 0o700)) // no file yet

	got, err := claude.Stores()

	require.NoError(t, err)
	names := []string{}
	for _, s := range got {
		names = append(names, s.Name)
	}
	assert.Contains(t, names, "another")
	assert.Contains(t, names, "work")
	assert.NotContains(t, names, "logged-out",
		"a directory the wrapper made before the login that fills it is not an account")
}

func TestAStoreYieldsItsTokensAndItsPlan(t *testing.T) {
	root := profiles(t)
	path := storeFile(t, filepath.Join(root, "work"), "enterprise")

	got, err := claude.Read(claude.Store{Name: "work", Path: path})

	require.NoError(t, err)
	assert.Equal(t, fakeAccess, got.AccessToken)
	assert.Equal(t, fakeRefresh, got.RefreshToken)
	assert.Equal(t, "enterprise", got.Plan)
	assert.Equal(t, "E", got.Badge())
}

// The plan comes from the file rather than the API, so an account whose token
// has expired is still labelled correctly.
func TestTheBadgeComesFromTheFile(t *testing.T) {
	root := profiles(t)
	for plan, badge := range map[string]string{
		"max": "M", "enterprise": "E", "pro": "P", "team": "T", "something_new": "",
	} {
		path := storeFile(t, filepath.Join(root, plan), plan)
		got, err := claude.Read(claude.Store{Name: plan, Path: path})
		require.NoError(t, err)
		assert.Equal(t, badge, got.Badge(), "plan %q", plan)
	}
}

// One unreadable store is one account. A panel that lost its whole usage
// section because one profile had a truncated file would be worse than one
// that lost that profile.
func TestAStoreThatDoesNotParseIsRefused(t *testing.T) {
	root := profiles(t)
	dir := filepath.Join(root, "broken")
	require.NoError(t, os.MkdirAll(dir, 0o700))
	path := filepath.Join(dir, claude.CredentialsFile)
	require.NoError(t, os.WriteFile(path, []byte("{not json"), 0o600))

	_, err := claude.Read(claude.Store{Name: "broken", Path: path})

	require.Error(t, err)
	assert.NotContains(t, err.Error(), "token", "an error must not carry what it was reading")
}

func TestAStoreWithNoOauthObjectIsRefused(t *testing.T) {
	root := profiles(t)
	dir := filepath.Join(root, "empty")
	require.NoError(t, os.MkdirAll(dir, 0o700))
	path := filepath.Join(dir, claude.CredentialsFile)
	require.NoError(t, os.WriteFile(path, []byte(`{"somethingElse": {}}`), 0o600))

	_, err := claude.Read(claude.Store{Name: "empty", Path: path})

	require.Error(t, err)
}

// keychain is the state of Claude Code's item in a test's macOS login Keychain.
type keychain int

const (
	noItem   keychain = iota // there is no item
	locked                   // the item is there and its secret cannot be read, as over ssh
	unlocked                 // the item is there and can be read
)

// macOS is a home of this test's with or without Claude Code's credential
// file, and a Keychain whose item is in state kc, on any platform. It returns
// the default store's file and the Keychain items asked for.
func macOS(t *testing.T, file bool, kc keychain) (string, *[]string) {
	t.Helper()
	profiles(t)
	home := t.TempDir()
	testenv.Home(t, home)
	path := filepath.Join(home, ".claude", claude.CredentialsFile)
	if file {
		storeFile(t, filepath.Dir(path), "max")
	}
	var asked []string
	claude.AsMacOS(t, func(service, _ string) (present, readable bool) {
		asked = append(asked, service)
		return kc != noItem, kc == unlocked
	})
	return path, &asked
}

// The default store on macOS is the one Claude Code uses: the Keychain item,
// when it can be read. A file left beside it is one Claude Code no longer
// refreshes, and a refresh with its token is refused (#478).
func TestOnMacOSTheKeychainComesBeforeAFileBesideIt(t *testing.T) {
	_, asked := macOS(t, true, unlocked)

	got, err := claude.Stores()

	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.True(t, got[0].Keychain, "the Keychain item, not the file beside it")
	assert.Empty(t, got[0].Path)
	assert.Equal(t, claude.DefaultProfileName, got[0].Name)
	assert.Contains(t, *asked, os.Getenv(claude.KeychainServiceEnv), "the item asked for is Claude Code's")
}

// A locked Keychain, as a process started over ssh finds it, is one Claude
// Code does not use: it uses the file, and so does this. It is read and never
// refreshed, since Claude Code may be keeping the item: a refresh could spend
// a token the item holds, or be refused for one it spent.
func TestOnMacOSALockedKeychainLeavesTheFileUnrefreshed(t *testing.T) {
	path, _ := macOS(t, true, locked)

	got, err := claude.Stores()

	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.False(t, got[0].Keychain)
	assert.Equal(t, path, got[0].Path)
	assert.True(t, got[0].NoRefresh, "the file beside a Keychain item is not refreshed")
}

func TestOnMacOSTheFileIsTheStoreWhenTheKeychainHasNoItem(t *testing.T) {
	path, _ := macOS(t, true, noItem)

	got, err := claude.Stores()

	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.False(t, got[0].Keychain)
	assert.Equal(t, path, got[0].Path)
	assert.False(t, got[0].NoRefresh, "with no item, the file is the store and is refreshed")
}

func TestOnMacOSTheKeychainIsTheStoreWithNoFile(t *testing.T) {
	macOS(t, false, unlocked)

	got, err := claude.Stores()

	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.True(t, got[0].Keychain)
}

// With no file to fall back on, a locked Keychain is still the store, so the
// section says it could not be read rather than that there is no account.
func TestOnMacOSALockedKeychainWithNoFileIsStillTheStore(t *testing.T) {
	macOS(t, false, locked)

	got, err := claude.Stores()

	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.True(t, got[0].Keychain)
}

func TestOnMacOSWithNeitherThereIsNoDefaultStore(t *testing.T) {
	macOS(t, false, noItem)

	got, err := claude.Stores()

	require.NoError(t, err)
	assert.Empty(t, got, "no store to read is no account, not an error")
}
