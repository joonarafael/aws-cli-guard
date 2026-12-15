//nolint:testpackage // unit tests for unexported shell marker editing.
package install

import (
	"errors"
	"strings"
	"testing"
)

func TestEditShellStartupAppend(t *testing.T) {
	t.Parallel()

	const prefix = "/opt/aws-cli-guard"

	got, changed, err := editShellStartup("", prefix, false)
	if err != nil {
		t.Fatalf("edit: %v", err)
	}

	if !changed {
		t.Fatal("want changed")
	}

	want := "export PATH='" + prefix + `':"$PATH"`
	if !strings.Contains(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestShellPathExportQuoting(t *testing.T) {
	t.Parallel()

	got := shellPathExport(`/opt/my dir/$HOME`)
	want := `export PATH='/opt/my dir/$HOME':"$PATH"`

	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}

	got = shellPathExport("it's")
	want = `export PATH='it'\''s':"$PATH"`

	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestEditShellStartupRepairsLiteralPath(t *testing.T) {
	t.Parallel()

	const prefix = "/opt/aws-cli-guard"

	before := "# aws-cli-guard begin\nexport PATH='" + prefix +
		":$PATH'\n# aws-cli-guard end\n"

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

func TestShellCompleteRegistrationQuoting(t *testing.T) {
	t.Parallel()

	got := shellCompleteRegistration("it's")
	if !strings.Contains(got, `complete -C`) || !strings.Contains(got, `aws-guard`) {
		t.Fatalf("got %q", got)
	}
}

func TestEditShellStartupUninstallNewBlock(t *testing.T) {
	t.Parallel()

	const prefix = "/opt/aws-cli-guard"

	before := shellBlock(prefix) + "\n"

	after, changed, err := editShellStartupUninstall(before, prefix)
	if err != nil {
		t.Fatalf("edit: %v", err)
	}

	if !changed || strings.Contains(after, prefix) {
		t.Fatalf("got %q changed=%v", after, changed)
	}
}

func TestEditShellStartupUninstallHandEditedCompletion(t *testing.T) {
	t.Parallel()

	const prefix = "/opt/aws-cli-guard"

	before := "# aws-cli-guard begin\n" + shellPathExport(prefix) +
		"\ncomplete -C echo aws-guard\n# aws-cli-guard end\n"

	_, changed, err := editShellStartupUninstall(before, prefix)
	if err == nil || changed {
		t.Fatalf("err=%v changed=%v", err, changed)
	}

	if !errors.Is(err, ErrShellBlockUnrecognized) {
		t.Fatalf("err = %v", err)
	}
}

func TestEditShellStartupUpgradesLegacyToCompletionBlock(t *testing.T) {
	t.Parallel()

	const prefix = "/opt/aws-cli-guard"

	before := "# aws-cli-guard begin\nexport PATH='" + prefix + ":$PATH'\n# aws-cli-guard end\n"

	after, changed, err := editShellStartup(before, prefix, false)
	if err != nil {
		t.Fatalf("edit: %v", err)
	}

	if !changed {
		t.Fatal("want changed")
	}

	if !strings.Contains(after, "complete -C") {
		t.Fatalf("got %q", after)
	}
}

func TestEditShellStartupIdempotent(t *testing.T) {
	t.Parallel()

	const prefix = "/opt/aws-cli-guard"

	before, _, err := editShellStartup("", prefix, false)
	if err != nil {
		t.Fatalf("edit: %v", err)
	}

	after, changed, err := editShellStartup(before, prefix, false)
	if err != nil {
		t.Fatalf("edit: %v", err)
	}

	if changed {
		t.Fatalf("got %q, want unchanged", after)
	}
}

func TestEditShellStartupReplacePrefix(t *testing.T) {
	t.Parallel()

	const (
		oldPrefix = "/old"
		newPrefix = "/new"
	)

	before, _, err := editShellStartup("existing\n", oldPrefix, false)
	if err != nil {
		t.Fatalf("edit: %v", err)
	}

	after, changed, err := editShellStartup(before, newPrefix, false)
	if err != nil {
		t.Fatalf("edit: %v", err)
	}

	if !changed {
		t.Fatal("want changed")
	}

	if !strings.Contains(after, newPrefix) || strings.Contains(after, oldPrefix) {
		t.Fatalf("got %q", after)
	}

	if !strings.HasPrefix(after, "existing\n") {
		t.Fatalf("got %q", after)
	}
}

func TestEditShellStartupRemove(t *testing.T) {
	t.Parallel()

	const prefix = "/opt/aws-cli-guard"

	before, _, err := editShellStartup("keep\n", prefix, false)
	if err != nil {
		t.Fatalf("edit: %v", err)
	}

	after, changed, err := editShellStartup(before, prefix, true)
	if err != nil {
		t.Fatalf("edit: %v", err)
	}

	if !changed {
		t.Fatal("want changed")
	}

	if after != "keep\n" {
		t.Fatalf("got %q", after)
	}
}

func TestEditShellStartupRemoveMissingBlock(t *testing.T) {
	t.Parallel()

	const content = "plain\n"

	after, changed, err := editShellStartup(content, "/opt", true)
	if err != nil {
		t.Fatalf("edit: %v", err)
	}

	if changed || after != content {
		t.Fatalf("got %q changed=%v", after, changed)
	}
}

func TestEditShellStartupUninstallLegacyBlock(t *testing.T) {
	t.Parallel()

	const prefix = "/opt/aws-cli-guard"

	before := "# aws-cli-guard begin\nexport PATH='" + prefix + ":$PATH'\n# aws-cli-guard end\n"

	after, changed, err := editShellStartupUninstall(before, prefix)
	if err != nil {
		t.Fatalf("edit: %v", err)
	}

	if !changed || strings.Contains(after, prefix) {
		t.Fatalf("got %q changed=%v", after, changed)
	}
}

func TestEditShellStartupUninstallOtherPrefixUntouched(t *testing.T) {
	t.Parallel()

	const (
		mine   = "/mine"
		others = "/others"
	)

	before := "# aws-cli-guard begin\n" + shellPathExport(others) + "\n# aws-cli-guard end\n"

	after, changed, err := editShellStartupUninstall(before, mine)
	if err != nil {
		t.Fatalf("edit: %v", err)
	}

	if changed || after != before {
		t.Fatalf("got %q changed=%v", after, changed)
	}
}

func TestEditShellStartupConflictingMarkers(t *testing.T) {
	t.Parallel()

	content := "# aws-cli-guard begin\n# aws-cli-guard begin\n# aws-cli-guard end\n"

	_, _, err := editShellStartup(content, "/opt", false)
	if !errors.Is(err, ErrShellMarkersConflict) {
		t.Fatalf("err = %v", err)
	}
}

func TestEditShellStartupCarriageReturn(t *testing.T) {
	t.Parallel()

	_, _, err := editShellStartup("foo\r\n", "/opt", false)
	if !errors.Is(err, ErrShellUnsupportedLineEndings) {
		t.Fatalf("err = %v", err)
	}
}
