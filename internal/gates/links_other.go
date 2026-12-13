//go:build !linux && !darwin

package gates

import "os"

// Fail closed where the native runner cannot verify report ownership.
func hasMultipleLinks(os.FileInfo) bool { return true }
