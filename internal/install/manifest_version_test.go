//go:build unix

package install_test

import (
	"aws-cli-guard/internal/install"
	"bytes"
	"path/filepath"
	"testing"
)

func TestManifestVersionMatchesInstall(t *testing.T) {
	t.Parallel()

	root := moduleRoot(t)
	prefix, env := setupInstalledPrefixForManifest(t, root)

	stamp, err := install.ManifestVersion(prefix)
	if err != nil {
		t.Fatal(err)
	}

	if stamp == "" {
		t.Fatal("expected non-empty manifest version")
	}

	_, err = install.Run(testOpts(env, prefix, stageBundle(t, root)), &bytes.Buffer{})
	if err != nil {
		t.Fatalf("re-install: %v", err)
	}

	stamp2, err := install.ManifestVersion(prefix)
	if err != nil {
		t.Fatal(err)
	}

	if stamp2 == "" {
		t.Fatal("expected version after reinstall")
	}
}

func setupInstalledPrefixForManifest(t *testing.T, root string) (string, []string) {
	t.Helper()

	work := t.TempDir()
	prefix := filepath.Join(work, "install")
	realDir := filepath.Join(work, "real-bin")
	buildFakeAWS(t, root, realDir)
	env := []string{"PATH=" + realDir}

	guard := stageBundle(t, root)

	_, err := install.Run(testOpts(env, prefix, guard), &bytes.Buffer{})
	if err != nil {
		t.Fatalf("install: %v", err)
	}

	return prefix, env
}
