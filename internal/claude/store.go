/*
Package claude reads the credential stores Claude Code keeps, and fetches the
usage they give access to.

**This package holds tokens.** Three rules follow from that and none of them
are negotiable: a token is never logged, never printed and never put anywhere
but back in the file it came from; a store that did not fully parse is never
written; and a write is atomic, because the file belongs to Claude Code and
leaving it with fewer fields than it had would break a program somebody needs.
*/
package claude

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/user"
	"path/filepath"
	"runtime"
	"sort"
)

// The environment variable and the directories the credential stores live in.
//
// Claude Code chooses its store with CLAUDE_SECURESTORAGE_CONFIG_DIR, which
// relocates the credential file and nothing else. That variable is
// per-process, so a running panel cannot ask the system which profiles exist;
// discovery keys on the directory convention the claude-max and claude-work
// wrappers establish instead.
const (
	// ProfileRootEnv overrides where the per-profile stores are looked for,
	// so a test need not touch a real home directory.
	ProfileRootEnv = "CLAUDE_USAGE_PROFILE_ROOT"

	// CredentialsFile is the file inside each store.
	CredentialsFile = ".credentials.json"

	// DefaultProfileName is what the default store is called on screen. It
	// keeps no name of its own and is reached by claude-max, so that is what
	// it is called.
	DefaultProfileName = "max"
)

// Store is one credential store: where it is and what it holds. A store is a
// file (Path) or, on macOS, the login Keychain (Keychain), which recent Claude
// Code uses instead of a file.
type Store struct {
	// Name is the profile, as the cache filenames spell it.
	Name string

	// Path is the credential file, when the store is a file.
	Path string

	// Keychain is set when the store is the macOS login Keychain rather than a
	// file; Service and Account then name the generic-password item.
	Keychain bool

	// NoRefresh is set on the file when Claude Code's Keychain item is there
	// and cannot be read now, as over ssh (spec 124). The file is read and
	// its token used, and it is never refreshed: Claude Code may be keeping
	// the item, and a refresh from the file could spend a token it holds or
	// be refused for one it spent. Refresh refuses such a store.
	NoRefresh bool
	Service   string
	Account   string
}

// Credentials are what a store holds.
//
// The tokens are here because using them is the point; they go no further than
// the request that carries them and the file they came from. Raw keeps every
// field this build does not know, so a write puts back what it read.
type Credentials struct {
	AccessToken  string
	RefreshToken string
	ExpiresAt    int64

	// Plan is subscriptionType: "max", "enterprise", "pro", "team". The usage
	// API does not report it, and a store whose token has expired should
	// still be labelled correctly.
	Plan string

	// RecordedPlan is the plan as Claude Code's account record names it, in
	// lower case ("ultra"), when that record is this store's account; empty
	// otherwise. It is newer than Plan, which an Ultra store still gives as
	// "max".
	RecordedPlan string

	// ObservedPlan is the plan the account's usage reading shows, set by the
	// panel, which has the reading (spec 083). The record comes first: this
	// is for when the record is another account's.
	ObservedPlan string

	// raw is the whole file as it was read, so a write preserves every key
	// this build has never heard of. The file is Claude Code's.
	raw map[string]json.RawMessage
}

// oauth is the object inside the credential file.
type oauth struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	ExpiresAt    int64  `json:"expiresAt"`

	SubscriptionType string `json:"subscriptionType"`
	RateLimitTier    string `json:"rateLimitTier"`
}

// oauthKey is the one key this package reads and writes.
const oauthKey = "claudeAiOauth"

// ProfileRoot is where the per-profile stores live.
func ProfileRoot() (string, error) {
	if root := os.Getenv(ProfileRootEnv); root != "" {
		return root, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("finding the home directory: %w", err)
	}
	return filepath.Join(home, ".claude-credentials"), nil
}

// DefaultStore is the store Claude Code uses when nothing relocates it.
func DefaultStore() (Store, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Store{}, fmt.Errorf("finding the home directory: %w", err)
	}
	file := Store{
		Name: DefaultProfileName,
		Path: filepath.Join(home, ".claude", CredentialsFile),
	}
	// Claude Code on macOS keeps the default account's credentials in the login
	// Keychain and uses the file only when it cannot use the Keychain. Choose in
	// the same order (#478, spec 124):
	//
	//   - the Keychain item, when it can be read. A file left beside it is one
	//     Claude Code no longer refreshes, and refreshing with its token is
	//     refused;
	//   - otherwise the file, when there is one. With no item, it is the store,
	//     refreshed like any file. With an item that cannot be read (the
	//     Keychain is locked, as it is to a process started over ssh), the
	//     file is read and never refreshed (NoRefresh): Claude Code may be
	//     keeping the item, and a refresh from the file could spend a token it
	//     holds or be refused for one it spent, and every viewer of the shared
	//     cache would then say "needs a login";
	//   - otherwise the Keychain, whose read error then says why there is
	//     nothing.
	if goos == "darwin" {
		k := keychainStore()
		if keychainReadable(k.Service, k.Account) {
			return k, nil
		}
		if _, err := os.Stat(file.Path); errors.Is(err, fs.ErrNotExist) {
			return k, nil
		}
		file.NoRefresh = keychainPresent(k.Service, k.Account)
	}
	return file, nil
}

// goos, keychainReadable and keychainPresent are the platform and the Keychain
// lookups DefaultStore and Stores use: variables, so a test on any platform
// can choose the macOS store without the macOS Keychain.
var (
	goos             = runtime.GOOS
	keychainReadable = keychainCanRead
	keychainPresent  = keychainExists
)

// keychainStore is the default store backed by the macOS login Keychain. The
// account is the current user, which is how Claude Code names the item.
func keychainStore() Store {
	service := KeychainService
	if s := os.Getenv(KeychainServiceEnv); s != "" {
		service = s
	}
	account := ""
	if u, err := user.Current(); err == nil {
		account = u.Username
	}
	return Store{
		Name:     DefaultProfileName,
		Keychain: true,
		Service:  service,
		Account:  account,
	}
}

// Stores are the credential stores on this machine, default first and the
// profiles after it in name order, so a panel's accounts do not change places
// between two runs.
//
// A directory with no credential file is skipped: the wrapper scripts create
// the directory before the login that fills it.
func Stores() ([]Store, error) {
	var out []Store

	if s, err := DefaultStore(); err == nil && storeExists(s) {
		out = append(out, s)
	}

	root, err := ProfileRoot()
	if err != nil {
		return out, err
	}
	entries, err := os.ReadDir(root)
	if os.IsNotExist(err) {
		return out, nil
	}
	if err != nil {
		return out, fmt.Errorf("listing the credential stores: %w", err)
	}

	var profiles []Store
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		path := filepath.Join(root, e.Name(), CredentialsFile)
		if _, err := os.Stat(path); err != nil {
			continue
		}
		profiles = append(profiles, Store{Name: e.Name(), Path: path})
	}
	sort.Slice(profiles, func(i, j int) bool { return profiles[i].Name < profiles[j].Name })
	return append(out, profiles...), nil
}

// Read returns what a store holds.
//
// The whole file is kept, not only the fields this build understands. That is
// what makes a write safe: Read and Write are two halves of one operation, and
// the half that forgets a key is the half that damages the file.
func Read(s Store) (*Credentials, error) {
	b, err := storeBytes(s)
	if err != nil {
		return nil, err
	}
	return parseCredentials(b)
}

// storeBytes is the raw credential JSON, from the Keychain or the file. A
// missing store wraps fs.ErrNotExist either way, so readSettled tells a store
// that is gone from one that is a moment's trouble.
func storeBytes(s Store) ([]byte, error) {
	if s.Keychain {
		return keychainRead(s.Service, s.Account)
	}
	b, err := os.ReadFile(s.Path) //nolint:gosec // the store the caller named
	if err != nil {
		return nil, fmt.Errorf("reading a credential store: %w", err)
	}
	return b, nil
}

// storeExists reports whether a store is present to be read.
func storeExists(s Store) bool {
	if s.Keychain {
		return keychainPresent(s.Service, s.Account)
	}
	_, err := os.Stat(s.Path)
	return err == nil
}

// parseCredentials reads the credential JSON, keeping the whole object so a
// later write puts back every key this build does not know.
func parseCredentials(b []byte) (*Credentials, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, fmt.Errorf("a credential store does not parse: %w", err)
	}
	body, ok := raw[oauthKey]
	if !ok {
		return nil, fmt.Errorf("a credential store holds no %s", oauthKey)
	}
	var o oauth
	if err := json.Unmarshal(body, &o); err != nil {
		return nil, fmt.Errorf("a credential store's %s does not parse: %w", oauthKey, err)
	}

	return &Credentials{
		AccessToken:  o.AccessToken,
		RefreshToken: o.RefreshToken,
		ExpiresAt:    o.ExpiresAt,
		Plan:         o.SubscriptionType,
		RecordedPlan: recordedPlan(o.RateLimitTier),
		raw:          raw,
	}, nil
}

// Badge is the one letter a panel puts beside an account's name: U for Ultra,
// M for Max, E for Enterprise, P for Pro, T for Team. An unknown plan has no
// badge rather than a wrong one.
func (c *Credentials) Badge() string {
	if c == nil {
		return ""
	}
	switch first(c.ShownPlan(), c.Plan) {
	case "ultra":
		return "U"
	case "max":
		return "M"
	case "enterprise":
		return "E"
	case "pro":
		return "P"
	case "team":
		return "T"
	default:
		return ""
	}
}

// ShownPlan is the plan an account is called by where the store's own word is
// out of date: the record's, or the one its usage reading shows. Empty when
// there is neither.
func (c *Credentials) ShownPlan() string {
	return first(c.RecordedPlan, c.ObservedPlan)
}

// first is the first of its arguments that is not empty.
func first(s ...string) string {
	for _, v := range s {
		if v != "" {
			return v
		}
	}
	return ""
}
