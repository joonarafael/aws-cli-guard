package policy

// CLIUpdateDecision is the [cli_update] outcome for one recognized aws update.
type CLIUpdateDecision struct {
	Action Action
	Basis  Basis
}

// EvaluateCLIUpdate applies [cli_update]. prompt and deny both refuse.
// A grant does not satisfy prompt. Callers use this only for a recognized aws update
// whose credential subject resolved.
func EvaluateCLIUpdate(pol Policy) CLIUpdateDecision {
	action := pol.CLIUpdate
	if !knownAction(action) {
		action = ActionDeny
	}

	return CLIUpdateDecision{
		Action: action,
		Basis:  BasisCLIUpdate,
	}
}

// Refuses reports whether [cli_update] blocks execution.
func (d CLIUpdateDecision) Refuses() bool {
	return d.Action != ActionAllow
}
