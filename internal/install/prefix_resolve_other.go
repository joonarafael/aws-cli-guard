//go:build !unix

package install

// ResolvePrefix is unsupported off unix.
func ResolvePrefix(_ []string, _ string) (string, error) {
	return "", ErrPlatformUnsupported
}
