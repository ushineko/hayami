package claude

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

/*
refused are the refresh tokens the token endpoint turned down, by their
SHA-256, for the life of the process (spec 089).

A refused refresh token stays refused. Sending it again at every gate
changed nothing for a month on the machine this came from, and ended with
the endpoint answering 429 to every machine behind the same address. A
sign-in writes a new refresh token, which is not in here, so it is asked
about at the next open gate. The digest rather than the token, so this
holds nothing a token could be recovered from.
*/
var refused sync.Map

func refuse(token string) { refused.Store(sha256.Sum256([]byte(token)), struct{}{}) }

func wasRefused(token string) bool {
	_, ok := refused.Load(sha256.Sum256([]byte(token)))
	return ok
}

/*
refusal is the endpoint turning down the refresh token used, which is
remembered.

Claude Code may have refreshed while the request was out: the token it spent
is the one refused, and the store already holds its successor. Then nobody
needs to sign in, and c takes the store's tokens, as writeBack does.
*/
func refusal(s Store, c *Credentials, used string) error {
	refuse(used)
	if now, err := readSettled(s); err == nil && now.RefreshToken != used {
		*c = *now
		return nil
	}
	return ErrNeedsLogin
}

// errorCode is the OAuth error a refusal names: RFC 6749's string field,
// `{"error": "invalid_grant"}`, or the object Anthropic's APIs answer with,
// `{"error": {"type": "invalid_grant"}}`. Empty when the body says neither.
// Only the code is returned; the rest of a body is not put into an error.
func errorCode(body io.Reader) string {
	raw, err := io.ReadAll(io.LimitReader(body, maxBody))
	if err != nil {
		return ""
	}
	var reply struct {
		Error json.RawMessage `json:"error"`
	}
	if json.Unmarshal(raw, &reply) != nil || len(reply.Error) == 0 {
		return ""
	}
	var code string
	if json.Unmarshal(reply.Error, &code) != nil {
		var obj struct {
			Type string `json:"type"`
		}
		if json.Unmarshal(reply.Error, &obj) != nil {
			return ""
		}
		code = obj.Type
	}
	return printable(code)
}

// printable keeps a code to the shape OAuth's codes have (`invalid_grant`,
// `unsupported_grant_type`: lower-case letters and underscores) and to a
// length a code has, so a hostile reply cannot put a sentence of its own, or a
// control character, into what the panel shows.
func printable(code string) string {
	const longest = 64
	if len(code) > longest {
		return ""
	}
	for _, r := range code {
		if (r < 'a' || r > 'z') && r != '_' {
			return ""
		}
	}
	return code
}

// ExpiryMargin is how long before a token's stated expiry it is treated as
// expired.
//
// A minute, because the expiry is a moment in the future and a request takes
// time to arrive. Refreshing a token that had thirty seconds left costs one
// call; using one that expires in flight costs a failed poll and a confusing
// error.
const ExpiryMargin = time.Minute

// Expired reports whether a token should be refreshed before it is used.
func (c *Credentials) Expired(now time.Time) bool {
	if c == nil || c.ExpiresAt == 0 {
		return false
	}
	return now.Add(ExpiryMargin).After(time.UnixMilli(c.ExpiresAt))
}

// refreshed is what the token endpoint answers with.
type refreshed struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

// Refresh exchanges a refresh token for a new one and writes it back to the
// store it came from.
//
// **Writing back is deliberate.** The token belongs in Claude Code's store and
// every other reader expects to find a usable one there; a hayami that
// refreshed privately would leave the widget refreshing again a minute later,
// which is the stampede this whole arrangement exists to avoid.
//
// It is also the one operation in this program that can damage something
// outside it, so: the file is read whole, the new token is set into the object
// it came from, every other key is put back exactly as it was, and the write
// is a temporary file and a rename. A store that did not parse never reaches
// here, because Read refuses it.
//
// **And the file is read again just before it is written** (spec 077). The
// request takes up to ten seconds, and Claude Code writes the same file: it
// refreshes on expiry too, and keeps other keys there. Writing what was read
// before the request would put back what Claude Code wrote meanwhile.
func Refresh(ctx context.Context, client *http.Client, s Store, c *Credentials) error {
	if s.NoRefresh {
		return ErrKeychainLocked
	}
	used := c.RefreshToken
	if wasRefused(used) {
		return ErrNeedsLogin
	}
	body, err := json.Marshal(map[string]string{
		"grant_type":    "refresh_token",
		"refresh_token": c.RefreshToken,
		"client_id":     ClientID,
	})
	if err != nil {
		return fmt.Errorf("building the refresh request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, TokenURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("building the refresh request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("asking for a new token: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	switch {
	case resp.StatusCode == http.StatusUnauthorized:
		return refusal(s, c, used)
	case resp.StatusCode == http.StatusForbidden:
		// Not remembered: a proxy or a challenge page answers 403 too, and a
		// token that still works must not be given up on for one of those.
		return ErrNeedsLogin
	case resp.StatusCode == http.StatusBadRequest:
		code := errorCode(resp.Body)
		if code == "invalid_grant" {
			return refusal(s, c, used)
		}
		if code != "" {
			return fmt.Errorf("the token endpoint answered %d (%s)", resp.StatusCode, code)
		}
		return fmt.Errorf("the token endpoint answered %d", resp.StatusCode)
	case resp.StatusCode == http.StatusTooManyRequests:
		return &Retryable{
			After: retryAfter(resp.Header.Get("Retry-After")),
			Err:   fmt.Errorf("the token endpoint answered %d", resp.StatusCode),
		}
	case resp.StatusCode != http.StatusOK:
		return fmt.Errorf("the token endpoint answered %d", resp.StatusCode)
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return fmt.Errorf("reading the new token: %w", err)
	}
	var got refreshed
	if err := json.Unmarshal(raw, &got); err != nil {
		return fmt.Errorf("reading the new token: %w", err)
	}
	if got.AccessToken == "" {
		// Nothing usable came back. The store is left exactly as it was: a
		// half-written credential file is worse than a stale one.
		return fmt.Errorf("the token endpoint answered without a token")
	}

	c.AccessToken = got.AccessToken
	if got.RefreshToken != "" {
		c.RefreshToken = got.RefreshToken
	}
	if got.ExpiresIn > 0 {
		c.ExpiresAt = time.Now().Add(time.Duration(got.ExpiresIn) * time.Second).UnixMilli()
	}
	return writeBack(s, c, used)
}

/*
writeBack puts refreshed tokens into the store as it is now, not as it was
when the refresh began.

A refresh token in the file other than the one this refresh used means
another program refreshed meanwhile: its tokens are in the file and in use,
so the file is left as it is and c takes them. Otherwise the three token
fields are set into what the file holds now, and every key another program
added in the meantime is kept.

A store that is gone is not written: a credential file hayami recreated
would be one nobody asked for. A store that cannot be read or parsed is
another program part-way through writing it, or a moment's trouble, and is
read again a few times; if it still cannot be, the tokens are written over
the copy read before the request, as every earlier version did. They are
the only usable ones: the refresh token just spent may not be accepted
again, and losing what was obtained would log the account out.
*/
func writeBack(s Store, c *Credentials, used string) error {
	now, err := readSettled(s)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return fmt.Errorf("the credential store was removed during the refresh: %w", err)
	case err != nil:
		return write(s, c)
	case now.RefreshToken != used:
		*c = *now
		return nil
	}
	c.raw = now.raw
	return write(s, c)
}

// settleTries and settleWait are how often, and how far apart, a store that
// does not read is read again before writeBack gives up on it.
const (
	settleTries = 5
	settleWait  = 20 * time.Millisecond
)

// readSettled is Read, again a few times while it fails for any reason but
// the store being gone.
func readSettled(s Store) (*Credentials, error) {
	now, err := Read(s)
	for range settleTries - 1 {
		if err == nil || errors.Is(err, fs.ErrNotExist) {
			break
		}
		time.Sleep(settleWait)
		now, err = Read(s)
	}
	return now, err
}

// encode re-encodes the credentials, keeping every key the store had.
//
// The object this package understands is re-encoded from the object that was
// read, not built fresh: a field inside claudeAiOauth that this build has
// never heard of — scopes, rateLimitTier, whatever is added next — survives,
// because it is decoded into a map and only the three keys that changed are
// replaced.
func encode(c *Credentials) ([]byte, error) {
	inner := map[string]json.RawMessage{}
	if body, ok := c.raw[oauthKey]; ok {
		if err := json.Unmarshal(body, &inner); err != nil {
			return nil, fmt.Errorf("a credential store's %s does not parse: %w", oauthKey, err)
		}
	}
	for key, value := range map[string]any{
		"accessToken":  c.AccessToken,
		"refreshToken": c.RefreshToken,
		"expiresAt":    c.ExpiresAt,
	} {
		b, err := json.Marshal(value)
		if err != nil {
			return nil, fmt.Errorf("encoding a credential: %w", err)
		}
		inner[key] = b
	}

	body, err := json.Marshal(inner)
	if err != nil {
		return nil, fmt.Errorf("encoding the credentials: %w", err)
	}
	out := map[string]json.RawMessage{}
	for k, v := range c.raw {
		out[k] = v
	}
	out[oauthKey] = body

	encoded, err := json.Marshal(out)
	if err != nil {
		return nil, fmt.Errorf("encoding the credential store: %w", err)
	}
	return encoded, nil
}

// write puts the credentials back where they came from: the Keychain item, or
// the file via a temporary-file rename.
func write(s Store, c *Credentials) error {
	encoded, err := encode(c)
	if err != nil {
		return err
	}

	if s.Keychain {
		return keychainWrite(s.Service, s.Account, encoded)
	}

	// A temporary file beside the real one, then a rename: a reader never sees
	// half a credential file, and a crash between the two leaves the original
	// untouched. The mode is the owner's alone, which is what the file already
	// is.
	tmp := fmt.Sprintf("%s.%d.tmp", s.Path, os.Getpid())
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o700); err != nil {
		return fmt.Errorf("making the credential directory: %w", err)
	}
	if err := os.WriteFile(tmp, encoded, 0o600); err != nil {
		return fmt.Errorf("writing the credential store: %w", err)
	}
	if err := os.Rename(tmp, s.Path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("replacing the credential store: %w", err)
	}
	return nil
}
