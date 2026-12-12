//go:build !unix

package install

import "io"

// InspectUninstall is unsupported off unix.
func InspectUninstall(_ UninstallOptions) (UninstallPreview, error) {
	return UninstallPreview{}, ErrPlatformUnsupported
}

// Uninstall is unsupported off unix.
func Uninstall(_ UninstallOptions, _ io.Writer) error {
	return ErrPlatformUnsupported
}
