package gate_test

import (
	"aws-cli-guard/internal/gate"
	"aws-cli-guard/internal/policy"
	"bytes"
	"strings"
	"testing"
)

func TestDecideCLIUpdateUnrecognizedBeforePolicy(t *testing.T) {
	t.Parallel()

	args := []string{gateProgName, updateCommand, updateLeftoverToken}
	stderr := decideUpdate(t, gateEnv(t), args)

	assertGateCancel(t, stderr)
	assertContains(t, stderr, unrecognizedUpdateReason)

	if strings.Contains(stderr, policy.ReasonMissing) {
		t.Fatalf("unrecognized form loaded policy: %q", stderr)
	}

	if strings.Contains(stderr, updateLeftoverToken) || strings.Contains(stderr, "outcome:") {
		t.Fatalf("stderr = %q", stderr)
	}
}

func TestDecideCLIUpdateSkipFlagIsUnrecognized(t *testing.T) {
	t.Parallel()

	args := []string{gateProgName, updateCommand, updateSkipFlag}
	stderr := decideUpdate(t, gateEnv(t), args)

	assertGateCancel(t, stderr)
	assertContains(t, stderr, unrecognizedUpdateReason)

	if strings.Contains(stderr, updateSkipReason) {
		t.Fatalf("flag used the environment reason: %q", stderr)
	}
}

func TestDecideCLIUpdateSkipEnvBeforePolicy(t *testing.T) {
	t.Parallel()

	env := append(gateEnv(t), updateSkipEnv+"=TRUE")
	stderr := decideUpdate(t, env, []string{gateProgName, updateCommand})

	assertGateCancel(t, stderr)
	assertContains(t, stderr, updateSkipReason)

	if strings.Contains(stderr, policy.ReasonMissing) || strings.Contains(stderr, "TRUE") {
		t.Fatalf("stderr = %q", stderr)
	}
}

func TestDecideCLIUpdateEnvOneDoesNotSkip(t *testing.T) {
	t.Parallel()

	env := append(gateEnv(t), updateSkipEnv+"=1")
	writeGatePolicy(t, env, cliUpdatePolicy("allow", "prompt"))

	var stderr bytes.Buffer

	permitted := gate.Decide([]string{gateProgName, updateCommand}, env, "", &stderr)
	if !permitted {
		t.Fatalf("Decide = false, stderr = %q", stderr.String())
	}
}

func TestDecideCLIUpdateEnvFalseUsesPolicy(t *testing.T) {
	t.Parallel()

	env := append(gateEnv(t), updateSkipEnv+"=false")
	writeGatePolicy(t, env, cliUpdatePolicy("prompt", "allow"))

	stderr := decideUpdate(t, env, []string{gateProgName, updateCommand})

	assertGateCancel(t, stderr)
	assertContains(t, stderr, policy.ReasonCLIUpdateRefused)

	if strings.Contains(stderr, updateSkipReason) {
		t.Fatalf("false value skipped verification: %q", stderr)
	}
}

func TestDecideAgentDenyBeforeCLIUpdateAllow(t *testing.T) {
	t.Parallel()

	env := append(gateEnv(t), "CURSOR_AGENT=1")
	writeGatePolicy(t, env, `version = 5

[defaults]
action = "allow"

[credential_export]
action = "allow"

[cli_update]
action = "allow"

[agents.detection]
environment_markers = true

[agents.profiles.default]
action = "deny"
`)

	stderr := decideUpdate(t, env, []string{gateProgName, updateCommand})

	assertGateCancel(t, stderr)
	assertContains(t, stderr, "default is denied for recognized agents")

	if strings.Contains(stderr, policy.ReasonCLIUpdateRefused) {
		t.Fatalf("agent deny fell through to cli_update: %q", stderr)
	}
}
