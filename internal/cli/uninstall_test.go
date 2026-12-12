package cli_test

import (
	"aws-cli-guard/internal/cli"
	"aws-cli-guard/internal/output"
	"bytes"
	"testing"
)

const (
	uninstallSubcommand = "uninstall"
	flagPurgeTest       = "--purge"
)

func TestRunUninstallUsage(t *testing.T) {
	t.Parallel()

	cases := [][]string{
		{progName, uninstallSubcommand, flagPrefixTest},
		{progName, uninstallSubcommand, flagPurgeTest, flagPrefixTest, "/tmp/x"},
		{progName, uninstallSubcommand, "extra"},
	}

	for _, args := range cases {
		var stderr bytes.Buffer

		status := cli.Dispatch(args, nil, &bytes.Buffer{}, &stderr, nil)
		if status != output.CancelStatus {
			t.Fatalf("args %v: status = %d", args, status)
		}
	}
}
