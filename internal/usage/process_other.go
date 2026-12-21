//go:build !linux && !darwin

package usage

import (
	"context"
	"os"
)

func lookup(int) (processRecord, error)                               { return processRecord{}, errObservation }
func processTable(context.Context) (map[int]processRecord, error)     { return nil, errObservation }
func readResident(processRecord) (int64, error)                       { return 0, errObservation }
func occupied(context.Context, map[string]os.FileInfo) (int64, error) { return 0, errObservation }
