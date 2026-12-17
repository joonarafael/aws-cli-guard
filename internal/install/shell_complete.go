package install

import (
	"path/filepath"
)

const (
	shellProgName         = "aws-guard"
	shellCompleteFuncName = "_aws_guard_complete"
)

func shellCompletionInnerLines(prefix string) []string {
	return []string{
		shellBashCompInitIf(),
		shellBashCompInitBody(),
		shellBashCompInitFi(),
		shellCompleteFunction(prefix),
		shellCompleteRegistration(),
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

// shellCompleteFunction keeps '=' out of the complete -C argument. zsh
// bashcompinit passes that argument to compdef, which treats '=' as
// command=service.
func shellCompleteFunction(prefix string) string {
	bin := filepath.Join(prefix, shellProgName)
	body := completeEnvAssignment() + shellSingleQuote(bin)

	return shellCompleteFuncName + "() { " + body + ` "$@"; }`
}

func shellCompleteRegistration() string {
	return "complete -C " + shellCompleteFuncName + " " + shellProgName
}

func completeEnvAssignment() string {
	return "AWS_CLI_GUARD_COMPLETE=1 "
}

// shellCompletionInnerLinesLegacy is the pre-F-28 registration uninstall may remove.
func shellCompletionInnerLinesLegacy(prefix string) []string {
	return []string{
		shellBashCompInitIf(),
		shellBashCompInitBody(),
		shellBashCompInitFi(),
		shellCompleteRegistrationLegacy(prefix),
	}
}

func shellCompleteRegistrationLegacy(prefix string) string {
	bin := filepath.Join(prefix, shellProgName)
	command := completeEnvAssignment() + shellSingleQuote(bin)

	return "complete -C " + shellSingleQuote(command) + " " + shellProgName
}

func shellCompletionRestRecognized(rest []string, prefix string) bool {
	return shellLinesEqual(rest, shellCompletionInnerLines(prefix)) ||
		shellLinesEqual(rest, shellCompletionInnerLinesLegacy(prefix))
}

func shellLinesEqual(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}

	for idx := range want {
		if got[idx] != want[idx] {
			return false
		}
	}

	return true
}
