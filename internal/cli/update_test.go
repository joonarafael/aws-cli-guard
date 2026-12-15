package cli_test

import (
	"aws-cli-guard/internal/cli"
	"aws-cli-guard/internal/output"
	"bytes"
	"strings"
	"testing"
)

const (
	updateSubcommand = "update"
	updateUsage      = "usage: aws-guard update [--prefix dir] [--version X.Y.Z]"
)

func TestRunUpdateUsageInvalidArgs(t *testing.T) {
	t.Parallel()

	cases := [][]string{
		{progName, updateSubcommand, cliExtraArg},
		{progName, updateSubcommand, flagPrefixTest},
		{progName, updateSubcommand, "--prefix=/tmp/x"},
		{progName, updateSubcommand, flagVersionTest},
		{progName, updateSubcommand, flagVersionTest, "v0.3.0"},
		{progName, updateSubcommand, flagVersionTest, "0.3.0", flagPrefixTest, "/tmp/x"},
	}

	for _, args := range cases {
		t.Run(strings.Join(args[2:], "_"), func(t *testing.T) {
			t.Parallel()

			var stderr bytes.Buffer

			status := cli.Run(args, nil, &bytes.Buffer{}, &stderr)
			if status != output.CancelStatus {
				t.Fatalf("status = %d, want %d", status, output.CancelStatus)
			}

			want := "aws-cli-guard: error: " + updateUsage
			if !strings.Contains(stderr.String(), want) {
				t.Fatalf("stderr = %q, want %q", stderr.String(), want)
			}
		})
	}
}

func TestRunUpdateRejectsDevBuild(t *testing.T) {
	t.Parallel()

	var stdout, stderr bytes.Buffer

	status := cli.Run(
		[]string{progName, updateSubcommand},
		nil,
		&stdout,
		&stderr,
	)
	if status != output.CancelStatus {
		t.Fatalf("status = %d, want %d", status, output.CancelStatus)
	}

	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}

	if !strings.Contains(stderr.String(), "not a release X.Y.Z") {
		t.Fatalf("stderr = %q, want stamp error", stderr.String())
	}

	if !strings.Contains(stderr.String(), "install.sh --version X.Y.Z") {
		t.Fatalf("stderr = %q, want reinstall guide", stderr.String())
	}
}

func TestRunUpdateDevExplicitVersionStillStops(t *testing.T) {
	t.Parallel()

	var stderr bytes.Buffer

	status := cli.Run(
		[]string{progName, updateSubcommand, flagVersionTest, "0.3.0"},
		nil,
		&bytes.Buffer{},
		&stderr,
	)
	if status != output.CancelStatus {
		t.Fatalf("status = %d, want %d", status, output.CancelStatus)
	}

	if !strings.Contains(stderr.String(), "install.sh --version X.Y.Z") {
		t.Fatalf("stderr = %q, want reinstall guide", stderr.String())
	}
}
