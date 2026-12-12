//go:build unix

package install

import (
	"aws-cli-guard/internal/files"
	"aws-cli-guard/internal/output"
	"fmt"
	"io"
	"os"
)

// InspectUninstall preflights uninstall and reports what would change.
func InspectUninstall(opts UninstallOptions) (UninstallPreview, error) {
	state, err := prepareUninstall(opts)
	if err != nil {
		return UninstallPreview{}, err
	}

	return UninstallPreview{
		Prefix:         state.prefix,
		StartupChanges: state.startupChanges,
		Purge:          opts.Purge,
	}, nil
}

// Uninstall removes one install prefix and optional shell startup blocks.
func Uninstall(opts UninstallOptions, stdout io.Writer) error {
	state, err := prepareUninstall(opts)
	if err != nil {
		return err
	}

	err = writeStartupUninstalls(state)
	if err != nil {
		return err
	}

	err = removePrefixFiles(state.removals)
	if err != nil {
		return err
	}

	removed, err := removePrefixDirectoryIfEmpty(state.prefix)
	if err != nil {
		return err
	}

	if removed {
		output.Detail(stdout, "removed the installation")
	} else {
		output.Detail(stdout, "install prefix left in place because other files remain")
	}

	if opts.Purge {
		err = purgeStores(opts.Env)
		if err != nil {
			return err
		}
	}

	output.Detail(stdout, "open a new terminal before using aws")

	return nil
}

type uninstallState struct {
	prefix         string
	removals       []string
	startupChanges []string
	startupWrites  []startupWrite
}

type startupWrite struct {
	path    string
	content string
	mode    os.FileMode
}

func prepareUninstall(opts UninstallOptions) (uninstallState, error) {
	executable, err := resolveExecutable(opts.Executable)
	if err != nil {
		return uninstallState{}, err
	}

	prefix, err := resolvePrefix(opts.Env, opts.Prefix)
	if err != nil {
		return uninstallState{}, err
	}

	err = validatePrefixChars(prefix)
	if err != nil {
		return uninstallState{}, err
	}

	err = refuseUninstallAbsent(prefix)
	if err != nil {
		return uninstallState{}, err
	}

	layout := layoutPaths(prefix)

	err = refuseDisableLayoutForUninstall(layout)
	if err != nil {
		return uninstallState{}, err
	}

	record, err := loadManifestRecord(prefix)
	if err != nil {
		return uninstallState{}, ErrUninstallAbsent
	}

	err = validateRealAWSForUninstall(record, prefix)
	if err != nil {
		return uninstallState{}, err
	}

	err = verifyPresentWrappers(record, executable)
	if err != nil {
		return uninstallState{}, err
	}

	return assembleUninstallState(opts, prefix)
}

func assembleUninstallState(opts UninstallOptions, prefix string) (uninstallState, error) {
	removals, err := collectPrefixRemovals(prefix)
	if err != nil {
		return uninstallState{}, err
	}

	startupWrites, startupChanges, err := planStartupUninstalls(opts.Home, prefix)
	if err != nil {
		return uninstallState{}, err
	}

	if opts.Purge {
		err = inspectPurgeStores(opts.Env)
		if err != nil {
			return uninstallState{}, err
		}
	}

	return uninstallState{
		prefix:         prefix,
		removals:       removals,
		startupChanges: startupChanges,
		startupWrites:  startupWrites,
	}, nil
}

func planStartupUninstalls(home, prefix string) ([]startupWrite, []string, error) {
	shells := []ShellName{ShellBash, ShellZsh}

	var writes []startupWrite

	var changes []string

	for _, shell := range shells {
		path, err := shellStartupPath(home, shell)
		if err != nil {
			return nil, nil, err
		}

		content, mode, missing, err := readShellStartup(path)
		if err != nil {
			return nil, nil, err
		}

		if missing {
			continue
		}

		edited, changed, err := editShellStartupUninstall(content, prefix)
		if err != nil {
			return nil, nil, err
		}

		if !changed {
			continue
		}

		changes = append(changes, path)
		writes = append(writes, startupWrite{path: path, content: edited, mode: mode})
	}

	return writes, changes, nil
}

func writeStartupUninstalls(state uninstallState) error {
	for _, write := range state.startupWrites {
		err := files.WriteAtomicMode(write.path, []byte(write.content), write.mode)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrShellStartupUpdate, err)
		}
	}

	return nil
}
