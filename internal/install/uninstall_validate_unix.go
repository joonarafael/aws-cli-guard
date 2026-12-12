//go:build unix

package install

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func validateRealAWSForUninstall(record manifestRecord, prefix string) error {
	realAWS := record.paths.realAWS
	if !filepath.IsAbs(realAWS) {
		return ErrRealAWSInPrefix
	}

	removals, err := collectPrefixRemovals(prefix)
	if err != nil {
		return err
	}

	conflict, err := realAWSConflictsPrefix(realAWS, append(removals, prefix))
	if err != nil {
		return err
	}

	if conflict {
		return ErrRealAWSInPrefix
	}

	prefixClean, err := filepath.Abs(prefix)
	if err != nil {
		return fmt.Errorf("aws-cli-guard: abs install prefix: %w", err)
	}

	realClean, err := absNoEval(realAWS)
	if err != nil {
		return err
	}

	rel, err := filepath.Rel(prefixClean, realClean)
	if err == nil && rel != ".." && !strings.HasPrefix(rel, "..") {
		return ErrRealAWSInPrefix
	}

	return nil
}

func verifyPresentWrappers(record manifestRecord, executable string) error {
	siblingDir := filepath.Dir(executable)

	siblingAWS, err := regularSibling(filepath.Join(siblingDir, nameAWS))
	if err != nil {
		return err
	}

	siblingGuard, err := regularSibling(filepath.Join(siblingDir, nameAWSGuard))
	if err != nil {
		return err
	}

	err = verifyWrapperIfPresent(record.paths.aws, siblingAWS)
	if err != nil {
		return err
	}

	err = verifyWrapperIfPresent(record.paths.awsGuard, siblingGuard)
	if err != nil {
		return err
	}

	return verifyDisableIfPresent(record.paths.disableScript)
}

func verifyWrapperIfPresent(installedPath, siblingPath string) error {
	occupied, err := pathOccupied(installedPath)
	if err != nil {
		return err
	}

	if !occupied {
		return nil
	}

	return verifyWrapperFile(installedPath, siblingPath)
}

func verifyDisableIfPresent(path string) error {
	occupied, err := pathOccupied(path)
	if err != nil {
		return err
	}

	if !occupied {
		return nil
	}

	return verifyDisableScript(path)
}

func refuseUninstallAbsent(prefix string) error {
	info, err := os.Lstat(prefix)
	if err != nil {
		if os.IsNotExist(err) {
			return ErrUninstallAbsent
		}

		return fmt.Errorf("aws-cli-guard: stat install prefix: %w", err)
	}

	if !info.IsDir() {
		return ErrPrefixNotDirectory
	}

	_, err = loadManifestRecord(prefix)
	if err != nil {
		return ErrUninstallAbsent
	}

	return nil
}

func refuseDisableLayoutForUninstall(layout installLayout) error {
	asideOcc, err := pathOccupied(layout.aside)
	if err != nil {
		return err
	}

	if asideOcc {
		return ErrDisableLayout
	}

	markerOcc, err := pathOccupied(layout.marker)
	if err != nil {
		return err
	}

	if markerOcc {
		return ErrDisableLayout
	}

	return nil
}
