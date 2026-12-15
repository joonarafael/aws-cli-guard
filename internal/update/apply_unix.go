//go:build unix

package update

import (
	"aws-cli-guard/internal/cache"
	"aws-cli-guard/internal/files"
	"aws-cli-guard/internal/install"
	"aws-cli-guard/internal/output"
	"aws-cli-guard/internal/paths"
	"aws-cli-guard/internal/version"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"runtime"
	"time"
)

// ApplyUpdate downloads and installs a newer published release into the prefix.
//
//nolint:funlen // update steps follow the documented apply order.
func ApplyUpdate(opts ApplyOptions) (ApplyResult, error) {
	stamp := opts.Stamp
	if stamp == "" {
		stamp = version.Version
	}

	if !ReleaseStamp(stamp) {
		return ApplyResult{}, ErrNonReleaseStamp
	}

	if opts.Now.IsZero() {
		opts.Now = time.Now().UTC()
	}

	goos := opts.Goos
	if goos == "" {
		goos = runtime.GOOS
	}

	goarch := opts.Goarch
	if goarch == "" {
		goarch = runtime.GOARCH
	}

	env := StripAWSCredentials(opts.Env)

	prefix, err := install.ResolvePrefix(env, opts.Prefix)
	if err != nil {
		return ApplyResult{}, err //nolint:wrapcheck // install prefix errors are user-facing.
	}

	err = PreflightReplace(prefix, env)
	if err != nil {
		return ApplyResult{}, err
	}

	if !SupportedPlatform(goos, goarch) {
		return ApplyResult{}, install.ErrPlatformUnsupported
	}

	floor := resolveUpdateFloor(prefix, stamp)

	chosen, latestFetch, err := resolveChosenVersion(opts, stamp)
	if err != nil {
		return ApplyResult{}, err
	}

	compare := compareChosenVersion(opts.Version, chosen, floor)
	if compare == compareOlderExplicit {
		return ApplyResult{}, ErrExplicitVersionOlder
	}

	if compare == compareAlreadyCurrent {
		if latestFetch {
			err = writeAlreadyCurrentCache(env, stamp, opts.Now, chosen)
			if err != nil {
				warnCacheWrite(opts.Stderr, err)
			}
		}

		return ApplyResult{AlreadyCurrent: true}, nil //nolint:exhaustruct_v5 // current.
	}

	lock, err := openForegroundUpdateLock(env)
	if err != nil {
		return ApplyResult{}, err
	}

	defer func() {
		_ = lock.Release()
	}()

	err = downloadAndReplace(CheckOptions{ //nolint:exhaustruct_v5 // foreground replace only.
		Stamp:            stamp,
		Env:              env,
		Now:              opts.Now,
		Client:           opts.Client,
		Goos:             goos,
		Goarch:           goarch,
		ReleasePublicKey: opts.ReleasePublicKey,
	}, prefix, chosen)
	if err != nil {
		return ApplyResult{}, err
	}

	return ApplyResult{AlreadyCurrent: false, InstalledVersion: chosen}, nil
}

// WriteForegroundCache records the result of a foreground update under the updates lock.
func WriteForegroundCache(
	env []string,
	version string,
	notice string,
	now time.Time,
	stderr io.Writer,
) {
	lock, err := openForegroundUpdateLock(env)
	if err != nil {
		warnCacheWrite(stderr, err)

		return
	}

	defer func() {
		_ = lock.Release()
	}()

	err = writeChecked(env, version, now, version, version, notice)
	if err != nil {
		warnCacheWrite(stderr, err)
	}
}

type versionCompare int

const (
	compareProceed versionCompare = iota
	compareAlreadyCurrent
	compareOlderExplicit
)

func resolveUpdateFloor(prefix, running string) string {
	manifestVer, err := install.ManifestVersion(prefix)
	if err != nil || !ReleaseStamp(manifestVer) {
		return running
	}

	return manifestVer
}

func resolveChosenVersion(opts ApplyOptions, stamp string) (string, bool, error) {
	if opts.Version != "" {
		return opts.Version, false, nil
	}

	latest, ok, err := FetchLatest(opts.Client, stamp)
	if err != nil {
		return "", true, fmt.Errorf("%w: %w", ErrReleaseUnavailable, err)
	}

	if !ok {
		return "", true, ErrReleaseUnavailable
	}

	return latest, true, nil
}

func compareChosenVersion(explicit, chosen, floor string) versionCompare {
	if cache.VersionNewer(chosen, floor) {
		return compareProceed
	}

	if explicit != "" && cache.VersionNewer(floor, chosen) {
		return compareOlderExplicit
	}

	return compareAlreadyCurrent
}

func writeAlreadyCurrentCache(env []string, stamp string, now time.Time, latest string) error {
	lock, err := openForegroundUpdateLock(env)
	if err != nil {
		return err
	}

	defer func() {
		_ = lock.Release()
	}()

	return writeChecked(env, stamp, now, stamp, latest, cache.NoticeEmpty)
}

func openForegroundUpdateLock(env []string) (*files.Lock, error) {
	path, err := foregroundUpdatesPath(env)
	if err != nil {
		return nil, err
	}

	err = ensureUpdatesCacheDir(path)
	if err != nil {
		return nil, err
	}

	lock, err := files.OpenLock(path)
	if err != nil {
		return nil, fmt.Errorf("aws-cli-guard: update: lock updates cache: %w", err)
	}

	_, loadErr := cache.LoadUpdates(env)
	if loadErr != nil {
		if errors.Is(loadErr, cache.ErrUpdatesUnusable) {
			return lock, nil
		}

		_ = lock.Release()

		return nil, fmt.Errorf("aws-cli-guard: update: read updates cache: %w", loadErr)
	}

	return lock, nil
}

func foregroundUpdatesPath(env []string) (string, error) {
	dir, err := paths.CacheDir(env)
	if err != nil {
		return "", fmt.Errorf("aws-cli-guard: update: cache dir: %w", err)
	}

	return filepath.Join(dir, "updates.json"), nil
}

func warnCacheWrite(stderr io.Writer, err error) {
	if stderr == nil {
		return
	}

	output.Warning(stderr, "could not write updates cache: "+err.Error())
}
