package cli_test

import (
	"aws-cli-guard/internal/cli"
	"bytes"
	"testing"
)

const explainV4Prefix = `version = 4

[defaults]
action = "prompt"

[environment]
action = "prompt"

[credential_export]
action = "prompt"

`

func TestRunPolicyExplainMarkersOffOmitsAgentLines(t *testing.T) {
	t.Parallel()

	env := policyTestEnv(t)
	writePolicyFile(t, env, explainV4Prefix+`[agents.detection]
environment_markers = false

[profiles.production-admin]
action = "deny"
`, 0o600)

	out := explainProfile(t, env, policyTestProfile)
	assertStdoutContains(t, out, "aws-cli-guard: action: deny\n")
	assertStdoutContains(t, out, "aws-cli-guard: precedence: profile\n")
	assertStdoutContains(t, out, "aws-cli-guard: grant: not used\n")
	assertStdoutContains(t, out, "aws-cli-guard: environment_markers: false\n")
	assertStdoutNotContains(t, out, "agent_action:")
	assertStdoutNotContains(t, out, "agent_precedence:")
	assertStdoutNotContains(t, out, "agent_grant:")
	assertDetailOrder(
		t,
		out,
		"precedence:",
		"grant:",
		"credential_export:",
		"environment_markers:",
	)
}

func TestRunPolicyExplainAgentRuleForOtherProfile(t *testing.T) {
	t.Parallel()

	env := policyTestEnv(t)
	writePolicyFile(t, env, explainV4Prefix+`[agents.detection]
environment_markers = true

[profiles.production-admin]
action = "allow"

[agents.profiles.dev-readonly]
action = "deny"
`, 0o600)

	out := explainProfile(t, env, policyTestProfile)
	assertStdoutContains(t, out, "aws-cli-guard: precedence: profile\n")
	assertStdoutContains(t, out, "aws-cli-guard: environment_markers: true\n")
	assertStdoutNotContains(t, out, "agent_action:")
	assertStdoutNotContains(t, out, "agent_precedence:")
	assertStdoutNotContains(t, out, "agent_grant:")

	other := explainProfile(t, env, policyTestProfileDev)
	assertStdoutContains(t, other, "aws-cli-guard: action: prompt\n")
	assertStdoutContains(t, other, "aws-cli-guard: basis: defaults\n")
	assertStdoutContains(t, other, "aws-cli-guard: precedence: defaults\n")
	assertStdoutContains(t, other, "aws-cli-guard: grant: required\n")
	assertStdoutContains(t, other, "aws-cli-guard: agent_action: deny\n")
	assertStdoutContains(t, other, "aws-cli-guard: agent_basis: agents.profile\n")
	assertStdoutContains(t, other, "aws-cli-guard: agent_precedence: agents.profile\n")
	assertStdoutContains(t, other, "aws-cli-guard: agent_grant: not used\n")
}

func TestRunPolicyExplainAgentDefaultChangesGrant(t *testing.T) {
	t.Parallel()

	env := policyTestEnv(t)
	writePolicyFile(t, env, explainV4Prefix+`[agents.detection]
environment_markers = true

[profiles.production-admin]
action = "allow"

[agents]
default = "prompt"
`, 0o600)

	out := explainProfile(t, env, policyTestProfile)
	assertStdoutContains(t, out, "aws-cli-guard: action: allow\n")
	assertStdoutContains(t, out, "aws-cli-guard: precedence: profile\n")
	assertStdoutContains(t, out, "aws-cli-guard: grant: not used\n")
	assertStdoutContains(t, out, "aws-cli-guard: agent_action: prompt\n")
	assertStdoutContains(t, out, "aws-cli-guard: agent_basis: agents.default\n")
	assertStdoutContains(t, out, "aws-cli-guard: agent_precedence: agents.default\n")
	assertStdoutContains(t, out, "aws-cli-guard: agent_grant: required\n")
	assertDetailOrder(
		t,
		out,
		"grant:",
		"environment_markers:",
		"agent_action:",
		"agent_precedence:",
		"agent_grant:",
	)
}

func TestRunPolicyExplainAgentDefaultOverridesDefaults(t *testing.T) {
	t.Parallel()

	env := policyTestEnv(t)
	writePolicyFile(t, env, explainV4Prefix+`[agents.detection]
environment_markers = true

[agents]
default = "allow"
`, 0o600)

	out := explainProfile(t, env, "other-profile")
	assertStdoutContains(t, out, "aws-cli-guard: action: prompt\n")
	assertStdoutContains(t, out, "aws-cli-guard: basis: defaults\n")
	assertStdoutContains(t, out, "aws-cli-guard: precedence: defaults\n")
	assertStdoutContains(t, out, "aws-cli-guard: grant: required\n")
	assertStdoutContains(t, out, "aws-cli-guard: agent_action: allow\n")
	assertStdoutContains(t, out, "aws-cli-guard: agent_precedence: agents.default\n")
	assertStdoutContains(t, out, "aws-cli-guard: agent_grant: not used\n")
}

func explainProfile(t *testing.T, env []string, profile string) string {
	t.Helper()

	var stdout bytes.Buffer

	var stderr bytes.Buffer

	status := cli.Dispatch(
		[]string{progName, policySubcommand, policyExplainSub, profile},
		env,
		&stdout,
		&stderr,
		panicIfConfirm,
	)
	if status != 0 {
		t.Fatalf("status = %d, stderr = %q", status, stderr.String())
	}

	return stdout.String()
}
