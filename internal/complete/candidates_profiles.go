package complete

import "strings"

func candidatesAllow(rest []string, prefix string, completingNewWord bool, env []string) []string {
	if len(rest) == 0 {
		return matchPrefix(loadProfileNames(env), prefix)
	}

	if rest[0] == flagTTL || strings.HasPrefix(rest[0], flagTTL+"=") {
		return candidatesAllowTTL(rest, prefix)
	}

	if len(rest) == 1 && !completingNewWord {
		if strings.HasPrefix(rest[0], "-") {
			return matchPrefix(append([]string{flagTTL}, ttlEqCandidates()...), prefix)
		}

		return matchPrefix(loadProfileNames(env), prefix)
	}

	if len(rest) == 1 && completingNewWord {
		return matchPrefix([]string{flagTTL}, prefix)
	}

	if len(rest) >= 2 && rest[1] == flagTTL && len(rest) == 2 {
		return matchPrefix(allowTTLCandidates(), prefix)
	}

	return candidatesHelpOnly(rest, prefix, completingNewWord)
}

func candidatesAllowTTL(rest []string, prefix string) []string {
	token := rest[0]

	if after, ok := strings.CutPrefix(token, flagTTL+"="); ok {
		return matchPrefix(allowTTLCandidates(), after)
	}

	if token == flagTTL && len(rest) == 1 {
		return matchPrefix(allowTTLCandidates(), prefix)
	}

	if len(rest) == 0 {
		return matchPrefix(append([]string{flagTTL}, ttlEqCandidates()...), prefix)
	}

	return nil
}

func ttlEqCandidates() []string {
	durations := allowTTLCandidates()

	out := make([]string, len(durations))
	for i, dur := range durations {
		out[i] = flagTTL + "=" + dur
	}

	return out
}

func candidatesRevoke(rest []string, prefix string, completingNewWord bool, env []string) []string {
	if len(rest) == 0 {
		names := loadGrantProfileNames(env)
		names = append(names, flagAll)

		return matchPrefix(names, prefix)
	}

	return candidatesHelpOnly(rest, prefix, completingNewWord)
}

func candidatesProfileArg(
	rest []string,
	prefix string,
	completingNewWord bool,
	env []string,
) []string {
	if len(rest) == 0 {
		return matchPrefix(loadProfileNames(env), prefix)
	}

	return candidatesHelpOnly(rest, prefix, completingNewWord)
}
