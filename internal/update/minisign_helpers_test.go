//go:build unix

//nolint:testpackage // helpers for the unexported minisign verification tests.
package update

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"testing"

	"aead.dev/minisign"
)

func testMinisignBinary(t *testing.T) string {
	t.Helper()

	path, err := exec.LookPath("minisign")
	if err == nil {
		return path
	}

	arch := runtime.GOARCH
	if arch == "amd64" {
		arch = "x86_64"
	}

	root, err := moduleRoot(t)
	if err != nil {
		t.Fatal(err)
	}

	candidate := filepath.Join(root, ".cache", "minisign", "minisign-linux", arch, "minisign")

	st, statErr := os.Stat(candidate)
	if statErr == nil && !st.IsDir() {
		return candidate
	}

	t.Skip("minisign not on PATH and .cache/minisign binary missing")

	return ""
}

func moduleRoot(t *testing.T) (string, error) {
	t.Helper()

	workingDir, err := os.Getwd()
	if err != nil {
		return "", err //nolint:wrapcheck // test helper keeps Getwd diagnostic.
	}

	for {
		_, statErr := os.Stat(filepath.Join(workingDir, "go.mod"))
		if statErr == nil {
			return workingDir, nil
		}

		parent := filepath.Dir(workingDir)
		if parent == workingDir {
			return "", os.ErrNotExist
		}

		workingDir = parent
	}
}

var minisignEd25519FlagRE = regexp.MustCompile(`(?m)^-E\s`)

// minisignKeygenArgs builds arguments for an unencrypted Ed25519 key pair.
// minisign 2 defaults to SLH-DSA and needs -E. 0.x rejects -E.
func minisignKeygenArgs(t *testing.T, bin, secPath, pubPath string) []string {
	t.Helper()

	// The exit status of -h is not zero, so only the usage text matters.
	usage, _ := exec.CommandContext(t.Context(), bin, "-h").CombinedOutput()

	args := []string{"-G", "-s", secPath, "-p", pubPath, "-W"}
	if minisignEd25519FlagRE.Match(usage) {
		args = append(args, "-E")
	}

	return args
}

func generateMinisignKeypair(t *testing.T) (minisign.PublicKey, string) {
	t.Helper()

	work := t.TempDir()
	pubPath := filepath.Join(work, "test.pub")
	secPath := filepath.Join(work, "test.sec")
	bin := testMinisignBinary(t)

	cmd := exec.CommandContext(t.Context(), bin, minisignKeygenArgs(t, bin, secPath, pubPath)...)

	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("minisign -G: %v\n%s", err, out)
	}

	data, err := os.ReadFile(pubPath)
	if err != nil {
		t.Fatal(err)
	}

	var pub minisign.PublicKey

	err = pub.UnmarshalText(data)
	if err != nil {
		t.Fatal(err)
	}

	return pub, secPath
}

func signChecksumsCLI(t *testing.T, secPath string, checksums []byte) []byte {
	t.Helper()

	work := t.TempDir()
	checksumsPath := filepath.Join(work, "checksums.txt")

	err := os.WriteFile(checksumsPath, checksums, 0o644)
	if err != nil {
		t.Fatal(err)
	}

	cmd := exec.CommandContext(
		t.Context(),
		testMinisignBinary(t),
		"-Sm",
		checksumsPath,
		"-s",
		secPath,
	)

	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("minisign -Sm: %v\n%s", err, out)
	}

	sig, err := os.ReadFile(checksumsPath + ".minisig")
	if err != nil {
		t.Fatal(err)
	}

	return sig
}
