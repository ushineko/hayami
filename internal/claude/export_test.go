package claude

import "testing"

// AsMacOS makes the package choose its default store as it does on macOS, for
// the rest of t, with keychain standing in for the login Keychain: whether
// the item asked for is there, and whether its secret can be read.
func AsMacOS(t *testing.T, keychain func(service, account string) (present, readable bool)) {
	t.Helper()
	oldOS, oldReadable, oldPresent := goos, keychainReadable, keychainPresent
	goos = "darwin"
	keychainReadable = func(service, account string) bool { _, r := keychain(service, account); return r }
	keychainPresent = func(service, account string) bool { p, _ := keychain(service, account); return p }
	t.Cleanup(func() { goos, keychainReadable, keychainPresent = oldOS, oldReadable, oldPresent })
}

// ForgetRefusals clears the refresh tokens the endpoint refused, so a test
// that was refused does not decide the next one's: the tests share a token.
func ForgetRefusals() { refused.Clear() }
