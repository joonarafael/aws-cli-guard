package invocation

const (
	commandSSO         = "sso"
	commandLogin       = "login"
	operationLogin     = "login"
	optionRemote       = "remote"
	optionRedirectPort = "redirect-port"
)

// LoginDisposition is how an invocation is treated before policy load.
type LoginDisposition int

const (
	// LoginOrdinary follows the guarded path, including a failed parse.
	LoginOrdinary LoginDisposition = iota
	// LoginHandoff is a recognized login form. Policy files are not loaded.
	LoginHandoff
	// LoginAmbiguous is an aws login form this build does not recognize.
	// The caller cancels before loading policy files.
	LoginAmbiguous
)

// IsLogin reports whether inv is aws sso login.
// Top-level aws login is reported by ClassifyLogin.
func (inv Invocation) IsLogin() bool {
	return inv.OK && inv.Command == commandSSO && inv.Operation == operationLogin
}

// ClassifyLogin reports whether args hand off, cancel, or follow the guarded path.
// A failed parse is LoginOrdinary so the existing cancellation path stays in place.
// aws sso login is a handoff. aws login is a handoff when every other argument is a
// known global, --remote, or --redirect-port with an integer value. Any other aws login
// shape is LoginAmbiguous.
func ClassifyLogin(args []string) LoginDisposition {
	inv := Parse(args)
	if !inv.OK {
		return LoginOrdinary
	}

	if inv.IsLogin() || consoleLoginRecognized(args) {
		return LoginHandoff
	}

	if inv.Command == commandLogin {
		return LoginAmbiguous
	}

	return LoginOrdinary
}
