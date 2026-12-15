//go:build !unix

package update

import (
	"io"
	"time"
)

// WriteForegroundCache is unsupported off unix.
func WriteForegroundCache(_ []string, _, _ string, _ time.Time, _ io.Writer) {}
