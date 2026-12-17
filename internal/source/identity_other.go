//go:build !unix

package source

import "os"

func identity(os.FileInfo) string { return "" }
