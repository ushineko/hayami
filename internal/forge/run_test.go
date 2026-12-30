//go:build unix

package forge

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// Spec 102 review, F2. glab answers `config get token` from GITLAB_TOKEN and
// its kin for any host, so they are not in its environment: what it gives
// for a host is the key it keeps for that host.
func TestGlabIsNotGivenTheEnvironmentsToken(t *testing.T) {
	dir := t.TempDir()
	script := "#!/bin/sh\nprintf '%s%s%s' \"$GITLAB_TOKEN\" \"$GLAB_TOKEN\" \"$OAUTH_TOKEN$JOB_TOKEN$CI_JOB_TOKEN\"\n"
	if err := os.WriteFile(filepath.Join(dir, "glab"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	t.Setenv("GITLAB_TOKEN", "from-the-environment")
	t.Setenv("GLAB_TOKEN", "from-the-environment")
	t.Setenv("OAUTH_TOKEN", "from-the-environment")
	t.Setenv("JOB_TOKEN", "from-the-environment")
	t.Setenv("CI_JOB_TOKEN", "from-the-environment")
	out, err := run(t.Context(), "glab", "config", "get", "token", "--host", "gitlab.example.com")
	if err != nil {
		t.Fatal(err)
	}
	if out != "" {
		t.Fatalf("glab was given %q from the environment", out)
	}
}

// Spec 127 R3, AC4. GitLab spends the old refresh token as it answers, so a
// glab that may be renewing is not ended because the reading that asked was.
// Any other tool is.
func TestARenewalOutlivesItsReading(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "glab"), []byte("#!/bin/sh\necho done\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if out, err := run(ctx, "glab", "auth", "credential-helper"); err != nil || out != "done" {
		t.Fatalf("a renewal ended with its reading: %q, %v", out, err)
	}
	if _, err := run(ctx, "glab", "config", "get", "token"); err == nil {
		t.Fatal("a tool with nothing to lose outlived its reading")
	}
}
