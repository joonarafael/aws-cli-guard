//go:build unix

package install_test

import (
	"aws-cli-guard/internal/install"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestUninstallPurgeStores(t *testing.T) {
	t.Parallel()

	prefix, home, _, guard, env := installPrefixForUninstall(t)
	work := filepath.Dir(home)
	configDir := filepath.Join(work, "config")
	stateDir := filepath.Join(work, "state")
	cacheDir := filepath.Join(work, "cache")

	env = append(env,
		"AWS_CLI_GUARD_CONFIG_DIR="+configDir,
		"AWS_CLI_GUARD_STATE_DIR="+stateDir,
		"AWS_CLI_GUARD_CACHE_DIR="+cacheDir,
	)

	for _, pair := range []struct {
		dir  string
		name string
		body string
	}{
		{configDir, "config.toml", "[policy]\nversion = 4\n"},
		{stateDir, "grants.json", "[]\n"},
		{cacheDir, "updates.json", "{}\n"},
	} {
		err := os.MkdirAll(pair.dir, 0o700)
		if err != nil {
			t.Fatal(err)
		}

		err = os.WriteFile(filepath.Join(pair.dir, pair.name), []byte(pair.body), 0o600)
		if err != nil {
			t.Fatal(err)
		}
	}

	err := os.WriteFile(
		filepath.Join(configDir, "config.toml.corrupt.20060102T150405.000000000Z"),
		[]byte("old\n"),
		0o600,
	)
	if err != nil {
		t.Fatal(err)
	}

	err = install.Uninstall(uninstallOpts(env, home, prefix, guard, true), &bytes.Buffer{})
	if err != nil {
		t.Fatalf("Uninstall: %v", err)
	}

	for _, dir := range []string{configDir, stateDir, cacheDir} {
		assertPathMissing(t, dir)
	}
}

func TestUninstallWithoutPurgeKeepsStores(t *testing.T) {
	t.Parallel()

	prefix, home, _, guard, env := installPrefixForUninstall(t)
	configDir := filepath.Join(filepath.Dir(home), "config-only")
	env = append(env, "AWS_CLI_GUARD_CONFIG_DIR="+configDir)

	err := os.MkdirAll(configDir, 0o700)
	if err != nil {
		t.Fatal(err)
	}

	err = os.WriteFile(filepath.Join(configDir, "config.toml"), []byte("x\n"), 0o600)
	if err != nil {
		t.Fatal(err)
	}

	err = install.Uninstall(uninstallOpts(env, home, prefix, guard, false), &bytes.Buffer{})
	if err != nil {
		t.Fatalf("Uninstall: %v", err)
	}

	assertPathExists(t, filepath.Join(configDir, "config.toml"))
}

func TestUninstallPurgeUnknownChildRefuses(t *testing.T) {
	t.Parallel()

	prefix, home, _, guard, env := installPrefixForUninstall(t)
	configDir := filepath.Join(filepath.Dir(home), "config-bad")
	env = append(env, "AWS_CLI_GUARD_CONFIG_DIR="+configDir)

	err := os.MkdirAll(configDir, 0o700)
	if err != nil {
		t.Fatal(err)
	}

	err = os.WriteFile(filepath.Join(configDir, "notes.txt"), []byte("x"), 0o600)
	if err != nil {
		t.Fatal(err)
	}

	_, err = install.InspectUninstall(uninstallOpts(env, home, prefix, guard, true))
	if err == nil {
		t.Fatal("want purge inspect error")
	}

	purge, ok := errors.AsType[*install.PurgeLayoutError](err)
	if !ok || purge.Store != "config" {
		t.Fatalf("err = %v", err)
	}

	assertPathExists(t, filepath.Join(prefix, "aws"))
}

func TestUninstallRealAWSInPrefixRefuses(t *testing.T) {
	t.Parallel()

	prefix, home, _, guard, env := installPrefixForUninstall(t)
	inside := filepath.Join(prefix, "not-real-aws")

	err := os.WriteFile(inside, []byte("x"), 0o644)
	if err != nil {
		t.Fatal(err)
	}

	manifestPath := filepath.Join(prefix, "aws-cli-guard-manifest")

	data, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}

	lines := bytes.Split(data, []byte("\n"))
	lines[3] = []byte("real_aws=" + inside)

	err = os.WriteFile(manifestPath, bytes.Join(lines, []byte("\n")), 0o644)
	if err != nil {
		t.Fatal(err)
	}

	err = install.Uninstall(uninstallOpts(env, home, prefix, guard, false), &bytes.Buffer{})
	if !errors.Is(err, install.ErrRealAWSInPrefix) {
		t.Fatalf("err = %v", err)
	}
}
