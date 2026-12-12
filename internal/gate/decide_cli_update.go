package gate

import (
	"aws-cli-guard/internal/agent"
	"aws-cli-guard/internal/invocation"
	"aws-cli-guard/internal/output"
	"aws-cli-guard/internal/policy"
	"aws-cli-guard/internal/settings"
	"aws-cli-guard/internal/subject"
	"io"
)

func applyCLIUpdate(
	inv invocation.Invocation,
	subj subject.Subject,
	pol policy.Policy,
	env []string,
	realAWS string,
	level settings.Level,
	caller agent.Context,
	stderr io.Writer,
) bool {
	if !resolvedCLIUpdateSubject(subj) {
		output.Cancel(stderr, reasonUnresolvedSubject)
		writeDecisionEvent(
			stderr,
			level,
			env,
			inv,
			subj,
			caller,
			realAWS,
			"unresolved",
			"",
			"refuse",
		)

		return false
	}

	return finishCLIUpdate(
		policy.EvaluateCLIUpdate(pol),
		inv,
		subj,
		env,
		realAWS,
		level,
		caller,
		stderr,
	)
}

func finishCLIUpdate(
	decision policy.CLIUpdateDecision,
	inv invocation.Invocation,
	subj subject.Subject,
	env []string,
	realAWS string,
	level settings.Level,
	caller agent.Context,
	stderr io.Writer,
) bool {
	profileDecision := policy.Decision(decision)
	if decision.Refuses() {
		output.Cancel(stderr, policy.ReasonCLIUpdateRefused)
		logDecision(
			stderr, level, env, inv, subj, caller, realAWS, profileDecision, "", "refuse",
		)

		return false
	}

	runUpdateHandoff(stderr, env)
	logDecision(
		stderr, level, env, inv, subj, caller, realAWS, profileDecision, "", "allow",
	)

	return true
}

func resolvedCLIUpdateSubject(subj subject.Subject) bool {
	switch subj.Kind {
	case subject.NamedProfile:
		return subj.Name != ""
	case subject.Environment:
		return true
	case subject.Unresolved:
		return false
	default:
		return false
	}
}
