package cli_test

import (
	"aws-cli-guard/internal/cli"
	"aws-cli-guard/internal/complete"
	"aws-cli-guard/internal/output"
	"bytes"
	"strings"
	"testing"
)

func TestDispatchCompletionMode(t *testing.T) {
	t.Parallel()

	env := []string{
		complete.EnvKey + "=" + complete.EnvValue,
		"COMP_LINE=aws-guard pol",
		"COMP_POINT=12",
	}

	var stdout, stderr bytes.Buffer

	status := cli.Run([]string{progName}, env, &stdout, &stderr)
	if status != 0 {
		t.Fatalf("status = %d", status)
	}

	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q", stderr.String())
	}

	if !strings.Contains(stdout.String(), "policy\n") {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestDispatchWithoutCompletionEnvRunsAllow(t *testing.T) {
	t.Parallel()

	env := []string{"COMP_LINE=aws-guard allow"}

	status := cli.Run([]string{progName, "allow"}, env, &bytes.Buffer{}, &bytes.Buffer{})
	if status == 0 {
		t.Fatal("want cancellation without full allow args")
	}

	if status != output.CancelStatus {
		t.Fatalf("status = %d", status)
	}
}
