package gate_test

import (
	"aws-cli-guard/internal/gate"
	"aws-cli-guard/internal/policy"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const unrecognizedLogoutReason = "the logout command is not a recognized form"

func TestDecideLogoutRecognizedForms(t *testing.T) {
	t.Parallel()

	for _, args := range logoutHandoffArgs() {
		t.Run(strings.Join(args[1:], " "), func(t *testing.T) {
			t.Parallel()
			assertLogoutHandoff(t, args)
		})
	}
}

func logoutHandoffArgs() [][]string {
	return [][]string{
		{gateProgName, gateSSOCommand, gateLogoutOperation},
		{
			gateProgName,
			gateProfileFlag, gateDefaultProfile,
			gateSSOCommand,
			gateLogoutOperation,
			"--endpoint-url", "https://example.invalid",
		},
		{gateProgName, gateLogoutOperation},
		{gateProgName, gateAllFlag, gateLogoutOperation},
		{
			gateProgName,
			gateLogoutOperation,
			gateAllFlag,
			gateProfileFlag, gateTestProfile,
			"--no-verify-ssl",
		},
	}
}

func assertLogoutHandoff(t *testing.T, args []string) {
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
		t.Fatal("grants.json must not be created for logout handoff")
	}

	if !os.IsNotExist(err) {
		t.Fatalf("Stat grants: %v", err)
	}
}

func TestDecideLogoutAmbiguousCancels(t *testing.T) {
	t.Parallel()

	env := gateEnv(t)
	writeGatePolicy(t, env, allowPolicyBody(gateTestProfile))

	for _, args := range logoutAmbiguousArgs() {
		t.Run(strings.Join(args[1:], " "), func(t *testing.T) {
			t.Parallel()
			assertLogoutAmbiguous(t, env, args)
		})
	}
}

func logoutAmbiguousArgs() [][]string {
	return [][]string{
		{gateProgName, gateLogoutOperation, "--foo"},
		{gateProgName, gateSSOCommand, gateLogoutOperation, gateAllFlag},
		{gateProgName, gateLogoutOperation, "--sso-session", "not-a-logout-token"},
		{gateProgName, gateLogoutOperation, "leftover"},
	}
}

func assertLogoutAmbiguous(t *testing.T, env []string, args []string) {
	t.Helper()

	var stderr bytes.Buffer

	caller := append([]string{}, env...)
	caller = append(caller, "AWS_CLI_GUARD_LOG=verbose")

	permitted := gate.Decide(args, caller, "", &stderr)
	if permitted {
		t.Fatal("Decide = true, want false")
	}

	out := stderr.String()
	assertGateCancel(t, out)
	assertContains(t, out, unrecognizedLogoutReason)

	if strings.Contains(out, "not-a-logout-token") {
		t.Fatalf("stderr leaked argv token: %q", out)
	}

	if strings.Contains(out, "outcome:") {
		t.Fatalf("stderr = %q, want no decision block", out)
	}

	if strings.Contains(out, "aws-cli-guard: warning:") {
		t.Fatalf("stderr = %q, want no warning", out)
	}
}

func TestDecideLogoutEmptyProfileUsesPolicyPath(t *testing.T) {
	t.Parallel()

	env := gateEnv(t)

	var stderr bytes.Buffer

	permitted := gate.Decide(
		[]string{gateProgName, gateEmptyProfileFlag, gateLogoutOperation},
		env,
		"",
		&stderr,
	)
	if permitted {
		t.Fatal("Decide = true, want false")
	}

	out := stderr.String()
	assertGateCancel(t, out)
	assertContains(t, out, policy.ReasonMissing)

	if strings.Contains(out, unrecognizedLogoutReason) {
		t.Fatalf("parse failure used the logout-form reason: %q", out)
	}
}
