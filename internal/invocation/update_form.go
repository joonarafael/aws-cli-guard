package invocation

import "strings"

// cliUpdateRecognized reports whether args is aws update plus only known globals.
// Command options such as --skip-signature-verification are not globals, so they
// are not recognized. Known globals may appear before or after the command token.
func cliUpdateRecognized(args []string) bool {
	state := parseState{}
	sawCommand := false

	for index := 1; index < len(args); index++ {
		if state.failed {
			return false
		}

		saw, next, ok := state.acceptCLIUpdateArg(args, index, sawCommand)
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

func (s *parseState) acceptCLIUpdateArg(
	args []string,
	index int,
	sawCommand bool,
) (bool, int, bool) {
	arg := args[index]

	switch {
	case arg == "--":
		return false, index, false
	case strings.HasPrefix(arg, "--"):
		next, ok := s.consumeCLIUpdateOption(args, index)

		return false, next, ok
	case isOptionToken(arg):
		return false, index, false
	case arg == commandUpdate && !sawCommand:
		return true, index, true
	default:
		return false, index, false
	}
}

func (s *parseState) consumeCLIUpdateOption(args []string, argIndex int) (int, bool) {
	body := args[argIndex][2:]
	name, explicitValue, hasEquals := strings.Cut(body, "=")
	matched, status := matchGlobalOption(name)

	switch status {
	case matchAmbiguous, matchUnknown:
		return argIndex, false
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
