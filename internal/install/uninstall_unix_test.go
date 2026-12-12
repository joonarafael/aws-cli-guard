//go:build unix

package install_test

import (
	"aws-cli-guard/internal/install"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUninstallHappyPath(t *testing.T) {
	t.Parallel()

	prefix, home, realAWS, guard, env := installPrefixForUninstall(t)

	var stdout bytes.Buffer

	err := install.Uninstall(uninstallOpts(env, home, prefix, guard, false), &stdout)
	if err != nil {
		t.Fatalf("Uninstall: %v", err)
	}

	assertPathMissing(t, prefix)

	for _, name := range []string{".bashrc", ".zshrc"} {
		data, readErr := os.ReadFile(filepath.Join(home, name))
		if readErr != nil {
			t.Fatal(readErr)
		}

		if strings.Contains(string(data), prefix) {
			t.Fatalf("%s still references prefix", name)
		}
	}

	assertRealAWSUnchanged(t, realAWS)
	assertNoRealAWSLeak(t, realAWS, stdout.String())
}

func TestUninstallAbsentPrefix(t *testing.T) {
	t.Parallel()

	_, home, _, guard, env := installPrefixForUninstall(t)

	err := install.Uninstall(
		uninstallOpts(env, home, filepath.Join(home, "missing"), guard, false),
		&bytes.Buffer{},
	)
	if !errors.Is(err, install.ErrUninstallAbsent) {
		t.Fatalf("err = %v", err)
	}
}

func TestUninstallDisableLayoutRefuses(t *testing.T) {
	t.Parallel()

	prefix, home, _, guard, env := installPrefixForUninstall(t)

	err := os.WriteFile(filepath.Join(prefix, "aws.aside"), []byte("x"), 0o644)
	if err != nil {
		t.Fatal(err)
	}

	err = install.Uninstall(uninstallOpts(env, home, prefix, guard, false), &bytes.Buffer{})
	if !errors.Is(err, install.ErrDisableLayout) {
		t.Fatalf("err = %v", err)
	}

	assertPathExists(t, filepath.Join(prefix, "aws"))
}

func TestUninstallForeignAWSRefuses(t *testing.T) {
	t.Parallel()

	prefix, home, _, guard, env := installPrefixForUninstall(t)
	root := moduleRoot(t)

	build(t, root, filepath.Join(prefix, "aws"), "./internal/executor/testdata/fakeaws")

	err := install.Uninstall(uninstallOpts(env, home, prefix, guard, false), &bytes.Buffer{})
	if !errors.Is(err, install.ErrNotOurInstallation) {
		t.Fatalf("err = %v", err)
	}
}

func TestUninstallSymlinkAWSRefuses(t *testing.T) {
	t.Parallel()

	prefix, home, _, guard, env := installPrefixForUninstall(t)

	awsPath := filepath.Join(prefix, "aws")

	err := os.Remove(awsPath)
	if err != nil {
		t.Fatal(err)
	}

	err = os.Symlink(filepath.Join(prefix, "aws-cli-guard-disable"), awsPath)
	if err != nil {
		t.Fatal(err)
	}

	err = install.Uninstall(uninstallOpts(env, home, prefix, guard, false), &bytes.Buffer{})
	if !errors.Is(err, install.ErrNotOurInstallation) {
		t.Fatalf("err = %v", err)
	}
}

func TestUninstallExtraPrefixFileKeepsDirectory(t *testing.T) {
	t.Parallel()

	prefix, home, _, guard, env := installPrefixForUninstall(t)

	err := os.WriteFile(filepath.Join(prefix, "extra.txt"), []byte("stay"), 0o644)
	if err != nil {
		t.Fatal(err)
	}

	err = install.Uninstall(uninstallOpts(env, home, prefix, guard, false), &bytes.Buffer{})
	if err != nil {
		t.Fatalf("Uninstall: %v", err)
	}

	assertPathExists(t, filepath.Join(prefix, "extra.txt"))
	assertPathMissing(t, filepath.Join(prefix, "aws"))
}

func TestUninstallResumeAfterPartialRemoval(t *testing.T) {
	t.Parallel()

	prefix, home, _, guard, env := installPrefixForUninstall(t)

	err := os.Remove(filepath.Join(prefix, "aws"))
	if err != nil {
		t.Fatal(err)
	}

	err = install.Uninstall(uninstallOpts(env, home, prefix, guard, false), &bytes.Buffer{})
	if err != nil {
		t.Fatalf("Uninstall: %v", err)
	}

	assertPathMissing(t, prefix)
}

func TestUninstallLeavesOtherPrefixBlock(t *testing.T) {
	t.Parallel()

	prefix, home, _, guard, env := installPrefixForUninstall(t)
	other := filepath.Join(filepath.Dir(prefix), "other-prefix")

	writeStartupBlock(t, home, "export PATH='"+other+`':"$PATH"`)

	err := install.Uninstall(uninstallOpts(env, home, prefix, guard, false), &bytes.Buffer{})
	if err != nil {
		t.Fatalf("Uninstall: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(home, ".bashrc"))
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(data), other) {
		t.Fatalf("bashrc = %q", data)
	}
}

func TestUninstallRemovesLegacyExportBlock(t *testing.T) {
	t.Parallel()

	prefix, home, _, guard, env := installPrefixForUninstall(t)

	writeStartupBlock(t, home, "export PATH='"+prefix+":$PATH'")

	err := install.Uninstall(uninstallOpts(env, home, prefix, guard, false), &bytes.Buffer{})
	if err != nil {
		t.Fatalf("Uninstall: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(home, ".bashrc"))
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(string(data), prefix) {
		t.Fatalf("bashrc = %q", data)
	}
}

func TestUninstallUnrecognizedBlockRefuses(t *testing.T) {
	t.Parallel()

	prefix, home, _, guard, env := installPrefixForUninstall(t)

	content := strings.Join([]string{
		"# aws-cli-guard begin",
		"extra",
		"export PATH='" + prefix + `:"$PATH"`,
		"# aws-cli-guard end",
		"",
	}, "\n")

	err := os.WriteFile(filepath.Join(home, ".bashrc"), []byte(content), 0o644)
	if err != nil {
		t.Fatal(err)
	}

	err = install.Uninstall(uninstallOpts(env, home, prefix, guard, false), &bytes.Buffer{})
	if !errors.Is(err, install.ErrShellBlockUnrecognized) {
		t.Fatalf("err = %v", err)
	}

	assertPathExists(t, filepath.Join(prefix, "aws"))
}
