//go:build !unix

package update

import "aws-cli-guard/internal/install"

// ApplyUpdate is unsupported off unix.
func ApplyUpdate(_ ApplyOptions) (ApplyResult, error) {
	return ApplyResult{}, install.ErrPlatformUnsupported
}
