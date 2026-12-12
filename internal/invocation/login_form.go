package invocation

import "strings"

// consoleLoginRecognized reports whether args is aws login plus only known
// globals, --remote, and --redirect-port. Those two login options are exact
// names and may appear before or after the command token. --remote takes no
// value. --redirect-port takes one integer; the CLI enforces the 1–65535 range
// after handoff.
func consoleLoginRecognized(args []string) bool {
	state := parseState{}
	sawCommand := false

	for index := 1; index < len(args); index++ {
		if state.failed {
			return false
		}

		saw, next, ok := state.acceptConsoleLoginArg(args, index, sawCommand)
		if !ok {
			return false
		}

		if saw {
			sawCommand = true
		}

		index = next
	}

	return sawCommand && !state.failed
}

func (s *parseState) acceptConsoleLoginArg(
	args []string,
	index int,
	sawCommand bool,
) (bool, int, bool) {
	arg := args[index]

	switch {
	case arg == "--":
		return false, index, false
	case strings.HasPrefix(arg, "--"):
		next, ok := s.consumeConsoleLoginOption(args, index)

		return false, next, ok
	case isOptionToken(arg):
		return false, index, false
	case arg == commandLogin && !sawCommand:
		return true, index, true
	default:
		return false, index, false
	}
}

func (s *parseState) consumeConsoleLoginOption(args []string, argIndex int) (int, bool) {
	body := args[argIndex][2:]
	name, explicitValue, hasEquals := strings.Cut(body, "=")
	matched, status := matchGlobalOption(name)

	switch status {
	case matchAmbiguous:
		return argIndex, false
	case matchUnknown:
		return consumeExactLoginOption(args, argIndex, name, explicitValue, hasEquals)
	case matchOK:
		next := s.applyOption(args, argIndex, matched.option, explicitValue, hasEquals)
		if s.failed {
			return argIndex, false
		}

		return next, true
	default:
		return argIndex, false
	}
}

func consumeExactLoginOption(
	args []string,
	argIndex int,
	name string,
	explicitValue string,
	hasEquals bool,
) (int, bool) {
	switch name {
	case optionRemote:
		if hasEquals {
			return argIndex, false
		}

		return argIndex, true
	case optionRedirectPort:
		return consumeRedirectPort(args, argIndex, explicitValue, hasEquals)
	default:
		return argIndex, false
	}
}

// consumeRedirectPort accepts any integer, including values outside 1–65535.
// The real CLI reports that range error after handoff. A non-integer is not
// consumed, so a later word cannot be hidden inside the port value.
func consumeRedirectPort(
	args []string,
	argIndex int,
	explicitValue string,
	hasEquals bool,
) (int, bool) {
	if hasEquals {
		if !validPythonInt(explicitValue) {
			return argIndex, false
		}

		return argIndex, true
	}

	valueIndex := argIndex + 1
	if valueIndex >= len(args) {
		return argIndex, false
	}

	value := args[valueIndex]
	if isOptionToken(value) || !validPythonInt(value) {
		return argIndex, false
	}

	return valueIndex, true
}
