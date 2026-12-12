package gate_test

import (
	"aws-cli-guard/internal/gate"
	"aws-cli-guard/internal/policy"
	"bytes"
	"strings"
	"testing"
)

const (
	unrecognizedUpdateReason = "the update command is not a recognized form"
	updateSkipReason         = "aws update skips installer signature verification"
	unresolvedSubjectReason  = "the credential subject is unresolved"
	defaultProfileWarning    = "using the default profile"
	updateCommand            = "update"
	updateSkipEnv            = "AWS_CLI_INSTALL_SKIP_SIGNATURE_VERIFICATION"
	updateSkipFlag           = "--skip-signature-verification"
	updateLeftoverToken      = "leftover-token-9f3c"
	updateUnresolvedKey      = "AKIA_CLI_UPDATE_UNRESOLVED"
)

func TestDecideCLIUpdatePromptIgnoresGrant(t *testing.T) {
	t.Parallel()

	env := gateEnv(t)
	writeGatePolicy(t, env, cliUpdatePolicy("prompt", "prompt"))
	writeGateGrants(t, env, currentGrantBody("default"))

	stderr := decideUpdate(t, env, []string{gateProgName, updateCommand})

	assertGateCancel(t, stderr)
	assertContains(t, stderr, policy.ReasonCLIUpdateRefused)
	assertNoUpdateWarning(t, stderr)

	if strings.Contains(stderr, "this profile is not approved") {
		t.Fatalf("profile grant path used: %q", stderr)
	}
}

func TestDecideCLIUpdateAllowSkipsProfilePrompt(t *testing.T) {
	t.Parallel()

	env := gateEnv(t)
	writeGatePolicy(t, env, cliUpdatePolicy("allow", "prompt"))

	var stderr bytes.Buffer

	permitted := gate.Decide([]string{gateProgName, updateCommand}, env, "", &stderr)
	if !permitted {
		t.Fatalf("Decide = false, stderr = %q", stderr.String())
	}

	assertNoUpdateWarning(t, stderr.String())

	if strings.Contains(stderr.String(), "aws-cli-guard: error:") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestDecideCLIUpdateDenyBeatsProfileAllow(t *testing.T) {
	t.Parallel()

	env := append(gateEnv(t), "AWS_CLI_GUARD_LOG=verbose")
	writeGatePolicy(t, env, cliUpdatePolicy("deny", "allow"))

	stderr := decideUpdate(t, env, []string{gateProgName, updateCommand})

	assertGateCancel(t, stderr)
	assertContains(t, stderr, policy.ReasonCLIUpdateRefused)
	assertContains(t, stderr, "cli_update deny")
	assertNoUpdateWarning(t, stderr)
}

func TestDecideCLIUpdateHelpFlagUsesPolicy(t *testing.T) {
	t.Parallel()

	env := gateEnv(t)
	writeGatePolicy(t, env, cliUpdatePolicy("prompt", "allow"))

	stderr := decideUpdate(t, env, []string{gateProgName, updateCommand, "--help"})

	assertGateCancel(t, stderr)
	assertContains(t, stderr, policy.ReasonCLIUpdateRefused)
}

func TestDecideHelpUpdateStaysOnProfilePath(t *testing.T) {
	t.Parallel()

	env := gateEnv(t)
	writeGatePolicy(t, env, cliUpdatePolicy("allow", "prompt"))

	stderr := decideUpdate(t, env, []string{gateProgName, "help", updateCommand})

	assertGateCancel(t, stderr)
	assertContains(t, stderr, "this profile is not approved")
	assertContains(t, stderr, defaultProfileWarning)

	if strings.Contains(stderr, policy.ReasonCLIUpdateRefused) {
		t.Fatalf("help command used cli_update: %q", stderr)
	}
}

func TestDecideCLIUpdateMissingPolicy(t *testing.T) {
	t.Parallel()

	stderr := decideUpdate(t, gateEnv(t), []string{gateProgName, updateCommand})

	assertGateCancel(t, stderr)
	assertContains(t, stderr, policy.ReasonMissing)

	if strings.Contains(stderr, unrecognizedUpdateReason) {
		t.Fatalf("missing policy used the update-form reason: %q", stderr)
	}
}

func TestDecideCLIUpdateBadGlobalStaysOrdinary(t *testing.T) {
	t.Parallel()

	args := []string{gateProgName, updateCommand, "--output", "bogus"}
	stderr := decideUpdate(t, gateEnv(t), args)

	assertGateCancel(t, stderr)
	assertContains(t, stderr, policy.ReasonMissing)

	if strings.Contains(stderr, unrecognizedUpdateReason) {
		t.Fatalf("parse failure used the update-form reason: %q", stderr)
	}
}

func TestDecideCLIUpdateUnresolvedCancels(t *testing.T) {
	t.Parallel()

	env := append(gateEnv(t), "AWS_ACCESS_KEY_ID="+updateUnresolvedKey)
	writeGatePolicy(t, env, cliUpdatePolicy("allow", "allow"))

	stderr := decideUpdate(t, env, []string{gateProgName, updateCommand})

	assertGateCancel(t, stderr)
	assertContains(t, stderr, unresolvedSubjectReason)

	if strings.Contains(stderr, updateUnresolvedKey) {
		t.Fatalf("stderr leaked access key: %q", stderr)
	}
}

func TestDecideCLIUpdateEnvironmentCredentialsAllow(t *testing.T) {
	t.Parallel()

	const secret = "cli-update-secret-token"

	env := append(gateEnv(t),
		"AWS_ACCESS_KEY_ID="+updateUnresolvedKey,
		"AWS_SECRET_ACCESS_KEY="+secret,
	)
	writeGatePolicy(t, env, cliUpdatePolicy("allow", "deny"))

	var stderr bytes.Buffer

	permitted := gate.Decide([]string{gateProgName, updateCommand}, env, "", &stderr)
	if !permitted {
		t.Fatalf("Decide = false, stderr = %q", stderr.String())
	}

	out := stderr.String()
	if strings.Contains(out, updateUnresolvedKey) || strings.Contains(out, secret) {
		t.Fatalf("stderr leaked credentials: %q", out)
	}
}

func decideUpdate(t *testing.T, env []string, args []string) string {
	t.Helper()

	var stderr bytes.Buffer

	permitted := gate.Decide(args, env, "", &stderr)
	if permitted {
		t.Fatal("Decide = true, want false")
	}

	return stderr.String()
}

func assertNoUpdateWarning(t *testing.T, stderr string) {
	t.Helper()

	if strings.Contains(stderr, defaultProfileWarning) {
		t.Fatalf("stderr warned about the default profile: %q", stderr)
	}
}

func cliUpdatePolicy(updateAction, defaultAction string) string {
	return `version = 5

[defaults]
action = "` + defaultAction + `"

[environment]
action = "prompt"

[credential_export]
action = "prompt"

[cli_update]
action = "` + updateAction + `"
`
}
