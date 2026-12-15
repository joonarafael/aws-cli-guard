package update

import (
	"aws-cli-guard/internal/install"
	"errors"
)

// Reason maps update errors to a fixed user-facing reason line.
func Reason(err error) string {
	switch {
	case errors.Is(err, ErrNonReleaseStamp):
		return "this build's version is not a release X.Y.Z"
	case errors.Is(err, ErrExplicitVersionOlder):
		return "requested version is older than this installation"
	case errors.Is(err, ErrReleaseUnavailable):
		return "latest release is unavailable"
	case errors.Is(err, install.ErrHomeUnset),
		errors.Is(err, install.ErrPrefixInvalid),
		errors.Is(err, install.ErrNotInstalled),
		errors.Is(err, install.ErrDisableLayout),
		errors.Is(err, install.ErrUpgradePartial),
		errors.Is(err, install.ErrPlatformUnsupported),
		errors.Is(err, install.ErrNotOurInstallation),
		errors.Is(err, install.ErrManifestInvalid):
		return install.Reason(err)
	default:
		return "update failed"
	}
}
