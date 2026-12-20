package cli_test

import (
	"aws-cli-guard/internal/cli"
	"aws-cli-guard/internal/policy"
	"aws-cli-guard/internal/settings"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const initSubcommand = "init"

const stayOffUpdatesStdout = "automatic updates stay off"

const initUpdatesOffAnswer = "off"

func TestRunInitCreatesFiles(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	env := []string{"AWS_CLI_GUARD_CONFIG_DIR=" + dir}

	var stdout, stderr bytes.Buffer

	status := runHeadlessInit(env, &stdout, &stderr)
	if status != 0 {
		t.Fatalf("status = %d, stderr = %q", status, stderr.String())
	}

	data, err := os.ReadFile(filepath.Join(dir, "config.toml"))
	if err != nil {
		t.Fatalf("ReadFile policy: %v", err)
	}

	if string(data) != policy.DefaultFileBody {
		t.Fatalf("policy body mismatch")
	}

	data, err = os.ReadFile(filepath.Join(dir, "settings.toml"))
	if err != nil {
		t.Fatalf("ReadFile settings: %v", err)
	}

	if string(data) != settings.DefaultFileBody {
		t.Fatalf("settings body = %q", string(data))
	}

	if !strings.Contains(stdout.String(), stayOffUpdatesStdout) {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

// runHeadlessInit runs init with no terminal reader.
// cli.Run opens /dev/tty and blocks when this process has a controlling terminal.
func runHeadlessInit(env []string, stdout, stderr io.Writer) int {
	return cli.Dispatch(
		[]string{progName, initSubcommand},
		env,
		stdout,
		stderr,
		initMustNotConfirm,
	)
}

func initMustNotConfirm(string, string) error {
	panic("headless init must not confirm")
}

func readLineReturns(line string) func(string) (string, error) {
	return func(string) (string, error) {
		return line, nil
	}
}
