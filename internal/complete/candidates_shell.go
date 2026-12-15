package complete

func candidatesShell(rest []string, prefix string, completingNewWord bool) []string {
	if len(rest) == 0 {
		return matchPrefix([]string{"bash", "zsh"}, prefix)
	}

	if rest[0] != "bash" && rest[0] != "zsh" {
		return nil
	}

	tail := rest[1:]

	return candidatesShellTail(tail, prefix, completingNewWord)
}

func candidatesShellTail(rest []string, prefix string, completingNewWord bool) []string {
	if len(rest) == 0 {
		return matchPrefix([]string{flagPrefix, flagRemove}, prefix)
	}

	switch rest[0] {
	case flagPrefix:
		if len(rest) == 1 {
			if completingNewWord {
				return nil
			}

			return matchPrefix([]string{flagPrefix}, prefix)
		}

		if len(rest) == 2 && completingNewWord {
			return matchPrefix([]string{flagRemove}, prefix)
		}

		return candidatesHelpOnly(rest[2:], prefix, completingNewWord)
	case flagRemove:
		if len(rest) == 1 {
			return candidatesHelpOnly(nil, prefix, completingNewWord)
		}

		return nil
	default:
		return nil
	}
}

func candidatesPrefixFlags(rest []string, prefix string, completingNewWord bool) []string {
	if len(rest) == 0 {
		return matchPrefix([]string{flagPrefix}, prefix)
	}

	if rest[0] == flagPrefix && len(rest) == 1 && completingNewWord {
		return nil
	}

	return candidatesHelpOnly(rest, prefix, completingNewWord)
}

func candidatesUninstall(rest []string, prefix string, completingNewWord bool) []string {
	if len(rest) == 0 {
		return matchPrefix([]string{flagPrefix, flagPurge}, prefix)
	}

	if rest[0] == flagPrefix && len(rest) == 1 && completingNewWord {
		return matchPrefix([]string{flagPurge}, prefix)
	}

	return candidatesHelpOnly(rest, prefix, completingNewWord)
}
