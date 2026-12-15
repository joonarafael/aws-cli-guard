package install

import (
	"path/filepath"
)

const shellProgName = "aws-guard"

func shellCompletionInnerLines(prefix string) []string {
	return []string{
		shellBashCompInitIf(),
		shellBashCompInitBody(),
		shellBashCompInitFi(),
		shellCompleteRegistration(prefix),
	}
}

func shellBashCompInitIf() string {
	return "if ! type complete >/dev/null 2>&1; then"
}

func shellBashCompInitBody() string {
	return "  autoload -Uz bashcompinit && bashcompinit"
}

func shellBashCompInitFi() string {
	return "fi"
}

func shellCompleteRegistration(prefix string) string {
	bin := filepath.Join(prefix, shellProgName)
	command := completeEnvAssignment() + shellSingleQuote(bin)

	return "complete -C " + shellSingleQuote(command) + " " + shellProgName
}

func completeEnvAssignment() string {
	return "AWS_CLI_GUARD_COMPLETE=1 "
}
