package gate_test

import (
	"aws-cli-guard/internal/gate"
	"aws-cli-guard/internal/policy"
	"bytes"
	"strings"
	"testing"
)

const unrecognizedLoginReason = "the login command is not a recognized form"

func TestDecideConsoleLoginAmbiguousCancels(t *testing.T) {
	t.Parallel()

	env := gateEnv(t)
	writeGatePolicy(t, env, allowPolicyBody(gateTestProfile))

	for _, args := range consoleLoginAmbiguousArgs() {
		t.Run(strings.Join(args[1:], " "), func(t *testing.T) {
			t.Parallel()
			assertConsoleLoginAmbiguous(t, env, args)
		})
	}
}

func consoleLoginAmbiguousArgs() [][]string {
	return [][]string{
		{gateProgName, gateLoginOperation, "help"},
		{gateProgName, gateLoginOperation, "--remote=true"},
		{gateProgName, gateLoginOperation, "--foo"},
		{
			gateProgName,
			gateProfileFlag,
			gateTestProfile,
			gateLoginOperation,
			gateRedirectPortFlag,
			"not-an-integer-token",
		},
	}
}

func assertConsoleLoginAmbiguous(t *testing.T, env []string, args []string) {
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
	assertContains(t, out, unrecognizedLoginReason)

	if strings.Contains(out, "not-an-integer-token") {
		t.Fatalf("stderr leaked argv token: %q", out)
	}

	if strings.Contains(out, "outcome:") {
		t.Fatalf("stderr = %q, want no decision block", out)
	}

	if strings.Contains(out, "aws-cli-guard: warning:") {
		t.Fatalf("stderr = %q, want no warning", out)
	}
}

func TestDecideConsoleLoginEmptyProfileUsesPolicyPath(t *testing.T) {
	t.Parallel()

	env := gateEnv(t)

	var stderr bytes.Buffer

	permitted := gate.Decide(
		[]string{gateProgName, "--profile=", gateLoginOperation},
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

	if strings.Contains(out, unrecognizedLoginReason) {
		t.Fatalf("parse failure used the login-form reason: %q", out)
	}
}

func TestDecideSignupAndLogoutStayGuarded(t *testing.T) {
	t.Parallel()

	t.Run("signup", func(t *testing.T) {
		t.Parallel()
		assertSignupStaysGuarded(t)
	})

	for _, args := range [][]string{
		{gateProgName, gateLogoutOperation},
		{gateProgName, gateLogoutOperation, gateAllFlag},
	} {
		t.Run(strings.Join(args[1:], " "), func(t *testing.T) {
			t.Parallel()
			assertLogoutHandoff(t, args)
		})
	}
}

func assertSignupStaysGuarded(t *testing.T) {
	t.Helper()

	env := gateEnv(t)

	var stderr bytes.Buffer

	permitted := gate.Decide([]string{gateProgName, "signup"}, env, "", &stderr)
	if permitted {
		t.Fatal("Decide = true, want false")
	}

	out := stderr.String()
	assertGateCancel(t, out)
	assertContains(t, out, policy.ReasonMissing)

	if strings.Contains(out, unrecognizedLoginReason) {
		t.Fatalf("guarded command used the login-form reason: %q", out)
	}

	if strings.Contains(out, unrecognizedLogoutReason) {
		t.Fatalf("guarded command used the logout-form reason: %q", out)
	}
}

func TestDecideConsoleLoginVerboseHandoff(t *testing.T) {
	t.Parallel()

	env := append(gateEnv(t), "AWS_CLI_GUARD_LOG=verbose")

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

	out := stderr.String()
	assertContains(t, out, "outcome: login handoff")

	if strings.Contains(out, "aws-cli-guard: error:") {
		t.Fatalf("stderr must not cancel login: %q", out)
	}
}
