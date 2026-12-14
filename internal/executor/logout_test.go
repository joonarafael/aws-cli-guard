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

const execLogoutOp = "logout"

func TestWrapperSSOLogoutWithoutPolicyExecs(t *testing.T) {
	t.Parallel()

	record := runLogoutHandoff(
		t,
		execSSOCommand,
		execLogoutOp,
		"--profile",
		"default",
		"--endpoint-url",
		"https://example.invalid",
	)
	args := readRecordedArgs(t, record)

	if args[1] != execSSOCommand || args[2] != execLogoutOp {
		t.Fatalf("unexpected command args: %v", args)
	}

	joined := strings.Join(args, " ")
	if !strings.Contains(joined, "--endpoint-url") {
		t.Fatalf("recorded argv missing endpoint: %v", args)
	}
}

func TestWrapperLogoutAllWithoutPolicyExecs(t *testing.T) {
	t.Parallel()

	record := runLogoutHandoff(t, execLogoutOp, "--all", "--profile", "default")
	args := readRecordedArgs(t, record)
	want := []string{execLogoutOp, "--all", "--profile", "default"}

	if strings.Join(args[1:], " ") != strings.Join(want, " ") {
		t.Fatalf("recorded argv = %v", args)
	}
}

func TestWrapperLogoutAmbiguousDoesNotExec(t *testing.T) {
	t.Parallel()

	const token = "not-a-logout-token"

	root := moduleRoot(t)
	work := t.TempDir()

	wrapper := build(t, root, filepath.Join(work, "aws"), "./cmd/aws")
	fake := build(t, root, filepath.Join(work, "fake-aws"), "./internal/executor/testdata/fakeaws")
	record := filepath.Join(work, "record.json")

	cmd := exec.CommandContext(t.Context(), wrapper, execLogoutOp, "--sso-session", token)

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
	if !strings.Contains(out, "the logout command is not a recognized form") {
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

func runLogoutHandoff(t *testing.T, args ...string) string {
	t.Helper()

	root := moduleRoot(t)
	work := t.TempDir()

	wrapper := build(t, root, filepath.Join(work, "aws"), "./cmd/aws")
	fake := build(t, root, filepath.Join(work, "fake-aws"), "./internal/executor/testdata/fakeaws")
	record := filepath.Join(work, "record.json")

	cmd := exec.CommandContext(t.Context(), wrapper, args...)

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
		t.Fatalf("run wrapper: %v stderr=%q", runErr, stderr.String())
	}

	if stderr.Len() != 0 {
		t.Fatalf("expected empty wrapper stderr on logout handoff, got %q", stderr.String())
	}

	assertNoGrantsFile(t, work)

	return record
}
