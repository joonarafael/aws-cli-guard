package invocation

import "strings"

// logoutRecognized reports whether args is aws sso logout plus known globals, or
// aws logout plus known globals and --all. --all is an exact flag with no value
// and is accepted only for top-level aws logout. Known globals and --all may
// appear before or after the command tokens.
func logoutRecognized(args []string) bool {
	state := parseState{}
	scan := logoutScan{}

	for index := 1; index < len(args); index++ {
		if state.failed {
			return false
		}

		next, ok := state.acceptLogoutArg(args, index, &scan)
		if !ok {
			return false
		}

		index = next
	}

	return scan.recognized() && !state.failed
}

type logoutScan struct {
	sawSSO    bool
	sawLogout bool
	sawAll    bool
}

func (s logoutScan) recognized() bool {
	if !s.sawLogout {
		return false
	}

	if s.sawSSO && s.sawAll {
		return false
	}

	return true
}

func (s *parseState) acceptLogoutArg(args []string, index int, scan *logoutScan) (int, bool) {
	arg := args[index]

	switch {
	case arg == "--":
		return index, false
	case strings.HasPrefix(arg, "--"):
		return s.consumeLogoutOption(args, index, scan)
	case isOptionToken(arg):
		return index, false
	case arg == commandSSO && !scan.sawSSO && !scan.sawLogout:
		scan.sawSSO = true

		return index, true
	case arg == commandLogout && !scan.sawLogout:
		scan.sawLogout = true

		return index, true
	default:
		return index, false
	}
}

func (s *parseState) consumeLogoutOption(
	args []string,
	argIndex int,
	scan *logoutScan,
) (int, bool) {
	body := args[argIndex][2:]
	name, explicitValue, hasEquals := strings.Cut(body, "=")
	matched, status := matchGlobalOption(name)

	switch status {
	case matchAmbiguous:
		return argIndex, false
	case matchUnknown:
		return consumeExactAll(argIndex, name, hasEquals, scan)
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

func consumeExactAll(argIndex int, name string, hasEquals bool, scan *logoutScan) (int, bool) {
	if name != optionAll || hasEquals {
		return argIndex, false
	}

	scan.sawAll = true

	return argIndex, true
}
