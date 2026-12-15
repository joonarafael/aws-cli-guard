package update

import (
	"errors"
	"io"
	"time"

	"aead.dev/minisign"
)

// ApplyOptions configures the foreground aws-guard update command.
type ApplyOptions struct {
	Stamp            string
	Prefix           string
	Version          string
	Env              []string
	Now              time.Time
	Client           ReleaseClient
	Goos             string
	Goarch           string
	Stderr           io.Writer
	ReleasePublicKey *minisign.PublicKey
}

// ApplyResult reports the outcome of a successful apply.
type ApplyResult struct {
	AlreadyCurrent   bool
	InstalledVersion string
}

var (
	// ErrNonReleaseStamp means the running build stamp is not X.Y.Z.
	ErrNonReleaseStamp = errors.New(
		"aws-cli-guard: update: this build's version is not a release X.Y.Z",
	)
	// ErrExplicitVersionOlder means --version is below the installation floor.
	ErrExplicitVersionOlder = errors.New(
		"aws-cli-guard: update: requested version is older than this installation",
	)
	// ErrReleaseUnavailable means the latest release could not be resolved.
	ErrReleaseUnavailable = errors.New("aws-cli-guard: update: latest release is unavailable")
)
