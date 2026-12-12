package policy_test

import (
	"aws-cli-guard/internal/policy"
	"testing"
)

func TestLoadVersion4RejectsCLIUpdateSection(t *testing.T) {
	t.Parallel()

	env := configDirEnv(t)
	writePolicy(t, env, `version = 4

[defaults]
action = "allow"

[cli_update]
action = "allow"
`)

	_, err := policy.Load(env)
	if err == nil {
		t.Fatal("expected error")
	}

	assertPolicyInvalidKey(t, err, "cli_update")
}

func TestLoadVersion5MissingSectionIsPrompt(t *testing.T) {
	t.Parallel()

	env := configDirEnv(t)
	writePolicy(t, env, `version = 5

[defaults]
action = "allow"
`)

	got, err := policy.Load(env)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if got.Version != 5 || got.CLIUpdate != policy.ActionPrompt {
		t.Fatalf("policy: %+v", got)
	}
}

func TestLoadVersion5Allow(t *testing.T) {
	t.Parallel()

	env := configDirEnv(t)
	writePolicy(t, env, `version = 5

[cli_update]
action = "allow"
`)

	got, err := policy.Load(env)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if got.CLIUpdate != policy.ActionAllow {
		t.Fatalf("CLIUpdate = %q", got.CLIUpdate)
	}
}

func TestLoadCLIUpdateInvalidActionOmitsValue(t *testing.T) {
	t.Parallel()

	env := configDirEnv(t)
	writePolicy(t, env, `version = 5

[cli_update]
action = "`+fixtureSecret+`"
`)

	_, err := policy.Load(env)
	if err == nil {
		t.Fatal("expected error")
	}

	assertPolicyInvalidKey(t, err, "cli_update.action")
	assertNoSecretInError(t, err)
}

func TestLoadCLIUpdateSectionWithoutAction(t *testing.T) {
	t.Parallel()

	env := configDirEnv(t)
	writePolicy(t, env, `version = 5

[cli_update]
`)

	_, err := policy.Load(env)
	if err == nil {
		t.Fatal("expected error")
	}

	assertPolicyInvalidKey(t, err, "cli_update.action")
}

func TestReasonCLIUpdateRefused(t *testing.T) {
	t.Parallel()

	const want = "aws update is refused until cli_update action is allow"
	if policy.ReasonCLIUpdateRefused != want {
		t.Fatalf("ReasonCLIUpdateRefused = %q, want %q", policy.ReasonCLIUpdateRefused, want)
	}
}

func TestEvaluateCLIUpdate(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name        string
		action      policy.Action
		wantRefuses bool
	}{
		{name: "action allow", action: policy.ActionAllow, wantRefuses: false},
		{name: "action prompt", action: policy.ActionPrompt, wantRefuses: true},
		{name: "action deny", action: policy.ActionDeny, wantRefuses: true},
		{name: "unknown action", action: policy.Action("maybe"), wantRefuses: true},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			pol := policyWithDefault(policy.ActionAllow)
			pol.CLIUpdate = testCase.action

			got := policy.EvaluateCLIUpdate(pol)
			if got.Basis != policy.BasisCLIUpdate {
				t.Fatalf("Basis = %s", got.Basis.Label())
			}

			if testCase.action == policy.Action("maybe") {
				if got.Action != policy.ActionDeny {
					t.Fatalf("Action = %q, want deny", got.Action)
				}
			} else if got.Action != testCase.action {
				t.Fatalf("Action = %q, want %q", got.Action, testCase.action)
			}

			if got.Refuses() != testCase.wantRefuses {
				t.Fatalf("Refuses() = %v, want %v", got.Refuses(), testCase.wantRefuses)
			}
		})
	}
}
