package gate_test

import (
	"aws-cli-guard/internal/gate"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDecideLogoutDefaultProfileNoWarning(t *testing.T) {
	t.Parallel()

	env := gateEnv(t)

	var stderr bytes.Buffer

	permitted := gate.Decide(
		[]string{gateProgName, gateLogoutOperation, gateProfileFlag, gateDefaultProfile},
		env,
		"",
		&stderr,
	)
	if !permitted {
		t.Fatalf("Decide = false, stderr = %q", stderr.String())
	}

	out := stderr.String()
	if strings.Contains(out, "aws-cli-guard: warning:") {
		t.Fatalf("stderr must not warn on default profile for logout: %q", out)
	}

	if strings.Contains(out, "aws-cli-guard: error:") {
		t.Fatalf("stderr must not cancel logout: %q", out)
	}
}

func TestDecideLogoutVerboseHandoff(t *testing.T) {
	t.Parallel()

	env := append(gateEnv(t), "AWS_CLI_GUARD_LOG=verbose")

	var stderr bytes.Buffer

	permitted := gate.Decide(
		[]string{gateProgName, gateSSOCommand, gateLogoutOperation},
		env,
		"",
		&stderr,
	)
	if !permitted {
		t.Fatalf("Decide = false, stderr = %q", stderr.String())
	}

	out := stderr.String()
	assertContains(t, out, "outcome: logout handoff")

	if strings.Contains(out, "aws-cli-guard: error:") {
		t.Fatalf("stderr must not cancel logout: %q", out)
	}
}

func TestDecideLogoutCorruptFilesUnchanged(t *testing.T) {
	t.Parallel()

	env := gateEnv(t)
	writeGatePolicy(t, env, "not valid toml\n")
	writeGateGrants(t, env, "{not json")

	policyPath := policyPathFromEnv(t, env)
	grantsPath := filepath.Join(stateDirFromEnv(t, env), "grants.json")

	policyBefore, err := os.ReadFile(policyPath)
	if err != nil {
		t.Fatalf("ReadFile policy: %v", err)
	}

	grantsBefore, err := os.ReadFile(grantsPath)
	if err != nil {
		t.Fatalf("ReadFile grants: %v", err)
	}

	var stderr bytes.Buffer

	permitted := gate.Decide(
		[]string{gateProgName, gateLogoutOperation, gateAllFlag},
		env,
		"",
		&stderr,
	)
	if !permitted {
		t.Fatalf("Decide = false, stderr = %q", stderr.String())
	}

	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}

	policyAfter, err := os.ReadFile(policyPath)
	if err != nil {
		t.Fatalf("ReadFile policy after: %v", err)
	}

	if string(policyAfter) != string(policyBefore) {
		t.Fatal("corrupt policy file was modified")
	}

	grantsAfter, err := os.ReadFile(grantsPath)
	if err != nil {
		t.Fatalf("ReadFile grants after: %v", err)
	}

	if string(grantsAfter) != string(grantsBefore) {
		t.Fatal("corrupt grants file was modified")
	}
}
