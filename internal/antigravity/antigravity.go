/*
Package antigravity asks the Antigravity CLI (`agy`) what the account's quota
limits are.

Like Codex, it is a subprocess rather than an HTTP call: `agy usage --json`
uses agy's own Google sign-in, consumes no model quota, and writes JSON to
stdout. No credential is read here.
*/
package antigravity

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"sync"
	"time"
)

// Timeout is how long one `agy usage --json` call may take.
const Timeout = 15 * time.Second

// waitDelay bounds how long exec.Cmd.Wait waits for stdout I/O to close after
// the subprocess exits or is killed, so a surviving descendant cannot wedge
// the poll loop.
const waitDelay = 2 * time.Second

// maxOutput is the ceiling on stdout from a subprocess this program does not
// control.
const maxOutput = 1 << 20

// ErrNotInstalled is the absence of the agy executable. A machine without
// Antigravity is not a machine with a problem.
var ErrNotInstalled = errors.New("agy is not installed")

// Usage runs `agy usage --json` and returns its raw JSON reply.
func Usage(ctx context.Context) (json.RawMessage, error) {
	path, err := exec.LookPath("agy")
	if err != nil {
		return nil, ErrNotInstalled
	}
	return run(ctx, path)
}

// run invokes the executable at path with constant arguments, a timeout,
// process-group isolation, a bounded stdout collector, and null stderr.
func run(ctx context.Context, path string) (json.RawMessage, error) {
	ctx, cancel := context.WithTimeout(ctx, Timeout)
	defer cancel()

	out := &limitedWriter{limit: maxOutput, onOverflow: cancel}

	// The path comes from LookPath and the arguments are constants: this runs
	// the agy on the user's own PATH, which is the one they would run.
	// Leaving Stderr nil connects fd 2 to os.DevNull with no pipe goroutine.
	cmd := exec.CommandContext(ctx, path, "usage", "--json") //nolint:gosec // the executable the user has installed
	isolate(cmd)
	cmd.WaitDelay = waitDelay
	cmd.Stdout = out

	runErr := cmd.Run()
	if out.overflowed() {
		return nil, errors.New("agy usage reply exceeded size limit")
	}
	if runErr != nil {
		return nil, fmt.Errorf("running agy: %w", runErr)
	}
	raw := bytes.TrimSpace(out.bytes())
	if len(raw) == 0 {
		return nil, errors.New("agy returned no output")
	}
	return json.RawMessage(raw), nil
}

// limitedWriter captures at most limit bytes and calls onOverflow the moment
// more arrive, tearing down an oversized producer without deadlocking its pipe.
type limitedWriter struct {
	mu         sync.Mutex
	buf        bytes.Buffer
	limit      int
	overflow   bool
	onOverflow func()
}

func (w *limitedWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	if w.overflow {
		w.mu.Unlock()
		return len(p), nil
	}
	rem := w.limit - w.buf.Len()
	if len(p) > rem {
		w.overflow = true
		cb := w.onOverflow
		w.mu.Unlock()
		if cb != nil {
			cb()
		}
		return len(p), nil
	}
	_, _ = w.buf.Write(p)
	w.mu.Unlock()
	return len(p), nil
}

func (w *limitedWriter) overflowed() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.overflow
}

func (w *limitedWriter) bytes() []byte {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]byte(nil), w.buf.Bytes()...)
}
