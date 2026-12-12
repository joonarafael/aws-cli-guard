package gate_test

import (
	"aws-cli-guard/internal/gate"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDecideConsoleLoginWithoutPolicy(t *testing.T) {
	t.Parallel()

	for _, args := range consoleLoginHandoffArgs() {
		t.Run(strings.Join(args[1:], " "), func(t *testing.T) {
			t.Parallel()
			assertConsoleLoginHandoff(t, args)
		})
	}
}

func consoleLoginHandoffArgs() [][]string {
	return [][]string{
		{gateProgName, gateLoginOperation},
		{gateProgName, gateLoginOperation, "--remote"},
		{gateProgName, gateLoginOperation, gateRedirectPortFlag, "8400"},
		{gateProgName, gateLoginOperation, "--redirect-port=8400"},
		{
			gateProgName,
			"--output", "off",
			"--cli-error-format", "json",
			gateLoginOperation,
			"--help",
		},
	}
}

func assertConsoleLoginHandoff(t *testing.T, args []string) {
	t.Helper()

	env := gateEnv(t)

	var stderr bytes.Buffer

	permitted := gate.Decide(args, env, "", &stderr)
	if !permitted {
		t.Fatalf("Decide = false, stderr = %q", stderr.String())
	}

	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}

	grantsPath := filepath.Join(stateDirFromEnv(t, env), "grants.json")

	_, err := os.Stat(grantsPath)
	if err == nil {
		t.Fatal("grants.json must not be created for login handoff")
	}

	if !os.IsNotExist(err) {
		t.Fatalf("Stat grants: %v", err)
	}
}

func TestDecideConsoleLoginDefaultProfileNoWarning(t *testing.T) {
	t.Parallel()

	env := gateEnv(t)

	var stderr bytes.Buffer

	permitted := gate.Decide(
		[]string{gateProgName, gateLoginOperation, gateProfileFlag, "default"},
		env,
		"",
		&stderr,
	)
	if !permitted {
		t.Fatalf("Decide = false, stderr = %q", stderr.String())
	}

	out := stderr.String()
	if strings.Contains(out, "aws-cli-guard: warning:") {
		t.Fatalf("stderr must not warn on default profile for login: %q", out)
	}

	if strings.Contains(out, "aws-cli-guard: error:") {
		t.Fatalf("stderr must not cancel login: %q", out)
	}
}

func TestDecideConsoleLoginDenyPolicyStillPermits(t *testing.T) {
	t.Parallel()

	env := gateEnv(t)
	writeGatePolicy(t, env, denyPolicyBody(gateTestProfile))

	var stderr bytes.Buffer

	permitted := gate.Decide(
		[]string{
			gateProgName,
			gateLoginOperation,
			gateProfileFlag,
			gateTestProfile,
			"--remote",
		},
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
}

func TestDecideConsoleLoginCorruptFilesUnchanged(t *testing.T) {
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
		[]string{gateProgName, gateLoginOperation, gateRedirectPortFlag, "8400"},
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
