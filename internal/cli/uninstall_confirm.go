package cli

import (
	"aws-cli-guard/internal/install"
	"aws-cli-guard/internal/output"
	"io"
)

func printUninstallPreview(stdout io.Writer, preview install.UninstallPreview) {
	output.Detail(stdout, "prefix: "+preview.Prefix)

	for _, path := range preview.StartupChanges {
		output.Detail(stdout, "startup: "+path)
	}

	if preview.Purge {
		output.Detail(stdout, "will delete config, state, and cache")
	}
}

func confirmUninstall(purge bool, confirm confirmFunc, stderr io.Writer) bool {
	err := confirm(confirmPhraseUninstall, "type uninstall to remove this installation")
	if err != nil {
		output.Error(stderr, reasonUninstallNotConfirmed)

		return false
	}

	if !purge {
		return true
	}

	err = confirm(
		confirmPhrasePurge,
		"type purge to delete policy, grants, settings, sessions, and cache",
	)
	if err != nil {
		output.Error(stderr, reasonPurgeNotConfirmed)

		return false
	}

	return true
}
