## ADDED Requirements

### Requirement: Go race diagnostic attribution

The go-test adapter SHALL retain the data race diagnostic at the direct
conflicting access locations in a complete race report from a failing
test or package. It SHALL preserve the existing test name, path resolution
and ordinary diagnostic and frame findings. Race attribution SHALL stay
within the reporting stream, package, test and race block.

#### Scenario: Two conflicting accesses
- **WHEN** a failed test reports a data race between two source locations with absolute or module-prefixed paths
- **THEN** each direct access location has a finding with message `WARNING: DATA RACE` and the enclosing test name
- **AND** caller frames and goroutine creation frames receive no race attribution

#### Scenario: Unrelated or incomplete trace
- **WHEN** a panic, a bare frame, a race heading without both access traces, or a passing test mentions the same source file
- **THEN** the adapter produces no race attribution from that output

#### Scenario: Interleaved package output
- **WHEN** another package or test emits frames between the two conflicting accesses
- **THEN** those frames cannot acquire or complete the first test's race diagnostic
