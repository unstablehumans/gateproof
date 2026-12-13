package domain

import "bytes"

// Snapshot pairs the source identity with the working bytes from that capture.
type Snapshot struct {
	Revision string
	Files    map[string][]byte
}

// CopyFiles gives a mutable workspace private copies of the captured bytes.
func (s Snapshot) CopyFiles() map[string][]byte {
	files := make(map[string][]byte, len(s.Files))
	for name, b := range s.Files {
		files[name] = bytes.Clone(b)
	}
	return files
}
