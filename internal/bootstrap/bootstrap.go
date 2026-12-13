// Package bootstrap pins external development tools that are installed with
// their own module resolution instead of the main module's go.mod tool
// directives. gitleaks' dependency tree conflicts with golangci-lint's when
// both are merged into this module's dependency graph, so it is installed
// standalone at a pinned version.
//
// Install the pinned tools with:
//
//	go generate ./internal/bootstrap
package bootstrap

// Install gitleaks at the pinned version. go install pkg@version builds
// with gitleaks' own go.mod, isolated from this module's dependency graph.
//
//go:generate go install github.com/zricethezav/gitleaks/v8@v8.30.1
