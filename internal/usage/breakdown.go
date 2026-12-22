package usage

import "strings"

// Breakdown partitions one observed total. Published values are immutable.
type Breakdown struct {
	AcquisitionBytes     int64 `json:"acquisition_bytes"`
	SnapshotBytes        int64 `json:"snapshot_bytes"`
	WorkspaceBytes       int64 `json:"workspace_bytes"`
	DependencyCacheBytes int64 `json:"dependency_cache_bytes"`
	BuildCacheBytes      int64 `json:"build_cache_bytes"`
	TemporaryBytes       int64 `json:"temporary_bytes"`
	OtherBytes           int64 `json:"other_bytes"`
}

func (b *Breakdown) matches(total *int64) bool {
	if b == nil {
		return true
	}
	if total == nil || !safe(*total) {
		return false
	}
	remaining := *total
	for _, n := range [...]int64{b.AcquisitionBytes, b.SnapshotBytes, b.WorkspaceBytes, b.DependencyCacheBytes, b.BuildCacheBytes, b.TemporaryBytes, b.OtherBytes} {
		if n < 0 || n > remaining {
			return false
		}
		remaining -= n
	}
	return remaining == 0
}

// Caches names private runner directories relative to the work root.
type Caches struct{ Dependency, Build string }

type role uint8

const (
	other role = iota
	job
	stage
	work
	assessment
	acquisition
	snapshot
	workspace
	dependency
	build
	temporary
)

// Layout describes only trusted boundaries. Below a classified subtree,
// arbitrary project and command filenames cannot change its category.
type Layout struct {
	boundary role
	caches   Caches
}

func JobLayout(c Caches) Layout { return Layout{boundary: job, caches: c} }
func StageLayout() Layout       { return Layout{boundary: stage} }
func AssessmentLayout() Layout  { return Layout{boundary: assessment} }

func (l Layout) child(name string, dir bool) Layout {
	switch l.boundary {
	case job:
		if dir && name == "snapshot" {
			return StageLayout()
		}
		if dir && name == "work" {
			return Layout{boundary: work, caches: l.caches}
		}
	case work:
		if dir {
			switch {
			case name == l.caches.Dependency:
				return Layout{boundary: dependency}
			case name == l.caches.Build:
				return Layout{boundary: build}
			case strings.HasPrefix(name, "assessment-"):
				return AssessmentLayout()
			}
		}
	case stage:
		if !dir && name == "objects" {
			return Layout{boundary: acquisition}
		}
		if dir && name == "files" || !dir && name == "manifest" {
			return Layout{boundary: snapshot}
		}
	case assessment:
		if dir && strings.HasPrefix(name, "workspace-") {
			return Layout{boundary: workspace}
		}
		if dir && strings.HasPrefix(name, "command-") {
			return Layout{boundary: temporary}
		}
	default:
		return l
	}
	return Layout{}
}

func (b *Breakdown) counter(r role) *int64 {
	switch r {
	case stage, snapshot:
		return &b.SnapshotBytes
	case acquisition:
		return &b.AcquisitionBytes
	case workspace:
		return &b.WorkspaceBytes
	case dependency:
		return &b.DependencyCacheBytes
	case build:
		return &b.BuildCacheBytes
	case temporary:
		return &b.TemporaryBytes
	default:
		return &b.OtherBytes
	}
}
