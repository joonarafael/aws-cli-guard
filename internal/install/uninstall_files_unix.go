//go:build unix

package install

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

var partialArtifactRE = regexp.MustCompile(
	`^(aws|aws-guard|aws-cli-guard-disable|aws-cli-guard-manifest)\.partial\.` +
		`\d{8}T\d{6}\.\d{9}Z(\.\d+)?$`,
)

func fixedRemovalNames() []string {
	return []string{
		nameAWS,
		nameAWSGuard,
		nameDisableScript,
		nameIncoming,
		nameIncomingPartial,
		nameManifest,
	}
}

func collectPrefixRemovals(prefix string) ([]string, error) {
	entries, err := os.ReadDir(prefix)
	if err != nil {
		return nil, fmt.Errorf("aws-cli-guard: read install prefix: %w", err)
	}

	seen := make(map[string]struct{}, len(entries))

	var removals []string

	add := removalTracker(seen, &removals)

	err = collectFixedRemovals(prefix, add)
	if err != nil {
		return nil, err
	}

	err = collectPartialRemovals(prefix, entries, add)
	if err != nil {
		return nil, err
	}

	err = appendManifestRemoval(prefix, add)
	if err != nil {
		return nil, err
	}

	return removals, nil
}

func removalTracker(seen map[string]struct{}, removals *[]string) func(string) {
	return func(path string) {
		if _, ok := seen[path]; ok {
			return
		}

		seen[path] = struct{}{}

		*removals = append(*removals, path)
	}
}

func collectFixedRemovals(prefix string, add func(string)) error {
	for _, name := range fixedRemovalNames() {
		if name == nameManifest {
			continue
		}

		path := filepath.Join(prefix, name)

		err := refuseRemovablePath(path)
		if err != nil {
			return err
		}

		occupied, statErr := pathOccupied(path)
		if statErr != nil {
			return statErr
		}

		if occupied {
			add(path)
		}
	}

	return nil
}

func collectPartialRemovals(prefix string, entries []os.DirEntry, add func(string)) error {
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		if !partialArtifactRE.MatchString(name) {
			continue
		}

		path := filepath.Join(prefix, name)

		err := refuseRemovablePath(path)
		if err != nil {
			return err
		}

		add(path)
	}

	return nil
}

func appendManifestRemoval(prefix string, add func(string)) error {
	manifestPath := filepath.Join(prefix, nameManifest)

	err := refuseRemovablePath(manifestPath)
	if err != nil {
		return err
	}

	occupied, err := pathOccupied(manifestPath)
	if err != nil {
		return err
	}

	if occupied {
		add(manifestPath)
	}

	return nil
}

func refuseRemovablePath(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}

		return fmt.Errorf("aws-cli-guard: lstat %q: %w", path, err)
	}

	if info.Mode()&os.ModeSymlink != 0 {
		return ErrNotOurInstallation
	}

	if !info.Mode().IsRegular() {
		return ErrNotOurInstallation
	}

	return nil
}

func removePrefixFiles(paths []string) error {
	for _, path := range paths {
		err := os.Remove(path)
		if err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("%w: %w", ErrUninstallPartial, err)
		}
	}

	return nil
}

func removePrefixDirectoryIfEmpty(prefix string) (bool, error) {
	entries, err := os.ReadDir(prefix)
	if err != nil {
		if os.IsNotExist(err) {
			return true, nil
		}

		return false, fmt.Errorf("aws-cli-guard: read install prefix: %w", err)
	}

	if len(entries) > 0 {
		return false, nil
	}

	err = os.Remove(prefix)
	if err != nil && !os.IsNotExist(err) {
		return false, fmt.Errorf("aws-cli-guard: remove install prefix: %w", err)
	}

	return true, nil
}
