package cli

import (
	"aws-cli-guard/internal/cache"
	"aws-cli-guard/internal/install"
	"aws-cli-guard/internal/output"
	"aws-cli-guard/internal/update"
	"aws-cli-guard/internal/version"
	"errors"
	"io"
	"runtime"
	"time"
)

const (
	updateCommand     = "update"
	reasonUpdateUsage = "usage: aws-guard update [--prefix dir] [--version X.Y.Z]"
	updateArgsMin     = 2
	updateArgsMax     = 6
	flagVersion       = "--version"
)

func runUpdate(args []string, env []string, stdout, stderr io.Writer) int {
	parsed, ok := parseUpdateArgs(args)
	if !ok {
		output.Error(stderr, reasonUpdateUsage)

		return output.CancelStatus
	}

	if !update.ReleaseStamp(version.Version) {
		output.Error(stderr, update.Reason(update.ErrNonReleaseStamp))
		writeNonReleaseUpdateGuide(stderr, parsed.prefix)

		return output.CancelStatus
	}

	opts := update.ApplyOptions{ //nolint:exhaustruct_v5 // production client defaults.
		Stamp:   version.Version,
		Prefix:  parsed.prefix,
		Version: parsed.version,
		Env:     env,
		Now:     time.Now().UTC(),
		Client:  update.ReleaseClient{}, //nolint:exhaustruct_v5 // production URLs.
		Goos:    runtime.GOOS,
		Goarch:  runtime.GOARCH,
		Stderr:  stderr,
	}

	result, err := update.ApplyUpdate(opts)
	if err != nil {
		reportUpdateFailure(stderr, env, err)

		return output.CancelStatus
	}

	if result.AlreadyCurrent {
		output.Detail(stdout, "update: this installation is already current")

		return 0
	}

	output.Detail(stdout, "updated this installation to "+result.InstalledVersion)

	now := time.Now().UTC()
	code := runMigrateAfterUpgrade(env, stdout, stderr, true)

	notice := cache.NoticeUpdated
	if code != 0 {
		notice = cache.NoticeMigrateFailed
	}

	update.WriteForegroundCache(env, result.InstalledVersion, notice, now, stderr)

	return code
}

type updateArgs struct {
	prefix  string
	version string
}

func parseUpdateArgs(args []string) (updateArgs, bool) {
	if len(args) < updateArgsMin || len(args) > updateArgsMax {
		return updateArgs{}, false //nolint:exhaustruct_v5 // invalid parse.
	}

	if args[1] != updateCommand {
		return updateArgs{}, false //nolint:exhaustruct_v5 // invalid parse.
	}

	rest := args[2:]

	var parsed updateArgs

	var index int

	if len(rest) > index && rest[index] == flagPrefix {
		if len(rest) < index+2 || rest[index+1] == "" {
			return updateArgs{}, false //nolint:exhaustruct_v5 // invalid parse.
		}

		parsed.prefix = rest[index+1]

		index += 2
	}

	if len(rest) > index {
		if rest[index] != flagVersion || len(rest) < index+2 || rest[index+1] == "" {
			return updateArgs{}, false //nolint:exhaustruct_v5 // invalid parse.
		}

		if !update.ReleaseStamp(rest[index+1]) {
			return updateArgs{}, false //nolint:exhaustruct_v5 // invalid parse.
		}

		parsed.version = rest[index+1]

		index += 2
	}

	if len(rest) != index {
		return updateArgs{}, false //nolint:exhaustruct_v5 // invalid parse.
	}

	return parsed, true
}

func reportUpdateFailure(stderr io.Writer, env []string, err error) {
	programsReplaced := errors.Is(err, install.ErrUpgradePartial)

	if writePreflightDiagnosis(stderr, err) {
		writeUpgradeMigrateGuide(stderr, env, programsReplaced)

		return
	}

	if tryCancelPolicyOrGrants(stderr, err) {
		writeUpgradeMigrateGuide(stderr, env, programsReplaced)

		return
	}

	output.Error(stderr, update.Reason(err))

	if programsReplaced {
		writeUpgradeMigrateGuide(stderr, env, true)
	}
}
