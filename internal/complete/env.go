package complete

import (
	"aws-cli-guard/internal/environ"
)

const (
	// EnvKey enables completer mode when set to EnvValue.
	EnvKey = "AWS_CLI_GUARD_COMPLETE"
	// EnvValue is the only accepted value for EnvKey.
	EnvValue = "1"

	envCompLine  = "COMP_LINE"
	envCompPoint = "COMP_POINT"
)

// Enabled reports whether env requests completer mode.
func Enabled(env []string) bool {
	value, ok := environ.Lookup(EnvKey, env)

	return ok && value == EnvValue
}
