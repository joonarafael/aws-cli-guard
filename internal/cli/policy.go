package cli

import (
	"aws-cli-guard/internal/grants"
	"aws-cli-guard/internal/output"
	"aws-cli-guard/internal/policy"
	"aws-cli-guard/internal/subject"
	"io"
	"sort"
	"strconv"
)

const (
	policyCommand          = "policy"
	policySubList          = "list"
	policySubExplain       = "explain"
	policyMinArgsWithSub   = 3
	policyListArgsExact    = 3
	policyExplainArgsExact = 4
	reasonPolicyUsage      = "usage: aws-guard policy list|explain <profile>"
)

func runPolicy(args []string, env []string, stdout, stderr io.Writer) int {
	if len(args) < policyMinArgsWithSub {
		output.Error(stderr, reasonPolicyUsage)

		return output.CancelStatus
	}

	switch args[2] {
	case policySubList:
		return runPolicyList(args, env, stdout, stderr)
	case policySubExplain:
		return runPolicyExplain(args, env, stdout, stderr)
	default:
		output.Error(stderr, reasonPolicyUsage)

		return output.CancelStatus
	}
}

func runPolicyList(args []string, env []string, stdout, stderr io.Writer) int {
	if len(args) != policyListArgsExact {
		output.Error(stderr, reasonPolicyUsage)

		return output.CancelStatus
	}

	pol, status := loadPolicyForCLI(env, stderr)
	if status != 0 {
		return status
	}

	writePolicyList(stdout, pol)

	return 0
}

func writePolicyList(stdout io.Writer, pol policy.Policy) {
	output.Detail(stdout, "version: "+strconv.Itoa(pol.Version))
	output.Detail(stdout, "defaults: "+string(pol.DefaultAction))

	envDecision := policy.Evaluate(pol, subject.Subject{
		Kind: subject.Environment, Name: "", Reason: "",
	})
	output.Detail(stdout, "environment: "+string(envDecision.Action))
	output.Detail(stdout, "environment_basis: "+envDecision.Basis.Label())
	output.Detail(stdout, "credential_export: "+string(pol.CredentialExport))
	output.Detail(stdout, "cli_update: "+string(pol.CLIUpdate))

	if pol.HasEnvironmentMarkers {
		output.Detail(stdout, "environment_markers: "+strconv.FormatBool(pol.EnvironmentMarkers))
	}

	if pol.HasAgentDefault {
		output.Detail(stdout, "agents_default: "+string(pol.AgentDefault))
	}

	agentNames := make([]string, 0, len(pol.AgentProfiles))
	for name := range pol.AgentProfiles {
		agentNames = append(agentNames, name)
	}

	sort.Strings(agentNames)

	for _, name := range agentNames {
		output.Detail(stdout, "agent_profile: "+name)
		output.Detail(stdout, "agent_action: "+string(pol.AgentProfiles[name]))
	}

	names := make([]string, 0, len(pol.Profiles))
	for name := range pol.Profiles {
		names = append(names, name)
	}

	sort.Strings(names)

	for _, name := range names {
		prof := pol.Profiles[name]
		output.Detail(stdout, "profile: "+name)
		output.Detail(stdout, "action: "+string(prof.Action))

		if prof.HasApprovalTTL {
			output.Detail(stdout, "approval_ttl: "+prof.ApprovalTTL.String())
		}
	}
}

func runPolicyExplain(args []string, env []string, stdout, stderr io.Writer) int {
	if len(args) != policyExplainArgsExact {
		output.Error(stderr, reasonPolicyUsage)

		return output.CancelStatus
	}

	profile := args[3]
	if profile == "" || profile[0] == '-' {
		output.Error(stderr, reasonPolicyUsage)

		return output.CancelStatus
	}

	if !validProfileName(profile) {
		output.Error(stderr, reasonProfileInvalid)

		return output.CancelStatus
	}

	pol, status := loadPolicyForCLI(env, stderr)
	if status != 0 {
		return status
	}

	writePolicyExplain(stdout, env, pol, profile)

	return 0
}

func writePolicyExplain(stdout io.Writer, env []string, pol policy.Policy, profile string) {
	output.Detail(stdout, "profile: "+profile)

	source, err := grants.Fingerprint(env, profile)
	if err == nil {
		for _, line := range grants.IdentityLines(source) {
			output.Detail(stdout, line)
		}
	}

	subj := subject.Subject{Kind: subject.NamedProfile, Name: profile, Reason: ""}
	decision := policy.Evaluate(pol, subj)

	output.Detail(stdout, "action: "+string(decision.Action))
	output.Detail(stdout, "basis: "+decision.Basis.Label())
	output.Detail(stdout, "precedence: "+decision.Basis.Label())

	prof, hasProf := pol.Profiles[profile]
	if hasProf && prof.HasApprovalTTL {
		output.Detail(stdout, "approval_ttl: "+prof.ApprovalTTL.String())
	}

	writeGrantRequirement(stdout, "grant", decision.Action)
	output.Detail(stdout, "credential_export: "+string(pol.CredentialExport))
	output.Detail(stdout, "cli_update: "+string(pol.CLIUpdate))
	writeExplainMarkers(stdout, pol)

	agentDecision := policy.EvaluateForCaller(pol, subj, true)
	if policy.IsAgentBasis(agentDecision.Basis) {
		writeAgentExplain(stdout, agentDecision)
	}
}

func writeExplainMarkers(stdout io.Writer, pol policy.Policy) {
	if !pol.HasEnvironmentMarkers {
		return
	}

	output.Detail(stdout, "environment_markers: "+strconv.FormatBool(pol.EnvironmentMarkers))
}

func writeAgentExplain(stdout io.Writer, decision policy.Decision) {
	output.Detail(stdout, "agent_action: "+string(decision.Action))
	output.Detail(stdout, "agent_basis: "+decision.Basis.Label())
	output.Detail(stdout, "agent_precedence: "+decision.Basis.Label())
	writeGrantRequirement(stdout, "agent_grant", decision.Action)
}

func writeGrantRequirement(stdout io.Writer, key string, action policy.Action) {
	if action == policy.ActionPrompt {
		output.Detail(stdout, key+": required")

		return
	}

	output.Detail(stdout, key+": not used")
}
