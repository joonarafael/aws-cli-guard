package complete

import (
	"aws-cli-guard/internal/awsconfig"
	"aws-cli-guard/internal/grants"
	"sort"
	"strings"
	"unicode"
)

func loadProfileNames(env []string) []string {
	cfg, err := awsconfig.Load(env)
	if err != nil {
		return nil
	}

	names := make([]string, 0, len(cfg.Profiles))
	for name := range cfg.Profiles {
		if safeCompletionToken(name) {
			names = append(names, name)
		}
	}

	sort.Strings(names)

	return names
}

func loadGrantProfileNames(env []string) []string {
	file, err := grants.Load(env)
	if err != nil {
		return nil
	}

	seen := make(map[string]struct{}, len(file.Grants))
	names := make([]string, 0, len(file.Grants))

	for _, grant := range file.Grants {
		name := grant.Profile
		if !safeCompletionToken(name) {
			continue
		}

		if _, ok := seen[name]; ok {
			continue
		}

		seen[name] = struct{}{}

		names = append(names, name)
	}

	sort.Strings(names)

	return names
}

func safeCompletionToken(value string) bool {
	if value == "" {
		return false
	}

	for _, r := range value {
		if unicode.IsControl(r) || unicode.IsSpace(r) {
			return false
		}
	}

	return !strings.ContainsAny(value, `"'`)
}
