//go:build !linux && !darwin

package workspace

import "os"

// Fail closed where the native runner cannot verify file ownership.
const readFlags = 0

func hasMultipleLinks(os.FileInfo) bool { return true }
