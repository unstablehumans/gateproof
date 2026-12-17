//go:build !darwin && !linux

package lease

import (
	"os"

	"github.com/unstablehumans/gateproof/internal/execution"
)

func lock(*os.File) error { return execution.ErrUnsupported }
