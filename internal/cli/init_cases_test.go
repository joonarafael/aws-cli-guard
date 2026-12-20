package cli_test

import (
	"aws-cli-guard/internal/cli"
	"aws-cli-guard/internal/output"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunInitAlreadyExistsWithStoredAuto(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	env := []string{"AWS_CLI_GUARD_CONFIG_DIR=" + dir}
	policyBody := []byte("version = 1\n")

	writeInitExistingPolicyAndSettings(
		t,
		dir,
		policyBody,
		[]byte("version = 1\n\n[updates]\nauto = false\n"),
	)

	var stdout, stderr bytes.Buffer

	status := cli.Dispatch(
		[]string{progName, initSubcommand},
		env,
		&stdout,
		&stderr,
		panicIfConfirm,
		readLineMustNotRun,
	)
	if status != 0 {
		t.Fatalf("status = %d, stderr = %q", status, stderr.String())
	}

	out := stdout.String()
	if !strings.Contains(out, "policy file left unchanged") ||
		!strings.Contains(out, "settings file left unchanged") {
		t.Fatalf("stdout = %q", out)
	}

	if strings.Contains(stderr.String(), "aws-cli-guard: error:") {
		t.Fatalf("stderr = %q", stderr.String())
	}

	data, err := os.ReadFile(filepath.Join(dir, "config.toml"))
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != string(policyBody) {
		t.Fatalf("policy body = %q", data)
	}
}

func TestRunInitBothFilesPresentHeadlessSuccess(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	env := []string{"AWS_CLI_GUARD_CONFIG_DIR=" + dir}

	writeInitExistingPolicyAndSettings(t, dir, []byte("version = 1\n"), []byte("version = 1\n"))

	var stdout bytes.Buffer

	status := runHeadlessInit(env, &stdout, &bytes.Buffer{})
	if status != 0 {
		t.Fatalf("status = %d", status)
	}

	out := stdout.String()
	if !strings.Contains(out, "policy file left unchanged") ||
		!strings.Contains(out, "settings file left unchanged") ||
		!strings.Contains(out, stayOffUpdatesStdout) {
		t.Fatalf("stdout = %q", out)
	}
}

func TestRunInitSettingsOnly(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	env := []string{"AWS_CLI_GUARD_CONFIG_DIR=" + dir}

	err := os.MkdirAll(dir, 0o700)
	if err != nil {
		t.Fatal(err)
	}

	err = os.WriteFile(filepath.Join(dir, "config.toml"), []byte("version = 1\n"), 0o600)
	if err != nil {
		t.Fatal(err)
	}

	var stdout bytes.Buffer

	status := runHeadlessInit(env, &stdout, &bytes.Buffer{})
	if status != 0 {
		t.Fatalf("status = %d", status)
	}

	if !strings.Contains(stdout.String(), "created settings file") {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestRunInitUpdatesOnFromReader(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	env := []string{"AWS_CLI_GUARD_CONFIG_DIR=" + dir}

	status := cli.Dispatch(
		[]string{progName, initSubcommand},
		env,
		&bytes.Buffer{},
		&bytes.Buffer{},
		panicIfConfirm,
		readLineReturns("on"),
	)
	if status != 0 {
		t.Fatalf("status = %d", status)
	}

	data, err := os.ReadFile(filepath.Join(dir, "settings.toml"))
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}

	if !strings.Contains(string(data), "auto = true") {
		t.Fatalf("body = %q", data)
	}
}

func TestRunInitUpdatesMismatchWritesNothing(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	env := []string{"AWS_CLI_GUARD_CONFIG_DIR=" + dir}

	var stderr bytes.Buffer

	status := cli.Dispatch(
		[]string{progName, initSubcommand},
		env,
		&bytes.Buffer{},
		&stderr,
		panicIfConfirm,
		readLineReturns("maybe"),
	)
	if status != output.CancelStatus {
		t.Fatalf("status = %d", status)
	}

	_, err := os.Stat(filepath.Join(dir, "config.toml"))
	if !os.IsNotExist(err) {
		t.Fatalf("policy should be missing: %v", err)
	}
}

func TestRunInitRerunUpdatesOffWritesSettingsOnly(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	env := []string{"AWS_CLI_GUARD_CONFIG_DIR=" + dir}
	policyBody := []byte("version = 1\n")

	writeInitExistingPolicyAndSettings(t, dir, policyBody, []byte("version = 1\n"))

	prompted := false

	status := cli.Dispatch(
		[]string{progName, initSubcommand},
		env,
		&bytes.Buffer{},
		&bytes.Buffer{},
		panicIfConfirm,
		func(prompt string) (string, error) {
			prompted = true

			if prompt != "automatic updates? type on or off" {
				t.Fatalf("prompt = %q", prompt)
			}

			return initUpdatesOffAnswer, nil
		},
	)
	if status != 0 {
		t.Fatalf("status = %d", status)
	}

	if !prompted {
		t.Fatal("expected updates prompt")
	}

	data, err := os.ReadFile(filepath.Join(dir, "settings.toml"))
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(data), "auto = false") {
		t.Fatalf("settings = %q", data)
	}

	data, err = os.ReadFile(filepath.Join(dir, "config.toml"))
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != string(policyBody) {
		t.Fatalf("policy body = %q", data)
	}
}

func TestRunInitRerunUpdatesMismatchLeavesPolicy(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	env := []string{"AWS_CLI_GUARD_CONFIG_DIR=" + dir}
	policyBody := []byte("version = 1\n")

	writeInitExistingPolicyAndSettings(t, dir, policyBody, []byte("version = 1\n"))

	status := cli.Dispatch(
		[]string{progName, initSubcommand},
		env,
		&bytes.Buffer{},
		&bytes.Buffer{},
		panicIfConfirm,
		readLineReturns("maybe"),
	)
	if status != output.CancelStatus {
		t.Fatalf("status = %d", status)
	}

	data, err := os.ReadFile(filepath.Join(dir, "config.toml"))
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != string(policyBody) {
		t.Fatalf("policy body = %q", data)
	}
}

func TestRunInitUnusableSettings(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	env := []string{"AWS_CLI_GUARD_CONFIG_DIR=" + dir}

	writeInitExistingPolicyAndSettings(
		t,
		dir,
		[]byte("version = 1\n"),
		[]byte("version = 1\n\n[broken]\nx = 1\n"),
	)

	var stderr bytes.Buffer

	status := runHeadlessInit(env, &bytes.Buffer{}, &stderr)
	if status != output.CancelStatus {
		t.Fatalf("status = %d", status)
	}

	if !strings.Contains(stderr.String(), "the settings file is unusable") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func writeInitExistingPolicyAndSettings(t *testing.T, dir string, policy, settings []byte) {
	t.Helper()

	err := os.MkdirAll(dir, 0o700)
	if err != nil {
		t.Fatal(err)
	}

	err = os.WriteFile(filepath.Join(dir, "config.toml"), policy, 0o600)
	if err != nil {
		t.Fatal(err)
	}

	err = os.WriteFile(filepath.Join(dir, "settings.toml"), settings, 0o600)
	if err != nil {
		t.Fatal(err)
	}
}

func readLineMustNotRun(string) (string, error) {
	panic("readLine must not run when updates answer is stored")
}
