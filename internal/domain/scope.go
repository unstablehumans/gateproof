package domain

// Scope selects literal repository-relative files and directory trees.
// An omitted include list selects every eligible file before exclusions.
type Scope struct {
	Include []string
	Exclude []string
}
