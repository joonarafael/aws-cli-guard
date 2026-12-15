package complete

import (
	"io"
	"sort"
	"strings"
)

func helpFlagCandidates() []string {
	return []string{"--help", "-h"}
}

func allowTTLCandidates() []string {
	return []string{"15m", "1h", "8h", "24h"}
}

const (
	flagHelp        = "--help"
	flagPrefix      = "--prefix"
	flagPurge       = "--purge"
	flagRemove      = "--remove"
	flagTTL         = "--ttl"
	flagAll         = "--all"
	flagVersion     = "--version"
	policyList      = "list"
	policyExplain   = "explain"
	configValidate  = "validate"
	grantsList      = "list"
	recoverPolicy   = "policy"
	recoverGrants   = "grants"
	recoverSettings = "settings"
	recoverCache    = "cache"
	recoverSessions = "sessions"
)

func candidatesFor(
	words []string,
	prefix string,
	completingNewWord bool,
	env []string,
) []string {
	if len(words) == 0 {
		return append(topLevelStatic(), TopLevelCommandNames()...)
	}

	cmd := words[0]

	switch cmd {
	case "policy":
		return candidatesPolicy(words[1:], prefix, completingNewWord, env)
	case "config":
		return candidatesConfig(words[1:], prefix, completingNewWord)
	case "grants":
		return candidatesGrants(words[1:], prefix, completingNewWord)
	case "recover":
		return candidatesRecover(words[1:], prefix, completingNewWord)
	case "shell":
		return candidatesShell(words[1:], prefix, completingNewWord)
	case "allow":
		return candidatesAllow(words[1:], prefix, completingNewWord, env)
	case "revoke":
		return candidatesRevoke(words[1:], prefix, completingNewWord, env)
	case "install", "upgrade":
		return candidatesPrefixFlags(words[1:], prefix, completingNewWord)
	case "update":
		return candidatesUpdate(words[1:], prefix, completingNewWord)
	case "uninstall":
		return candidatesUninstall(words[1:], prefix, completingNewWord)
	case "init", "migrate", "off", "on", "disable", "enable", "help", "version":
		return candidatesHelpOnly(words[1:], prefix, completingNewWord)
	default:
		return nil
	}
}

func topLevelStatic() []string {
	return []string{flagHelp, flagHelpShort(), flagVersion}
}

func flagHelpShort() string {
	return "-h"
}

func candidatesPolicy(rest []string, prefix string, completingNewWord bool, env []string) []string {
	if len(rest) == 0 {
		return matchPrefix([]string{policyList, policyExplain}, prefix)
	}

	switch rest[0] {
	case policyList:
		return candidatesHelpOnly(rest[1:], prefix, completingNewWord)
	case policyExplain:
		return candidatesProfileArg(rest[1:], prefix, completingNewWord, env)
	default:
		return nil
	}
}

func candidatesConfig(rest []string, prefix string, completingNewWord bool) []string {
	if len(rest) == 0 {
		return matchPrefix([]string{configValidate}, prefix)
	}

	if rest[0] == configValidate {
		return candidatesHelpOnly(rest[1:], prefix, completingNewWord)
	}

	return nil
}

func candidatesGrants(rest []string, prefix string, completingNewWord bool) []string {
	if len(rest) == 0 {
		return matchPrefix([]string{grantsList}, prefix)
	}

	if rest[0] == grantsList {
		return candidatesHelpOnly(rest[1:], prefix, completingNewWord)
	}

	return nil
}

func candidatesRecover(rest []string, prefix string, completingNewWord bool) []string {
	if len(rest) == 0 {
		targets := []string{
			recoverPolicy,
			recoverGrants,
			recoverSettings,
			recoverCache,
			recoverSessions,
		}

		return matchPrefix(targets, prefix)
	}

	return candidatesHelpOnly(rest[1:], prefix, completingNewWord)
}

func candidatesHelpOnly(rest []string, prefix string, completingNewWord bool) []string {
	if len(rest) > 0 {
		if !completingNewWord && len(rest) == 1 &&
			!strings.HasPrefix(rest[0], "-") {
			return nil
		}

		if len(rest) > 1 {
			return nil
		}
	}

	if len(rest) == 1 && rest[0] != flagHelp && rest[0] != flagHelpShort() {
		return matchPrefix(helpFlagCandidates(), prefix)
	}

	if len(rest) == 0 {
		return matchPrefix(helpFlagCandidates(), prefix)
	}

	return nil
}

func matchPrefix(candidates []string, prefix string) []string {
	var out []string

	for _, candidate := range candidates {
		if strings.HasPrefix(candidate, prefix) {
			out = append(out, candidate)
		}
	}

	sort.Strings(out)

	return out
}

func emitMatches(stdout io.Writer, candidates []string, prefix string) {
	seen := make(map[string]struct{}, len(candidates))

	for _, candidate := range candidates {
		if !strings.HasPrefix(candidate, prefix) {
			continue
		}

		if _, ok := seen[candidate]; ok {
			continue
		}

		seen[candidate] = struct{}{}

		_, _ = io.WriteString(stdout, candidate+"\n")
	}
}
