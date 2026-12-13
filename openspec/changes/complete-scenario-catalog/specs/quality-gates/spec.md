## ADDED Requirements

### Requirement: Go race diagnostic attribution

The go-test adapter SHALL retain the data race diagnostic at the direct
conflicting access locations in a complete race report from a failing
test or package using the distinct rule `go-test:data-race`. It SHALL
preserve ordinary diagnostic and frame findings with their test names
and path resolution. Race attribution SHALL stay within the reporting
stream, package, test attempt and race block.

#### Scenario: Two conflicting accesses
- **WHEN** a failed test reports a data race between two source locations with absolute or module-prefixed paths
- **THEN** each direct access location has an additional finding with rule `go-test:data-race` and message `WARNING: DATA RACE`
- **AND** caller frames and goroutine creation frames receive no race attribution

#### Scenario: Unrelated or incomplete trace
- **WHEN** a panic, a bare frame, a race heading without both access traces, or a passing test mentions the same source file
- **THEN** the adapter produces no race attribution from that output

#### Scenario: Interleaved package output
- **WHEN** another package or test emits frames between the two conflicting accesses
- **THEN** those frames cannot acquire or complete the first test's race diagnostic

#### Scenario: Repeated test name
- **WHEN** a passing attempt prints a race report and a later attempt with the same name fails for another reason
- **THEN** neither attempt produces a `go-test:data-race` finding

#### Scenario: Ordinary diagnostic mentions the warning
- **WHEN** a failed test prints `file.go:7: no WARNING: DATA RACE was observed` without a race report
- **THEN** the ordinary diagnostic keeps its test name and supplies no race rule or CONC-001 evidence
