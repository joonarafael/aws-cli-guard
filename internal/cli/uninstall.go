package cli

import (
	"aws-cli-guard/internal/install"
	"aws-cli-guard/internal/output"
	"aws-cli-guard/internal/paths"
	"errors"
	"io"
)

const (
	uninstallCommand            = "uninstall"
	reasonUninstallUsage        = "usage: aws-guard uninstall [--prefix dir] [--purge]"
	uninstallArgsMin            = 2
	uninstallArgsMax            = 5
	confirmPhraseUninstall      = "uninstall"
	confirmPhrasePurge          = "purge"
	reasonUninstallNotConfirmed = "the installation removal was not confirmed"
	reasonPurgeNotConfirmed     = "the purge was not confirmed"
)

func runUninstall(args []string, env []string, stdout, stderr io.Writer, confirm confirmFunc) int {
	parsed, ok := parseUninstallArgs(args)
	if !ok {
		output.Error(stderr, reasonUninstallUsage)

		return output.CancelStatus
	}

	home, err := paths.HomeDir(env)
	if err != nil {
		output.Error(stderr, uninstallHomeReason(err))

		return output.CancelStatus
	}

	opts := install.UninstallOptions{
		Env:        env,
		Prefix:     parsed.prefix,
		Home:       home,
		Executable: "",
		Purge:      parsed.purge,
	}

	preview, err := install.InspectUninstall(opts)
	if err != nil {
		output.Error(stderr, install.Reason(err))

		return output.CancelStatus
	}

	printUninstallPreview(stdout, preview)

	if !confirmUninstall(parsed.purge, confirm, stderr) {
		return output.CancelStatus
	}

	err = install.Uninstall(opts, stdout)
	if err != nil {
		output.Error(stderr, install.Reason(err))

		return output.CancelStatus
	}

	return 0
}

type uninstallArgs struct {
	prefix string
	purge  bool
}

func parseUninstallArgs(args []string) (uninstallArgs, bool) {
	if len(args) < uninstallArgsMin || len(args) > uninstallArgsMax {
		return uninstallArgs{}, false //nolint:exhaustruct_v5 // invalid parse.
	}

	if args[1] != uninstallCommand {
		return uninstallArgs{}, false //nolint:exhaustruct_v5 // invalid parse.
	}

	rest := args[2:]

	var parsed uninstallArgs

	var index int

	if len(rest) > index && rest[index] == flagPrefix {
		if len(rest) < index+2 || rest[index+1] == "" {
			return uninstallArgs{}, false //nolint:exhaustruct_v5 // invalid parse.
		}

		parsed.prefix = rest[index+1]

		index += 2
	}

	if len(rest) > index {
		if rest[index] != flagPurge || len(rest) != index+1 {
			return uninstallArgs{}, false //nolint:exhaustruct_v5 // invalid parse.
		}

		parsed.purge = true
	}

	if len(rest) != index {
		return uninstallArgs{}, false //nolint:exhaustruct_v5 // invalid parse.
	}

	return parsed, true
}

const flagPurge = "--purge"

func uninstallHomeReason(err error) string {
	if errors.Is(err, paths.ErrHomeUnset) {
		return install.Reason(install.ErrHomeUnset)
	}

	return install.Reason(err)
}
