# Spec Delta

## ADDED Requirements

### Requirement: Local peak breakdown checks
Browser import SHALL validate peak details locally under the shared report contract without uploading or recomputing them.

#### Scenario: Valid import
- **WHEN** a schema 2 file contains a partial disk peak and valid details
- **THEN** exact values and coverage reach Overview

#### Scenario: Invalid import
- **WHEN** a breakdown contains duplicate, missing or unknown keys, null, negative, fractional or unsafe counts, an absent peak or a sum mismatch
- **THEN** import rejects the file locally and permits retry with a valid legacy report
