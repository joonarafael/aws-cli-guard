package cli

import (
	"aws-cli-guard/internal/output"
	"aws-cli-guard/internal/paths"
	"aws-cli-guard/internal/version"
	"io"
)

func writeNonReleaseUpdateGuide(stderr io.Writer, prefix string) {
	output.Detail(stderr, "update: running version is "+version.Version)
	output.Detail(stderr, "update: reinstall a release build with install.sh")
	output.Detail(stderr, "update: sh install.sh --version X.Y.Z")

	if prefix != "" {
		output.Detail(stderr, "update: add --prefix "+prefix)

		return
	}

	defaultPrefix, err := paths.DefaultInstallPrefix(nil)
	if err == nil {
		output.Detail(stderr, "update: default prefix is "+defaultPrefix)
	}
}
