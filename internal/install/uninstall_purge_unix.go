//go:build unix

package install

import (
	"aws-cli-guard/internal/files"
	"aws-cli-guard/internal/paths"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

var purgeSiblingRE = regexp.MustCompile(
	`^(.+)\.(partial|corrupt|migrated)\.\d{8}T\d{6}\.\d{9}Z(\.\d+)?$`,
)

func inspectPurgeStores(env []string) error {
	stores := []struct {
		name string
		dir  func([]string) (string, error)
	}{
		{"config", configDirForPurge},
		{"state", stateDirForPurge},
		{"cache", paths.CacheDir},
	}

	for _, store := range stores {
		dir, err := store.dir(env)
		if err != nil {
			return err
		}

		err = inspectPurgeDirectory(store.name, dir)
		if err != nil {
			return err
		}
	}

	return nil
}

func configDirForPurge(env []string) (string, error) {
	file, err := paths.ConfigFile(env)
	if err != nil {
		return "", fmt.Errorf("aws-cli-guard: config dir: %w", err)
	}

	return filepath.Dir(file), nil
}

func stateDirForPurge(env []string) (string, error) {
	file, err := paths.GrantsFile(env)
	if err != nil {
		return "", fmt.Errorf("aws-cli-guard: state dir: %w", err)
	}

	return filepath.Dir(file), nil
}

func inspectPurgeDirectory(store, dir string) error {
	info, err := os.Lstat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}

		return fmt.Errorf("aws-cli-guard: purge stat: %w", err)
	}

	if info.Mode()&os.ModeSymlink != 0 {
		return &PurgeLayoutError{Store: store}
	}

	if !info.IsDir() {
		return &PurgeLayoutError{Store: store}
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("aws-cli-guard: purge read: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			return &PurgeLayoutError{Store: store}
		}

		if !purgeChildRecognized(entry.Name()) {
			return &PurgeLayoutError{Store: store}
		}

		path := filepath.Join(dir, entry.Name())

		_, _, readErr := files.ReadRegular(path)
		if readErr != nil {
			if isPurgeFileStatErr(readErr) {
				return &PurgeLayoutError{Store: store}
			}

			return fmt.Errorf("aws-cli-guard: purge inspect: %w", readErr)
		}
	}

	return nil
}

func isPurgeFileStatErr(err error) bool {
	return errors.Is(err, files.ErrSymlink) || errors.Is(err, files.ErrNotRegular)
}

func purgeChildRecognized(name string) bool {
	if purgeLiveName(name) {
		return true
	}

	const purgeSiblingGroups = 3

	matches := purgeSiblingRE.FindStringSubmatch(name)
	if len(matches) < purgeSiblingGroups {
		return false
	}

	base := matches[1]

	return purgeLiveName(base)
}

func purgeLiveName(name string) bool {
	switch name {
	case "config.toml", "settings.toml",
		"grants.json", "sessions.json",
		"updates.json", "cli-version.json":
		return true
	default:
		return false
	}
}

func purgeStores(env []string) error {
	dirs := []func([]string) (string, error){
		configDirForPurge,
		stateDirForPurge,
		paths.CacheDir,
	}

	for _, dirFn := range dirs {
		dir, err := dirFn(env)
		if err != nil {
			return err
		}

		err = purgeDirectory(dir)
		if err != nil {
			return err
		}
	}

	return nil
}

func purgeDirectory(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}

		return fmt.Errorf("aws-cli-guard: purge read: %w", err)
	}

	for _, entry := range entries {
		path := filepath.Join(dir, entry.Name())

		err = os.Remove(path)
		if err != nil {
			return fmt.Errorf("aws-cli-guard: purge remove: %w", err)
		}
	}

	entries, err = os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}

		return fmt.Errorf("aws-cli-guard: purge read: %w", err)
	}

	if len(entries) > 0 {
		return ErrPurgeNotEmpty
	}

	err = os.Remove(dir)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("aws-cli-guard: purge remove dir: %w", err)
	}

	return nil
}
