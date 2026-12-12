package executor_test

import (
	"aws-cli-guard/internal/executor"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestWrapperConsoleLoginWithoutPolicyExecs(t *testing.T) {
	t.Parallel()

	root := moduleRoot(t)
	work := t.TempDir()

	wrapper := build(t, root, filepath.Join(work, "aws"), "./cmd/aws")
	fake := build(t, root, filepath.Join(work, "fake-aws"), "./internal/executor/testdata/fakeaws")
	record := filepath.Join(work, "record.json")

	cmd := exec.CommandContext(
		t.Context(),
		wrapper,
		execLoginOp,
		"--remote",
		execRedirectPortFlag,
		"8400",
		"--profile",
		"default",
		"--output",
		"off",
	)

	var stderr bytes.Buffer

	cmd.Stderr = &stderr
	home := filepath.Join(work, "home")

	err := os.MkdirAll(home, 0o700)
	if err != nil {
		t.Fatal(err)
	}

	cmd.Env = envHandoff(append(
		guardDirEnvEntries(t, work),
		"HOME="+home,
		executor.RealAWSEnv+"="+fake,
		"FAKE_AWS_RECORD="+record,
	)...)

	runErr := cmd.Run()
	if runErr != nil {
		t.Fatalf("run wrapper: %v", runErr)
	}

	if stderr.Len() != 0 {
		t.Fatalf("expected empty wrapper stderr on login handoff, got %q", stderr.String())
	}

	assertConsoleLoginRecordedArgs(t, readRecordedArgs(t, record))
	assertNoGrantsFile(t, work)
}

func TestWrapperConsoleLoginAmbiguousDoesNotExec(t *testing.T) {
	t.Parallel()

	const token = "not-an-integer-token"

	root := moduleRoot(t)
	work := t.TempDir()

	wrapper := build(t, root, filepath.Join(work, "aws"), "./cmd/aws")
	fake := build(t, root, filepath.Join(work, "fake-aws"), "./internal/executor/testdata/fakeaws")
	record := filepath.Join(work, "record.json")

	cmd := exec.CommandContext(
		t.Context(),
		wrapper,
		execLoginOp,
		execRedirectPortFlag,
		token,
	)

	var stderr bytes.Buffer

	cmd.Stderr = &stderr
	home := filepath.Join(work, "home")

	err := os.MkdirAll(home, 0o700)
	if err != nil {
		t.Fatal(err)
	}

	cmd.Env = envHandoff(append(
		guardDirEnvEntries(t, work),
		"HOME="+home,
		executor.RealAWSEnv+"="+fake,
		"FAKE_AWS_RECORD="+record,
		"AWS_CLI_GUARD_LOG=verbose",
	)...)

	runErr := cmd.Run()
	assertExitCode(t, runErr)

	out := stderr.String()
	if !strings.Contains(out, "the login command is not a recognized form") {
		t.Fatalf("stderr = %q", out)
	}

	if strings.Contains(out, token) {
		t.Fatalf("stderr leaked argv token: %q", out)
	}

	_, statErr := os.Stat(record)
	if statErr == nil {
		t.Fatal("real AWS CLI was executed")
	}

	if !os.IsNotExist(statErr) {
		t.Fatalf("Stat record: %v", statErr)
	}
}
