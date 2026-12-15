//go:build unix

//nolint:testpackage // install fixtures for apply tests.
package update

import (
	"aws-cli-guard/internal/install"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func setupInstalledPrefix(t *testing.T, bundle string) (string, []string) {
	t.Helper()

	root, err := moduleRoot(t)
	if err != nil {
		t.Fatal(err)
	}

	work := t.TempDir()
	prefix := filepath.Join(work, "install")
	realDir := filepath.Join(work, "real-bin")

	err = os.MkdirAll(realDir, 0o750)
	if err != nil {
		t.Fatal(err)
	}

	cmd := exec.CommandContext(
		t.Context(),
		"go",
		"build",
		"-o",
		filepath.Join(realDir, "aws"),
		"./internal/executor/testdata/fakeaws",
	)
	cmd.Dir = root

	cmd.Env = append(os.Environ(), "CGO_ENABLED=1")

	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("fake aws build: %v\n%s", err, output)
	}

	env := []string{"PATH=" + realDir}

	_, err = install.Run(install.Options{
		Env:           env,
		Prefix:        prefix,
		Executable:    filepath.Join(bundle, "aws-guard"),
		BeforeUpgrade: nil,
	}, &bytes.Buffer{})
	if err != nil {
		t.Fatalf("install: %v", err)
	}

	return prefix, env
}

func setManifestStamp(t *testing.T, prefix, stamp string) {
	t.Helper()

	manifestPath := filepath.Join(prefix, "aws-cli-guard-manifest")

	data, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}

	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if len(lines) == 0 {
		t.Fatal("empty manifest")
	}

	lines[0] = "version=" + stamp

	err = os.WriteFile(manifestPath, []byte(strings.Join(lines, "\n")+"\n"), 0o600)
	if err != nil {
		t.Fatal(err)
	}
}

func readManifestStamp(t *testing.T, prefix string) string {
	t.Helper()

	stamp, err := install.ManifestVersion(prefix)
	if err != nil {
		t.Fatal(err)
	}

	return stamp
}
