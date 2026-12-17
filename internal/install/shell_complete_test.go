//nolint:testpackage // unit tests for unexported shell completion lines.
package install

import (
	"strings"
	"testing"
)

func TestShellCompletionInnerLines(t *testing.T) {
	t.Parallel()

	const prefix = "/opt/aws-cli-guard"

	got := shellCompletionInnerLines(prefix)
	want := []string{
		"if ! type complete >/dev/null 2>&1; then",
		"  autoload -Uz bashcompinit && bashcompinit",
		"fi",
		`_aws_guard_complete() { AWS_CLI_GUARD_COMPLETE=1 '/opt/aws-cli-guard/aws-guard' "$@"; }`,
		"complete -C _aws_guard_complete aws-guard",
	}

	if !shellLinesEqual(got, want) {
		t.Fatalf("got %#v", got)
	}
}

func TestShellCompleteFunctionQuoting(t *testing.T) {
	t.Parallel()

	got := shellCompleteFunction("it's")
	want := `_aws_guard_complete() { AWS_CLI_GUARD_COMPLETE=1 'it'\''s/aws-guard' "$@"; }`

	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestShellCompleteRegistrationLegacy(t *testing.T) {
	t.Parallel()

	got := shellCompleteRegistrationLegacy("/opt/aws-cli-guard")
	want := `complete -C 'AWS_CLI_GUARD_COMPLETE=1 '\''/opt/aws-cli-guard/aws-guard'\''' aws-guard`

	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestEditShellStartupUninstallLegacyCompletion(t *testing.T) {
	t.Parallel()

	const prefix = "/opt/aws-cli-guard"

	before := legacyCompletionBlock(prefix)

	after, changed, err := editShellStartupUninstall(before, prefix)
	if err != nil {
		t.Fatalf("edit: %v", err)
	}

	if !changed || strings.Contains(after, prefix) {
		t.Fatalf("got %q changed=%v", after, changed)
	}
}

func TestEditShellStartupReplacesEnvAssignmentCompletion(t *testing.T) {
	t.Parallel()

	const prefix = "/opt/aws-cli-guard"

	before := legacyCompletionBlock(prefix)

	after, changed, err := editShellStartup(before, prefix, false)
	if err != nil {
		t.Fatalf("edit: %v", err)
	}

	if !changed {
		t.Fatal("want changed")
	}

	want := shellBlock(prefix) + "\n"
	if after != want {
		t.Fatalf("got %q, want %q", after, want)
	}
}

func legacyCompletionBlock(prefix string) string {
	inner := shellCompletionInnerLinesLegacy(prefix)
	lines := make([]string, 0, len(inner)+3)
	lines = append(lines, shellMarkerBegin, shellPathExport(prefix))
	lines = append(lines, inner...)
	lines = append(lines, shellMarkerEnd)

	return strings.Join(lines, "\n") + "\n"
}
