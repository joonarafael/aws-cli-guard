package invocation

const (
	commandLogout   = "logout"
	operationLogout = "logout"
	optionAll       = "all"
)

// LogoutDisposition is how an invocation is treated before policy load.
type LogoutDisposition int

const (
	// LogoutOrdinary follows the guarded path, including a failed parse.
	LogoutOrdinary LogoutDisposition = iota
	// LogoutHandoff is a recognized logout form. Policy files are not loaded.
	LogoutHandoff
	// LogoutAmbiguous is an aws logout form this build does not recognize.
	// The caller cancels before loading policy files.
	LogoutAmbiguous
)

// IsLogout reports whether inv is aws logout or aws sso logout.
// A parsed command is not by itself a recognized handoff form.
func (inv Invocation) IsLogout() bool {
	if !inv.OK {
		return false
	}

	if inv.Command == commandLogout {
		return true
	}

	return inv.Command == commandSSO && inv.Operation == operationLogout
}

// ClassifyLogout reports whether args hand off, cancel, or follow the guarded path.
// A failed parse is LogoutOrdinary so the existing cancellation path stays in place.
// aws sso logout is a handoff when every other argument is a known global.
// aws logout is a handoff when every other argument is a known global or --all.
// Any other logout shape is LogoutAmbiguous.
func ClassifyLogout(args []string) LogoutDisposition {
	inv := Parse(args)
	if !inv.OK {
		return LogoutOrdinary
	}

	if logoutRecognized(args) {
		return LogoutHandoff
	}

	if inv.IsLogout() {
		return LogoutAmbiguous
	}

	return LogoutOrdinary
}
