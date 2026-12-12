//go:build unix

package install_test

import (
	"aws-cli-guard/internal/install"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func installPrefixForUninstall(t *testing.T) (string, string, string, string, []string) {
	t.Helper()

	root := moduleRoot(t)
	work := t.TempDir()
	home := filepath.Join(work, "home")
	prefix := filepath.Join(work, "prefix")

	err := os.MkdirAll(home, 0o755)
	if err != nil {
		t.Fatal(err)
	}

	realDir := filepath.Join(work, "real-bin")
	buildFakeAWS(t, root, realDir)
	realAWS := filepath.Join(realDir, "aws")
	env := []string{"PATH=" + realDir, "HOME=" + home}
	guard := stageBundle(t, root)

	_, err = install.Run(testOpts(env, prefix, guard), &bytes.Buffer{})
	if err != nil {
		t.Fatalf("install: %v", err)
	}

	for _, shell := range []install.ShellName{install.ShellBash, install.ShellZsh} {
		_, err = install.ApplyShell(install.ShellOptions{
			Env:    env,
			Home:   home,
			Prefix: prefix,
			Shell:  shell,
			Remove: false,
		}, &bytes.Buffer{})
		if err != nil {
			t.Fatalf("ApplyShell %s: %v", shell, err)
		}
	}

	return prefix, home, realAWS, guard, env
}

func uninstallOpts(env []string, home, prefix, guard string, purge bool) install.UninstallOptions {
	return install.UninstallOptions{
		Env:        env,
		Prefix:     prefix,
		Home:       home,
		Executable: guard,
		Purge:      purge,
	}
}

func writeStartupBlock(t *testing.T, home, pathLine string) {
	t.Helper()

	content := "# aws-cli-guard begin\n" + pathLine + "\n# aws-cli-guard end\n"

	err := os.WriteFile(filepath.Join(home, ".bashrc"), []byte(content), 0o644)
	if err != nil {
		t.Fatal(err)
	}
}

func assertRealAWSUnchanged(t *testing.T, realAWS string) {
	t.Helper()

	_, err := os.Stat(realAWS)
	if err != nil {
		t.Fatalf("real aws: %v", err)
	}
}

func assertNoRealAWSLeak(t *testing.T, realAWS, stdout string) {
	t.Helper()

	if strings.Contains(stdout, realAWS) {
		t.Fatalf("stdout leaked real_aws path %q", realAWS)
	}
}

func assertPathMissing(t *testing.T, path string) {
	t.Helper()

	_, err := os.Stat(path)
	if !os.IsNotExist(err) {
		t.Fatalf("%s still exists: %v", path, err)
	}
}

func assertPathExists(t *testing.T, path string) {
	t.Helper()

	_, err := os.Stat(path)
	if err != nil {
		t.Fatalf("%s missing: %v", path, err)
	}
}
