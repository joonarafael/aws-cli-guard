//nolint:testpackage // exercises unexported uninstall confirmation helpers.
package cli

import (
	"aws-cli-guard/internal/terminal"
	"bytes"
	"strings"
	"testing"
)

func TestConfirmUninstallWrongPhrase(t *testing.T) {
	t.Parallel()

	confirm := func(string, string) error { return terminal.ErrMismatch }

	var stderr bytes.Buffer

	if confirmUninstall(false, confirm, &stderr) {
		t.Fatal("want declined confirm")
	}

	if !strings.Contains(stderr.String(), reasonUninstallNotConfirmed) {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestConfirmUninstallPurgeWrongSecondPhrase(t *testing.T) {
	t.Parallel()

	step := 0
	confirm := func(phrase, _ string) error {
		step++

		if step == 1 && phrase == confirmPhraseUninstall {
			return nil
		}

		return terminal.ErrMismatch
	}

	var stderr bytes.Buffer

	if confirmUninstall(true, confirm, &stderr) {
		t.Fatal("want declined purge confirm")
	}

	if !strings.Contains(stderr.String(), reasonPurgeNotConfirmed) {
		t.Fatalf("stderr = %q", stderr.String())
	}
}
