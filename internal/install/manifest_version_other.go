//go:build !unix

package install

// ManifestVersion is unsupported off unix.
func ManifestVersion(_ string) (string, error) {
	return "", ErrPlatformUnsupported
}
